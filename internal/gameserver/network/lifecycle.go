package network

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/data/manager"
	petmodel "github.com/fatal10110/acis_golang/internal/gameserver/model/actor/pet"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/summon"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/grounditem"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/itemcontainer"
	"github.com/fatal10110/acis_golang/internal/gameserver/persist"
	"github.com/fatal10110/acis_golang/internal/gameserver/request"
	skillstate "github.com/fatal10110/acis_golang/internal/gameserver/skill"
	"github.com/fatal10110/acis_golang/internal/gameserver/task"
	"github.com/fatal10110/acis_golang/shared/commons/rnd"
	"github.com/fatal10110/acis_golang/shared/model/item"
)

const livePlayerDetachSaveTimeout = 2 * time.Second

// detachLivePlayer takes live out of the world and enqueues its final saves:
// the character row with its position and offline mark, and skill state,
// then the container flushes, on the owners' lanes, and an active pet's row
// on its control item's lane. Values are copied before the teardown below
// changes them, and every save is enqueued before live leaves world state, so
// a later selection of the same character that waits on the lane sees them.
// It returns the container owner ids whose lanes received saves; pass them to
// awaitPersistence. A summon does not wait for the pet row (see queuedPets).
func (l *GameClientLink) detachLivePlayer(live *livePlayer) []int32 {
	if live == nil {
		return nil
	}
	// The steps run in this order; each helper says why its steps sit where
	// they do.
	owners := []int32{live.ObjectID()}
	l.stopLiveActivity(live)
	canceledTrade := l.closeLiveSessionState(live)
	l.enqueueLiveCharacterSave(live)
	l.stopLiveTracking(live)
	owners = append(owners, l.settleLiveBelongings(live)...)
	l.dropLiveAttackStance(live)
	l.leaveLiveWorld(live, canceledTrade)
	l.finishLiveDetach(live)
	return owners
}

// stopLiveActivity ends what live was doing while it is still placed.
func (l *GameClientLink) stopLiveActivity(live *livePlayer) {
	// A player leaving from the loading screen still holds the effects its
	// selection restored: they replay first, so the ticks due since then run
	// and the saves below carry what they did.
	l.replayLoadingScreenEffects(live)
	l.abortFusionTargeting(live)
	// Stop any in-flight attack/movement timers before the session detaches
	// below — otherwise a timer goroutine can still fire after detach.
	live.Stop()
	live.HaltCubics()
	// The selection is dropped while live is still placed, so its
	// neighborhood gets TargetUnselected before live's DeleteObject.
	live.forgetTarget(live.Target())
}

// closeLiveSessionState closes the session's open requests, windows and
// timers before the saves are enqueued. It returns the trade cancel to
// announce once live has left its party.
func (l *GameClientLink) closeLiveSessionState(live *livePlayer) request.CancelResult {
	// Leaving while holding a request still to answer, of any kind,
	// cancels the open trade; otherwise it stays open on the partner's
	// side. The session closes here, before the saves below, so the partner
	// can no longer settle against live's inventory; both sides hear of the
	// cancel only after the party leave below.
	var canceledTrade request.CancelResult
	if l.trades != nil && l.trades.HoldsRequest(live.ObjectID()) {
		canceledTrade = l.trades.Cancel(live.ObjectID())
	}
	l.leaveActiveTrade(live)
	// TaskEffects.Save runs on this queue too, so every autosave job is
	// already on the lane, or will never be, before the jobs below (#1948).
	live.markDetaching()
	// The journal took its last change: what it still owes goes on the lane
	// ahead of the saves below.
	l.sealQuests(live.Character)
	// Every script timer bound to the character stops with it.
	if l.scripts != nil {
		l.scripts.PlayerDetached(live.Character)
	}
	// The scroll selection belongs to this session's enchant window: the
	// next login starts with none, so nothing it does is gated or answered
	// as if the window were still open.
	l.enchanting.scrolls.Clear(live.ObjectID())
	// The marriage request it sent or was asked to answer ends for both
	// players, so neither stays waiting on it (#5100). Any request made
	// before the mark above is already there to clear.
	l.wedding.Leave(live.ObjectID())
	// Out of party matching while still in sight, so its observers see it
	// leave its room; marked as departing first, so no room or waiting
	// list takes it back in.
	l.leavePartyMatch(live)
	// A rider gets off before it leaves, so the meal a pet's mount had left
	// goes back to the pet's row.
	live.Character.Dismount()
	// A timed punishment stops with the session and keeps the time it had
	// left, stored for the next login to resume; the character save below
	// does not carry it.
	if live.punishTimer != nil {
		live.stopPunishTimer(true)
		l.storePunishment(live)
	}
	return canceledTrade
}

