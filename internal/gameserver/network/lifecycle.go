package network

import (
	"cmp"
	"context"
	"sync"
	"time"

	petmodel "github.com/fatal10110/acis_golang/internal/gameserver/model/actor/pet"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/summon"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/grounditem"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/itemcontainer"
	"github.com/fatal10110/acis_golang/internal/gameserver/request"
	"github.com/fatal10110/acis_golang/internal/gameserver/task"
	"github.com/fatal10110/acis_golang/shared/commons/rnd"
	"github.com/fatal10110/acis_golang/shared/model/item"
	"github.com/rs/zerolog"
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
	live.stopCubics()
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
// on live's lane.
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
	worker.Enqueue(live.ObjectID(), func() {
		// The session's clan writes still held go first: the save keeps the
		// title and clan penalties of a row whose clan is not stored yet.
		worker.WriteHeld(charState.ID)
		// One budget for the whole character save, not one per store,
		// started when the job runs rather than when it was queued.
		ctx, cancel := context.WithTimeout(context.Background(), livePlayerDetachSaveTimeout)
		defer cancel()
		if roster != nil {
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
		}
		if err := skills.Save(ctx, skillState); err != nil {
			log.Error().Err(err).Int32("object_id", charState.ID).Msg("save player skill state")
		}
	})
}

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
// player's saves: a detach with an active pet queues three jobs on the
// player's lane, each under livePlayerDetachSaveTimeout, and one item-tick
// chunk under task.ItemInstanceSaveTimeout can be running ahead of them.
//
// The player's lane also carries the single-row writes its handlers queued
// (item rows, shortcut rows, character_skills rows), and the item tick's
// later chunks for every owner on that lane, which together can run for up
// to task.ItemInstanceTickBudget, so a degraded database can put more than
// those four jobs in front of this wait. The wait is a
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

// savePet queues actor's pets-row write on its control item's lane. Every
// write of one pets row is keyed by that item, not by the player holding it,
// so writes stay ordered when the collar changes hands.
func (l *GameClientLink) savePet(actor *summon.Actor, ownerInv *itemcontainer.Inventory) {
	itemObjectID, state, write := savePet(l.summoning.store, actor, ownerInv, l.log)
	if write == nil {
		return
	}
	seq := l.summoning.queued.add(itemObjectID, state)
	l.persist.Enqueue(itemObjectID, func() {
		ctx, cancel := context.WithTimeout(context.Background(), livePlayerDetachSaveTimeout)
		defer cancel()
		write(ctx)
		l.summoning.queued.written(itemObjectID, seq)
	})
}

// savePet copies actor's pets-row state, syncs the control item's enchant to
// the pet's level, and returns the copied state with the write for that row,
// or a nil write when there is nothing to save. The control item's enchant is
// the pet's displayed level; it is set whether or not the row write later
// succeeds.
func savePet(store petStore, actor *summon.Actor, ownerInv *itemcontainer.Inventory, log zerolog.Logger) (int32, petmodel.State, func(context.Context)) {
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
	return itemObjectID, state, func(ctx context.Context) {
		if err := store.Save(ctx, itemObjectID, state); err != nil {
			log.Error().Err(err).Int32("item_obj_id", itemObjectID).Msg("save pet")
		}
	}
}

// queuedPets remembers, per control item, the newest pets-row state an
// unsummon or logout queued and whose write has not run yet. A summon restores
// from it instead of reading a row that is still behind the owner's lane, so
// it never waits on persistence.
//
// mu stays a lock: add runs on the saving owner's queue, written on the
// control item's persistence lane, and latest on whichever player summons
// with that item next, which need not be the one who saved it.
type queuedPets struct {
	mu      sync.Mutex
	seq     uint64
	pending map[int32]queuedPet
}

type queuedPet struct {
	seq   uint64
	state petmodel.State
}

func (q *queuedPets) add(itemObjectID int32, state petmodel.State) uint64 {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.pending == nil {
		q.pending = make(map[int32]queuedPet)
	}
	q.seq++
	q.pending[itemObjectID] = queuedPet{seq: q.seq, state: state}
	return q.seq
}

// written drops itemObjectID's entry once the write queued as seq has run,
// unless a newer save has replaced it.
func (q *queuedPets) written(itemObjectID int32, seq uint64) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if p, ok := q.pending[itemObjectID]; ok && p.seq == seq {
		delete(q.pending, itemObjectID)
	}
}

func (q *queuedPets) latest(itemObjectID int32) (petmodel.State, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	p, ok := q.pending[itemObjectID]
	return p.state, ok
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