// enqueueLiveCharacterSave enqueues the character row and skill state saves
// on live's lane. Each is kept until it lands: the row by charSaves, the skill
// state, which replaces the class's rows with a copy taken here, by the lane
// (persist.RetryWrite).
func (l *GameClientLink) enqueueLiveCharacterSave(live *livePlayer) {
	if l.roster == nil && l.skills == nil {
		return
	}
	roster, skills, held, log := l.roster, l.skills, l.charSaves, l.log
	character := live.Character
	charState := live.characterSaveState()
	l.gmOffLeaveState(live, &charState)
	if at, ok := l.festivalDeparture(live); ok {
		charState.Location = at
	}
	skillState := skills.SaveState(character)
	worker := l.persist
	if roster != nil {
		worker.Enqueue(live.ObjectID(), func() {
			// The session's writes still held go first: the save keeps the
			// title and clan penalties of a row whose clan is not stored yet.
			worker.WriteHeld(charState.ID)
			// The budget starts when the job runs rather than when it was
			// queued.
			ctx, cancel := context.WithTimeout(context.Background(), livePlayerDetachSaveTimeout)
			defer cancel()
			// A row that does not land is held and written again rather
			// than dropped (parity exception #4674): the next selection of
			// the character writes it before reading the row, and until
			// then the retry tick does.
			if err := roster.SaveOffline(ctx, charState); err != nil {
				held.Keep(charState)
				log.Error().Err(err).Int32("object_id", charState.ID).Msg("save player; held for retry")
			} else {
				held.Written(charState.ID)
			}
		})
	}
	if skills != nil {
		l.holdRowWrite(live.ObjectID(), "save player skill state", func(ctx context.Context, _ int32) error {
			return skills.Save(ctx, skillState)
		})
	}
}

// saveSkillState writes st, taken with a full save of ownerID, from that
// save's job on ownerID's lane, after the writes held for ownerID were run
// again. While one of them still fails nothing is written: it may be an older
// copy of the same rows, which would then land over this one. A later save
// stores the state, the logout's behind whatever is held.
func saveSkillState(ctx context.Context, worker *persist.Worker, skills *skillstate.Persistence, ownerID int32, st skillstate.SaveState) error {
	if worker.Holds(ownerID) {
		return errWritesHeld
	}
	return skills.Save(ctx, st)
}

// errWritesHeld reports rows left alone because an older write of the same
// owner has not landed yet.
var errWritesHeld = errors.New("older writes are still held")

// stopLiveTracking takes live off the boat it rides and out of the tasks
// and zones that track it.
func (l *GameClientLink) stopLiveTracking(live *livePlayer) {
	// A passenger leaves its boat silently once its save has taken the
	// dock's shore as its position.
	dropBoat(live)
	if l.flow.playerClock != nil {
		l.flow.playerClock.Remove(live)
	}
	if l.flow.autosave != nil {
		l.flow.autosave.Remove(live)
	}
	if l.water != nil {
		l.water.Remove(live)
	}
	if l.shadowItems != nil {
		l.shadowItems.Remove(live)
	}
	if l.combat.pvpFlags != nil {
		// reset=false, as the disconnect cleanup requires: a
		// disconnecting character's flag isn't persisted, so there's
		// nothing to reset it to — just stop tracking it.
		l.combat.pvpFlags.Remove(live.Character, false)
	}
	if l.zones != nil && live.zoneActor != nil {
		live.zoneActor.remove(l.zones)
	}
}

// settleLiveBelongings settles live's summon, flushes its items and
// despawns it. It returns the further container owners whose lanes received
// saves.
func (l *GameClientLink) settleLiveBelongings(live *livePlayer) []int32 {
	if l.world != nil {
		// A living summon leaves with its owner; a corpse stays until it
		// decays or its owner comes back for it. Either way a pet is
		// settled here -- a living pet's items back to live, the row and
		// collar saved -- so that must happen before live's own inventory
		// is flushed below, and before live is despawned. A dead pet's
		// items stay with its corpse, saved under live at the pet
		// locations, on live's own lane.
		//
		// A summon whose owner already left is a pet an earlier session left
		// behind, which live's selection did not take over (its decay had
		// claimed it first): it is not live's to settle.
		if obj, ok := l.world.Summon(live.ObjectID()); ok {
			if s, ok := obj.(*summon.Actor); ok && !s.OwnerLeft() {
				s.LeaveWithOwner()
			}
		}
	}
	if inv := live.Character.Inventory(); inv != nil {
		l.flushItemPersistence(inv)
	}
	owners := l.releaseStorage(live)
	l.gms.Remove(live)
	if l.world != nil {
		l.world.Despawn(live)
	}
	return owners
}

// dropLiveAttackStance removes live from the attack stance task once it is
// despawned.
func (l *GameClientLink) dropLiveAttackStance(live *livePlayer) {
	if l.combat.attackStance == nil {
		return
	}
	// Unconditional, whatever live.Stop left of the in-combat flag, and
	// only once live is despawned, under its stance lock: a hit landing
	// from another goroutine either refreshed the entry before this, or
	// finds live gone and leaves it untracked. Left behind, the sweep
	// would re-post its expiry to the owner's queue, which q.Close below
	// has shut, so nothing would ever remove it.
	//
	// The removal is silent: observers of a player leaving the world
	// get no AutoAttackStop, only its DeleteObject. A stance that
	// expired while a dropped connection lingered sent its own.
	func() {
		live.stanceMu.Lock()
		defer live.stanceMu.Unlock()
		l.combat.attackStance.Remove(live)
	}()
}

// leaveLiveWorld runs while live is out of sight but still listed online.
func (l *GameClientLink) leaveLiveWorld(live *livePlayer, canceledTrade request.CancelResult) {
	// Out of sight, still listed online: out of its party and the
	// Olympiad's waiting list, then the trade cancel decided above, then
	// its friends told it left.
	l.leaveParty(live)
	l.dropOlympiadCompetitor(live)
	if canceledTrade.Status == request.CancelDone {
		l.announceTradeCanceled(canceledTrade.Session, live)
	}
	if l.world != nil {
		l.notifyFriends(live, false)
		l.world.RemovePlayer(live)
	}
	l.leaveClanOnLogout(live)
}

// finishLiveDetach cuts live off from the effect sweep, its session and its
// queue.
func (l *GameClientLink) finishLiveDetach(live *livePlayer) {
	// Stop the periodic effect sweep from reaching this character's list:
	// it left world.State above, but a still-held buff/debuff keeps the
	// list registered with task.Effects (see effect.List.Untrack) until
	// something tells it the owner is gone.
	live.Character.EffectList().Untrack()
	// From here on the session no longer delivers this character's
	// session-only events, and a kill reward can no longer apply a herb to it.
	live.Character.DetachSession()
	// Timers still armed on the queue are cancelled, and later posts to it
	// (another actor's command, a straggling tick) are dropped.
	live.Queue().Close()
}

// LivePlayerPersistWait bounds how long a connection waits for a detached
// player's saves. It has room for three saves under
// livePlayerDetachSaveTimeout, the character's among them, behind one
// item-tick chunk under task.ItemInstanceSaveTimeout.
//
// A degraded database can put more than that in front of the wait. The
// writes that are held until they land (persist.RetryWrite) get three
// attempts of up to 10 seconds each first: the skill state a detach queues
// behind the character's save, and the pet, shortcut, recipe, memo and
// learned-skill rows. The lane also carries the item rows its handlers
// queued and the item tick's later chunks for every owner on it, which
// together can run for up to task.ItemInstanceTickBudget. The wait is a
// bound, not a guarantee: awaitPersistence logs a wait it gave up on. The
// restart and disconnect callers then continue, exactly as they do when the
// saves themselves fail; character selection refuses, answering with the
// character list, instead of loading rows the saves have not written, and
// warns once its wait passes half the budget. At shutdown every
// connection's exit waits in parallel, so the game server's stop budget
// counts this once for the listener's stop.
const LivePlayerPersistWait = 3*livePlayerDetachSaveTimeout + task.ItemInstanceSaveTimeout

// persistBudget is how long a connection waits for queued saves:
// LivePlayerPersistWait unless the link was configured with another wait.
func (l *GameClientLink) persistBudget() time.Duration {
	return cmp.Or(l.persistWait, LivePlayerPersistWait)
}

// awaitPersistence waits until every save already enqueued for owners has
// run, so a read that follows sees the rows those saves write. It reports,
// and logs, a wait that gave up first. It runs on conn's goroutine, never on
// game-state paths.
func (l *GameClientLink) awaitPersistence(conn *Conn, owners ...int32) error {
	if observe := conn.observePersistWait; observe != nil {
		defer observe(owners)()
	}
	ctx, cancel := context.WithTimeout(context.Background(), l.persistBudget())
	defer cancel()
	err := l.persist.Flush(ctx, owners...)
	if err != nil {
		l.log.Error().Err(err).Ints32("owner_ids", owners).Msg("wait for queued saves")
	}
	return err
}

// settlePurge runs the writes held for objectID, and for the rows its items
// key, before a purge deletes them all, and postpones the purge while one
// still fails: held past it, the write would put its row back. No session of
// the character is left to queue another.
func (l *GameClientLink) settlePurge(ctx context.Context, objectID int32) error {
	owners := []int32{objectID}
	if l.belongings.items != nil {
		items, err := l.belongings.items.ListByOwner(ctx, objectID)
		if err != nil {
			return fmt.Errorf("purge character %d: list its items: %w", objectID, err)
		}
		for _, inst := range items {
			// A pet's row is written under its control item's id.
			if l.persist.Holds(inst.ObjectID) {
				owners = append(owners, inst.ObjectID)
			}
		}
	}
	ctx, cancel := context.WithTimeout(ctx, l.persistBudget())
	defer cancel()
	err := l.persist.Flush(ctx, owners...)
	if err == nil && slices.ContainsFunc(owners, l.persist.Holds) {
		err = errWritesHeld
	}
	if err != nil {
		l.log.Error().Err(err).Int32("object_id", objectID).Msg("purge character postponed")
		return fmt.Errorf("%w: %w", manager.ErrPurgePostponed, err)
	}
	return nil
}

// savePet queues actor's pets-row write on its control item's lane. Every
// write of one pets row is keyed by that item, not by the player holding it,
// so writes stay ordered when the collar changes hands. A write that fails is
// held until it lands (persist.RetryWrite), and every other write of the row
// is queued the same way, so none lands ahead of an older one. The state is a
// copy and the write replaces the whole row, so running it again leaves the
// same row.
func (l *GameClientLink) savePet(actor *summon.Actor, ownerInv *itemcontainer.Inventory) {
	itemObjectID, state, write := savePet(l.summoning.store, actor, ownerInv)
	if write == nil {
		return
	}
	seq := l.summoning.queued.add(itemObjectID, state)
	l.queuePetWrite(itemObjectID, "save pet", func(ctx context.Context) error {
		if err := write(ctx); err != nil {
			return err
		}
		l.summoning.queued.written(itemObjectID, seq)
		return nil
	})
}

// queuePetWrite queues write, a write of itemObjectID's pets row, on that
// item's lane, where it is held until it lands.
func (l *GameClientLink) queuePetWrite(itemObjectID int32, msg string, write func(context.Context) error) {
	log := l.log.With().Int32("item_obj_id", itemObjectID).Logger()
	persist.RetryWrite(l.persist, itemObjectID, log, msg, write)
}

// savePet copies actor's pets-row state, syncs the control item's enchant to
// the pet's level, and returns the copied state with the write for that row,
// or a nil write when there is nothing to save. The control item's enchant is
// the pet's displayed level; it is set whether or not the row write later
// succeeds.
func savePet(store petStore, actor *summon.Actor, ownerInv *itemcontainer.Inventory) (int32, petmodel.State, func(context.Context) error) {
	if store == nil {
		return 0, petmodel.State{}, nil
	}
	itemObjectID, state, ok := actor.PetState()
	if !ok {
		return 0, petmodel.State{}, nil
	}
	if ownerInv != nil {
		ownerInv.SetEnchantLevel(ownerInv.ItemByObjectID(itemObjectID), state.Level)
	}
	return itemObjectID, state, func(ctx context.Context) error {
		return store.Save(ctx, itemObjectID, state)
	}
}

// queuedPets remembers, per control item, what the pets-row writes a departed
// pet left behind make of its row, until the last of them has landed. A
// summon restores from it instead of reading a row that is still behind the
// item's lane, or behind a write held because the database refuses it, so it
// never waits on persistence and never reads an older row.
//
// A pet in the world has its row written too (autosave, rename) without an
// entry here: no summon reads the row before that pet left, and the save it
// leaves with lands after them.
//
// mu stays a lock: the changes are made on the saving owner's queue, written
// runs on the control item's persistence lane, and latest on whichever player
// summons with that item next, which need not be the one who saved it.
type queuedPets struct {
	mu      sync.Mutex
	seq     uint64
	pending map[int32]queuedPet
}

// queuedPet is one row as its queued writes leave it. seq is the newest of
// them.
type queuedPet struct {
	seq   uint64
	row   queuedPetRow
	state petmodel.State
}

type queuedPetRow int

const (
	// petRowFed changes only the row's meal, state.Fed.
	petRowFed queuedPetRow = iota
	// petRowSaved replaces the row with state.
	petRowSaved
	// petRowDeleted leaves no row.
	petRowDeleted
)

// add records that itemObjectID's row is being replaced with state.
func (q *queuedPets) add(itemObjectID int32, state petmodel.State) uint64 {
	return q.update(itemObjectID, func(p *queuedPet) { p.row, p.state = petRowSaved, state })
}

// remove records that itemObjectID's row is being deleted.
func (q *queuedPets) remove(itemObjectID int32) uint64 {
	return q.update(itemObjectID, func(p *queuedPet) { p.row, p.state = petRowDeleted, petmodel.State{} })
}

// setFed records that fed is being written into itemObjectID's row, on top of
// whatever is still queued for it.
func (q *queuedPets) setFed(itemObjectID int32, fed int) uint64 {
	return q.update(itemObjectID, func(p *queuedPet) { p.state.Fed = fed })
}

func (q *queuedPets) update(itemObjectID int32, change func(*queuedPet)) uint64 {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.pending == nil {
		q.pending = make(map[int32]queuedPet)
	}
	p := q.pending[itemObjectID]
	change(&p)
	q.seq++
	p.seq = q.seq
	q.pending[itemObjectID] = p
	return p.seq
}

// written drops itemObjectID's entry once the write queued as seq has landed,
// unless a newer one has been queued since.
func (q *queuedPets) written(itemObjectID int32, seq uint64) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if p, ok := q.pending[itemObjectID]; ok && p.seq == seq {
		delete(q.pending, itemObjectID)
	}
}

// latest returns the row itemObjectID's queued writes leave: its state, or
// saved false when they delete it. known is false when the stored row has to
// be read; pass that one through fed.
func (q *queuedPets) latest(itemObjectID int32) (state petmodel.State, saved, known bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	p, ok := q.pending[itemObjectID]
	if !ok || p.row == petRowFed {
		return petmodel.State{}, false, false
	}
	return p.state, p.row == petRowSaved, true
}

// fed returns state, as read from itemObjectID's row, with the meal still
// queued for it. Call it from the job on the item's lane that read the row,
// so no queued write lands between the two.
func (q *queuedPets) fed(itemObjectID int32, state petmodel.State) petmodel.State {
	q.mu.Lock()
	defer q.mu.Unlock()
	if p, ok := q.pending[itemObjectID]; ok && p.row == petRowFed {
		state.Fed = p.state.Fed
	}
	return state
}

func (l *GameClientLink) transferPetInventory(actor *summon.Actor, owner *itemcontainer.Inventory) {
	if actor == nil || owner == nil {
		return
	}
	petInventory := actor.PetInventory()
	if petInventory == nil {
		return
	}
	for _, inst := range petInventory.Items() {
		state := inst.Snapshot()
		// A returning stack that merges into one the owner holds needs no
		// free slot (#5089).
		slots := 1
		if tmpl, ok := owner.Templates().Get(state.TemplateID); ok {
			slots = owner.SlotsNeededFor(inst, tmpl)
		}
		if !owner.ValidateCapacity(slots) {
			l.dropPetItem(actor, petInventory, state.ObjectID, state.Count)
			continue
		}
		if _, _, _, err := petInventory.TransferItem(state.ObjectID, state.Count, owner, l.nextObjectID); err != nil {
			l.log.Error().Err(err).Int32("object_id", state.ObjectID).Msg("allocate pet inventory return")
		}
	}
}

func (l *GameClientLink) dropPetItem(actor *summon.Actor, inv *itemcontainer.Inventory, objectID int32, count int) {
	if l.inventory == nil || l.belongings.groundItems == nil {
		return
	}
	res, ok, err := l.inventory.DropItem(inv, objectID, count)
	if err != nil {
		l.log.Error().Err(err).Int32("object_id", objectID).Msg("allocate pet inventory overflow drop")
		return
	}
	if !ok {
		return
	}
	ground, err := grounditem.New(*res.Dropped, res.Template)
	if err != nil {
		l.log.Error().Err(err).Int32("object_id", objectID).Msg("build pet inventory overflow drop")
		return
	}
	// It lands at a random spot within petOverflowDropOffset of the pet that
	// geodata lets it reach, and lasts as long as an item a player dropped.
	x, y, z := actor.Position()
	tx := x + rnd.GetRange(-petOverflowDropOffset, petOverflowDropOffset)
	ty := y + rnd.GetRange(-petOverflowDropOffset, petOverflowDropOffset)
	tz := z
	if l.geo != nil {
		at := l.geo.ValidLocation(x, y, z, tx, ty, tz)
		tx, ty, tz = at.X, at.Y, at.Z
	}
	l.belongings.groundItems.Drop(ground, task.DropOptions{X: tx, Y: ty, Z: tz, PlayerDropped: true, DropperID: actor.ObjectID()})
}

// petOverflowDropOffset bounds how far, on each axis, a returning pet's item
// the owner has no room for lands from the pet.
const petOverflowDropOffset = 70

// flushItemPersistence releases inv's persistence dependency, so its items stop
// scheduling with the lazy persistence task, and writes their state on the
// owner's persistence lane: a container that goes away drops out
// of the pending set and is saved at once, rather than leaving rows for a
// tick that will never see the container again. The items are read when the
// job runs, so a change made before it — such as a pet save's control item
// enchant — is included.
//
// The items leave the pending set only once the write has actually
// succeeded. UpdateItems writes the whole container as one atomic flush, so
// a deadline expiring partway through leaves none of it written; keeping
// the container pending hands all of it to the next tick, or to the
// shutdown flush, instead of dropping it on the floor. Nothing writes these
// instances after this job, so a failure also abandons the bound rows they
// hold (task.ItemInstances.FlushReleased): every item must already be in inv,
// and stay there, when the job runs.
//
// So a pending entry here means "this item's write has not landed yet", not
// "this item left its container" — the entry carries the container's final
// state and the item is still the owner's. The login side reads it that way:
// restoreItemRows (character_flow.go) does not drop a row just for being
// pending, it asks the entry's own state whether the item is still owned and
// restores it from that state when it is. The two sites have to keep
// agreeing about what an entry means; changing the rule here without
// changing it there turns a failed logout write into a missing inventory.
func (l *GameClientLink) flushItemPersistence(inv persistedContainer) {
	inv.ReleasePersistence()
	if l.belongings.itemInstances == nil {
		return
	}
	itemInstances, log := l.belongings.itemInstances, l.log
	l.persist.Enqueue(inv.OwnerID(), func() {
		items := inv.Items()
		if len(items) == 0 {
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), livePlayerDetachSaveTimeout)
		defer cancel()
		if err := itemInstances.FlushReleased(ctx, items); err != nil {
			log.Error().Err(err).Int32("owner_id", inv.OwnerID()).Msg("save container items")
		}
	})
}

// persistedContainer is an inventory, warehouse or freight whose items a
// logout writes for the last time.
type persistedContainer interface {
	ReleasePersistence()
	OwnerID() int32
	Items() []*item.Instance
}

func (l *GameClientLink) notifyPlayerLogout(account string) {
	loginLink := l.loginLink()
	if account == "" || loginLink == nil {
		return
	}
	if err := loginLink.SendPlayerLogout(account); err != nil {
		l.log.Debug().Err(err).Str("account", account).Msg("notify player logout")
	}
}

// replayLoadingScreenEffects replays the effects live's selection restored
// when no EnterWorld has replayed them, inside the silent replay window:
// live leaves without entering the world, so nothing is shown of what the
// replay changes. The ticks due on the loading screen run their actions
// there (see effect.ApplyRestored), so a drop never saves an effect whose
// ticks were spent without them. The restored HP's tutorial step runs in
// the replay (see replaySavedEffects).
func (l *GameClientLink) replayLoadingScreenEffects(live *livePlayer) {
	if l.skills == nil || len(live.Character.ActiveSkillEffects()) == 0 {
		live.noteRestoredHP()
		return
	}
	l.replaySavedEffects(live, nil)
	// No burst follows to show what a death there held back.
	live.takeHeldForEnterWorld()
}

// replaySavedEffects replays the effects live's selection restored, then
// runs settle, inside the silent replay window (see
// livePlayer.replayingEffects). A player that enters the window alive may
// die in it, to a damage-over-time tick due on the loading screen: that
// death sends its client nothing (see livePlayer.deathOnLoadingScreen;
// what it holds for the burst, livePlayer.holdForEnterWorld), and
// replaySavedEffects reports it. The restored HP's tutorial step
// (noteRestoredHP) runs once the replayed effects apply their stats and
// before the ticks due on the loading screen run, as restoring the saved
// HP follows the restored effects but precedes their first tick; with no
// effect to replay it runs right after the replay.
func (l *GameClientLink) replaySavedEffects(live *livePlayer, settle func()) (died bool) {
	alive := !live.Dead()
	live.replayingEffects.Store(true)
	live.replayMayDie.Store(alive)
	if l.skills != nil {
		l.skills.ReplayEffects(live.Character, live.noteRestoredHP)
	}
	live.noteRestoredHP()
	if settle != nil {
		settle()
	}
	live.replayMayDie.Store(false)
	live.replayingEffects.Store(false)
	return alive && live.Dead()
}
