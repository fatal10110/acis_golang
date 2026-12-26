// Package cursedweapon owns the lifecycle of the cursed weapons: which of
// them lies on the ground or is held, by whom, at what stage, how long it
// has left, and its persistence in cursed_weapons.
//
// Only one instance of each weapon exists. A monster kill may drop one
// that is not already out; whoever then obtains it is its holder until it
// drops on the holder's death, or until its time runs out, the holder going
// a day without a player kill or the weapon lying a full hour on the
// ground. Each player kill brings the next stage closer.
//
// The package decides; the caller acts. Every transition is made under one
// lock and reported as a value the caller applies to the players and the
// world: a held weapon's end, the stage a kill reached, the holder its
// remaining time is told to. MonsterDrops does so for a monster kill's drop.
// The database rows are written here, on a persistence lane.
package cursedweapon

import (
	"context"
	"fmt"
	"math"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/entity"
	"github.com/fatal10110/acis_golang/internal/gameserver/persist"
	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/rs/zerolog"
)

// Timer periods: the hunger and life checks run every minute, a weapon
// left on the ground ends after an hour, and a holder is told its time
// left every 60 hunger checks.
const (
	minute         = time.Minute
	groundLifetime = time.Hour
	reminderEvery  = 60
)

// HolderKarma is the karma a holder carries while it holds a weapon.
const HolderKarma = 9999999

// Row is one stored cursed_weapons row: a held weapon's state.
type Row struct {
	ItemID                int32
	PlayerID              int32
	PlayerKarma           int32
	PlayerPKKills         int32
	NbKills               int32
	CurrentStage          int32
	NumberBeforeNextStage int32
	// HungryTime is the minutes left before the weapon ends for want of a
	// kill.
	HungryTime int32
	// EndTime is when the weapon ends, in Unix milliseconds.
	EndTime int64
}

// Store persists the held weapons and gives a former holder back what it
// had.
type Store interface {
	Load(ctx context.Context) ([]Row, error)
	// Insert stores a newly held weapon's row, replacing any stale one.
	Insert(ctx context.Context, row Row) error
	Update(ctx context.Context, row Row) error
	Delete(ctx context.Context, itemID int32) error
	// TakeWeapon deletes the weapon from the former holder's stored items.
	TakeWeapon(ctx context.Context, playerID, itemID int32) error
	// ReleaseHolder is TakeWeapon, and sets the holder's karma and PK kills
	// back.
	ReleaseHolder(ctx context.Context, playerID, itemID, karma, pkKills int32) error
}

// Writer runs a database write later, on ownerID's persistence lane.
type Writer interface {
	Enqueue(ownerID int32, job func()) bool
}

// HeldSaves is the character-row saves a session's end could not land. Its
// methods are called from jobs on the character's lane.
type HeldSaves interface {
	// WriteFirst writes objectID's held save, if any, ahead of an edit of
	// the stored row, so a later retry of that older copy cannot undo the
	// edit. The save stays held when it fails.
	WriteFirst(objectID int32) error
	// Made is the number of the newest write of objectID's live state whose
	// turn has come, and Saved that of the newest save of its whole row,
	// karma and PK kills included, that landed.
	Made(objectID int32) uint64
	Saved(objectID int32) uint64
}

// Roll returns a random int in [0, n).
type Roll func(n int) int

// Manager holds every cursed weapon's state. It is safe for concurrent use.
type Manager struct {
	store  Store
	writes Writer
	// held is set before the manager is in use (SetHeldSaves).
	held HeldSaves
	log  zerolog.Logger
	now  func() time.Time

	// mu guards the weapons and every weapon's state; a write is queued
	// while it is held, so the lane order is the order the weapons changed
	// in.
	mu sync.Mutex
	// byID and order are set at construction and by Reload (take).
	byID  map[int32]*weapon
	order []*weapon
	// listed is byID again, for IsCursed to read without mu. Neither map is
	// written after take builds it.
	listed atomic.Pointer[map[int32]*weapon]
	// dead holds the object ids of ground items a game master ended the
	// weapon of while a pickup held them: the pickup arms nothing with one
	// (Activate), and one that lets go takes it out of the world (LetGo).
	dead map[int32]struct{}
	// drops numbers every drop (RollDrop, HolderDied), never reset: a
	// weapon ended and dropped again, or reloaded, carries a new number.
	drops uint64
}

// weapon is one cursed weapon's definition and state.
type weapon struct {
	def entity.CursedWeapon

	activated, dropped bool
	// reserved: a game master is handing the weapon out (Reserve), and
	// nothing else may bring it out meanwhile.
	reserved bool

	// playerID is the holder, or the last one while the weapon lies where
	// its holder dropped it.
	playerID               int32
	playerKarma, playerPK  int32
	nbKills, stage, nextAt int32
	hungry                 int32
	endTime                int64
	// ground is the item the weapon lies on the ground as, nil for none.
	ground      Ground
	groundAt    location.Location
	hasGroundAt bool
	// drop numbers the drop that put the weapon on the ground, 0 for none;
	// PlaceOnGround places only that drop's item.
	drop                       uint64
	dailyAt, overallAt, dropAt time.Time
	// dailyRuns counts the hunger checks since the holder took the weapon,
	// for the hourly reminder.
	dailyRuns int
}

// New returns the weapons of table, none of them out yet. Restore loads
// the held ones. writes queues the database writes (run inline when nil);
// now is the clock (time.Now when nil).
func New(table *entity.CursedWeaponTable, store Store, writes Writer, log zerolog.Logger, now func() time.Time) *Manager {
	if now == nil {
		now = time.Now
	}
	m := &Manager{store: store, writes: writes, log: log, now: now}
	m.take(table)
	return m
}

// take replaces the weapons with table's, none of them out. The caller
// holds mu once the manager is in use.
func (m *Manager) take(table *entity.CursedWeaponTable) {
	byID, order := weapons(table)
	m.byID, m.order = byID, order
	m.listed.Store(&byID)
}

// SetHeldSaves has a former holder's release write the holder's held row
// save ahead of it. Call it before the manager is in use.
func (m *Manager) SetHeldSaves(held HeldSaves) {
	if m != nil {
		m.held = held
	}
}

// weapons returns the weapons of table, none of them out yet, by id and in
// hash order.
func weapons(table *entity.CursedWeaponTable) (map[int32]*weapon, []*weapon) {
	byID := map[int32]*weapon{}
	var order []*weapon
	if table == nil {
		return byID, nil
	}
	for _, id := range hashOrder(table.IDs()) {
		def, _ := table.Weapon(id)
		w := &weapon{def: def, stage: 1}
		byID[id] = w
		order = append(order, w)
	}
	return byID, order
}

// hashOrder lists ids in the iteration order of a hash map filled with
// them: buckets of a table of 16 doubled whenever it gets three
// quarters full, a bucket being the low bits of the id folded with its high
// half, and ids sharing a bucket in ascending order.
func hashOrder(ids []int32) []int32 {
	buckets := uint32(16)
	for len(ids) > int(buckets-buckets/4) {
		buckets *= 2
	}
	bucket := func(id int32) uint32 {
		h := uint32(id)
		return (h ^ h>>16) & (buckets - 1)
	}
	out := slices.Clone(ids)
	slices.SortStableFunc(out, func(a, b int32) int {
		if ba, bb := bucket(a), bucket(b); ba != bb {
			return int(ba) - int(bb)
		}
		return int(a) - int(b)
	})
	return out
}

// IDs lists every weapon's item id, out or not, in hash order (see
// hashOrder).
func (m *Manager) IDs() []int32 {
	if m == nil {
		return nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	ids := make([]int32, 0, len(m.order))
	for _, w := range m.order {
		ids = append(ids, w.def.ItemID)
	}
	return ids
}

// IsCursed reports whether itemID is a cursed weapon. It takes no lock, so
// a caller may ask while it holds its own.
func (m *Manager) IsCursed(itemID int32) bool {
	if m == nil {
		return false
	}
	_, ok := (*m.listed.Load())[itemID]
	return ok
}

// Stage returns the stage itemID's weapon is at, 0 for anything else.
func (m *Manager) Stage(itemID int32) int32 {
	if m == nil {
		return 0
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	w := m.byID[itemID]
	if w == nil {
		return 0
	}
	return w.stage
}

// Skill returns the skill id itemID's weapon gives its holder.
func (m *Manager) Skill(itemID int32) (int32, bool) {
	if m == nil {
		return 0, false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	w := m.byID[itemID]
	if w == nil {
		return 0, false
	}
	return int32(w.def.Skill.ID), true
}

// TimeLeft returns how long itemID's weapon has left before it ends.
func (m *Manager) TimeLeft(itemID int32) time.Duration {
	if m == nil {
		return 0
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	w := m.byID[itemID]
	if w == nil {
		return 0
	}
	return time.Duration(w.endTime-m.now().UnixMilli()) * time.Millisecond
}

// Status is one weapon out in the world.
type Status struct {
	ItemID int32
	// Activated: the weapon is held, by HolderID.
	Activated bool
	HolderID  int32
	// GroundAt is where the weapon last lay on the ground, when
	// HasGroundAt. A weapon taken from the ground keeps it.
	GroundAt    location.Location
	HasGroundAt bool
}

// Active returns every weapon held or lying on the ground.
func (m *Manager) Active() []Status {
	if m == nil {
		return nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []Status
	for _, w := range m.order {
		if !w.active() {
			continue
		}
		out = append(out, Status{
			ItemID:      w.def.ItemID,
			Activated:   w.activated,
			HolderID:    w.playerID,
			GroundAt:    w.groundAt,
			HasGroundAt: w.dropped && w.hasGroundAt,
		})
	}
	return out
}

// active reports whether w is out: held, on the ground, or reserved for a
// game master to hand out.
func (w *weapon) active() bool { return w.activated || w.dropped || w.reserved }

// Drop is one drop of a cursed weapon on the ground, by a monster kill
// (RollDrop) or its holder's death (HolderDied), for its caller to lay the
// item down and report where (PlaceOnGround).
type Drop struct {
	ItemID int32
	seq    uint64
}

// RollDrop rolls a monster kill's cursed weapon: each weapon not out yet
// rolls its drop rate in a million, in turn, until one drops. The dropped
// weapon starts its life and its hour on the ground; the caller lays it
// down and reports where with PlaceOnGround.
func (m *Manager) RollDrop(roll Roll) (Drop, bool) {
	if m == nil {
		return Drop{}, false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	now := m.now()
	for _, w := range m.order {
		if w.active() {
			continue
		}
		if roll(1000000) >= w.def.DropRate {
			continue
		}
		w.activated, w.dropped = false, true
		w.endTime = now.Add(time.Duration(w.def.Duration) * time.Hour).UnixMilli()
		w.overallAt = now.Add(minute)
		w.dropAt = now.Add(groundLifetime)
		return m.dropLocked(w), true
	}
	return Drop{}, false
}

// dropLocked numbers w's drop that just happened. The caller holds mu.
func (m *Manager) dropLocked(w *weapon) Drop {
	m.drops++
	w.drop = m.drops
	return Drop{ItemID: w.def.ItemID, seq: w.drop}
}

// Ground is a weapon's item lying on the ground. Whatever takes it out of
// the world claims it first, and only one claim ever succeeds: a pickup's,
// or the weapon's end. A claim that took nothing is let go (Release).
type Ground interface {
	ObjectID() int32
	Claim() bool
	Release()
}

// PlaceOnGround records where d's weapon lies: as ground, at. The caller
// laid ground down claimed, so nothing could pick it up before it was
// recorded here; ground is let go once it is. ok is false when d's weapon
// no longer lies on the ground from d, which a game master's end or reload
// in between does: ground keeps its claim, for the caller to take it out
// of the world.
func (m *Manager) PlaceOnGround(d Drop, ground Ground, at location.Location) bool {
	if m == nil {
		return false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	w := m.byID[d.ItemID]
	if w == nil || d.seq == 0 || w.drop != d.seq || !w.dropped || w.activated || w.ground != nil {
		return false
	}
	w.ground, w.groundAt, w.hasGroundAt = ground, at, true
	ground.Release()
	return true
}

// Holder is the player obtaining a weapon.
type Holder struct {
	ObjectID int32
	Karma    int32
	PKKills  int32
	// HeldItemID is the weapon the player already holds, 0 for none.
	HeldItemID int32
	// ItemObjectID is the item the player obtained, 0 for none known.
	ItemObjectID int32
}

// Activation is what obtaining a weapon did.
type Activation struct {
	// Assimilated: the player already held HeldItemID, which took the new
	// weapon in; the new one ended (its end is End, which still has a
	// holder to release when someone else held it) and the held one went
	// up a stage when RankedUp.
	Assimilated bool
	HeldItemID  int32
	RankedUp    bool
	End         EndOfLife
	// Stage is the stage of the weapon the player now holds.
	Stage int32
	// Dead: the item obtained lay on the ground for a weapon a game master
	// ended meanwhile. It arms nothing, and the caller destroys it.
	Dead bool
}

// Activate makes h the holder of itemID's weapon, which it just obtained.
// One already holding a weapon cannot take a second: the held one goes up
// a stage and the new one ends. ok is false for an item that is no cursed
// weapon, unless it is one a game master ended while this pickup held it
// (Dead), which a reload may have dropped from the list since.
func (m *Manager) Activate(itemID int32, h Holder, roll Roll) (Activation, bool) {
	if m == nil {
		return Activation{}, false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	// Dead comes first: a reload may have dropped the weapon from the list.
	if _, dead := m.dead[h.ItemObjectID]; dead && h.ItemObjectID != 0 {
		delete(m.dead, h.ItemObjectID)
		return Activation{Dead: true}, true
	}
	w := m.byID[itemID]
	if w == nil {
		return Activation{}, false
	}
	if held := m.byID[h.HeldItemID]; held != nil && h.HeldItemID != 0 {
		ranked := held.rankUp()
		// The new weapon ends in the player's inventory, which the caller
		// takes it out of: it no longer lies on the ground.
		if !w.activated {
			w.ground = nil
		}
		end := m.endOfLifeLocked(w)
		return Activation{Assimilated: true, HeldItemID: h.HeldItemID, RankedUp: ranked, End: end, Stage: held.stage}, true
	}
	now := m.now()
	w.activated, w.reserved = true, false
	w.playerID, w.playerKarma, w.playerPK = h.ObjectID, h.Karma, h.PKKills
	w.nextAt = w.rollStageKills(roll)
	w.hungry = int32(w.def.DurationLost * 60)
	w.dailyAt, w.dailyRuns = now.Add(minute), 0
	w.dropAt = time.Time{}
	// The ground item, if any, is the holder's now.
	w.ground = nil
	row := w.row()
	m.writeLocked("insert", func(ctx context.Context, st Store) error { return st.Insert(ctx, row) })
	return Activation{Stage: w.stage}, true
}

// rollStageKills rolls how many kills the next stage takes: between half
// and one and a half times the weapon's stage kills, both included.
func (w *weapon) rollStageKills(roll Roll) int32 {
	lo := int(math.Round(float64(w.def.StageKills) * 0.5))
	hi := int(math.Round(float64(w.def.StageKills) * 1.5))
	return int32(lo + roll(hi-lo+1))
}

// rankUp takes w a stage up, short of its skill's top level.
func (w *weapon) rankUp() bool {
	if w.stage >= int32(w.def.Skill.Level) {
		return false
	}
	w.stage++
	return true
}

// Death is what a holder's death did to its weapon.
type Death struct {
	// Disappeared: the weapon ended (End). Otherwise it dropped: the holder
	// gets Karma and PKKills back, and the caller lays the weapon down and
	// reports where with PlaceOnGround.
	Disappeared bool
	End         EndOfLife
	// Drop is the weapon's drop when it did not disappear.
	Drop    Drop
	Karma   int32
	PKKills int32
}

// HolderDied settles itemID's weapon when its holder dies: it ends when
// the roll in a hundred is at most its disappear chance, and drops with
// its stage back to 1 otherwise. ok is false when the weapon is not held.
func (m *Manager) HolderDied(itemID int32, roll Roll) (Death, bool) {
	if m == nil {
		return Death{}, false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	w := m.byID[itemID]
	if w == nil {
		return Death{}, false
	}
	if !w.activated {
		return Death{}, false
	}
	if roll(100) <= w.def.DisappearChance {
		return Death{Disappeared: true, End: m.endOfLifeLocked(w)}, true
	}
	w.activated, w.dropped = false, true
	w.dailyAt = time.Time{}
	w.dropAt = m.now().Add(groundLifetime)
	w.stage = 1
	m.deleteRowLocked(w.def.ItemID)
	return Death{Drop: m.dropLocked(w), Karma: w.playerKarma, PKKills: w.playerPK}, true
}

// Kill counts a player kill by the holder playerID of itemID's weapon: its
// hunger is fed, and once enough kills are in the weapon goes up a stage
// and the count starts over. ok is false when playerID does not hold it.
func (m *Manager) Kill(itemID, playerID int32, roll Roll) (rankedUp bool, stage int32, ok bool) {
	if m == nil {
		return false, 0, false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	w := m.byID[itemID]
	if w == nil {
		return false, 0, false
	}
	if !w.activated || w.playerID != playerID {
		return false, 0, false
	}
	w.nbKills++
	w.hungry = int32(w.def.DurationLost * 60)
	if w.nbKills >= w.nextAt {
		w.nbKills = 0
		w.nextAt = w.rollStageKills(roll)
		rankedUp = w.rankUp()
	}
	return rankedUp, w.stage, true
}

// Held returns the weapon playerID holds and its stage, for a holder
// coming back into the world.
func (m *Manager) Held(playerID int32) (itemID, stage int32, ok bool) {
	if m == nil {
		return 0, 0, false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, w := range m.order {
		if w.activated && w.playerID == playerID {
			return w.def.ItemID, w.stage, true
		}
	}
	return 0, 0, false
}

// EndOfLife is a weapon's end, for the caller to apply.
type EndOfLife struct {
	ItemID int32
	// SkillID is the skill the weapon gave its holder.
	SkillID int32
	// Held: the weapon was held by HolderID, who gets Karma and PKKills
	// back and loses the weapon.
	Held     bool
	HolderID int32
	Karma    int32
	PKKills  int32
	// GroundObjectID is the ground item to take out of the world, when
	// the weapon was not held; 0 for none. GroundClaimed: the end already
	// holds its claim.
	GroundObjectID int32
	GroundClaimed  bool
}

// Expire ends itemID's weapon wherever it is. ok is false when it is not
// out.
func (m *Manager) Expire(itemID int32) (EndOfLife, bool) {
	if m == nil {
		return EndOfLife{}, false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	w := m.byID[itemID]
	if w == nil {
		return EndOfLife{}, false
	}
	if !w.active() {
		return EndOfLife{}, false
	}
	return m.endOfLifeLocked(w), true
}

// endOfLifeLocked ends w: its timers stop, its row goes and its state
// starts over. The caller holds mu.
func (m *Manager) endOfLifeLocked(w *weapon) EndOfLife {
	end := EndOfLife{ItemID: w.def.ItemID, SkillID: int32(w.def.Skill.ID)}
	if w.activated {
		end.Held = true
		end.HolderID, end.Karma, end.PKKills = w.playerID, w.playerKarma, w.playerPK
	} else if w.ground != nil {
		end.GroundObjectID = w.ground.ObjectID()
	}
	m.deleteRowLocked(w.def.ItemID)
	*w = weapon{def: w.def, stage: 1}
	return end
}

// Reminder is the time a holder is told it has left.
type Reminder struct {
	ItemID   int32
	HolderID int32
	Left     time.Duration
}

// Tick runs every timer due by now: the hunger check, which ends a weapon
// whose holder went too long without a kill and has the holder told its
// time left every hour; the life check, which ends a weapon past its end
// time and stores the state of the others; and the end of a weapon left on
// the ground for an hour.
func (m *Manager) Tick(now time.Time) ([]EndOfLife, []Reminder) {
	if m == nil {
		return nil, nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	var ends []EndOfLife
	var reminders []Reminder
	for _, w := range m.order {
		end, reminder, ended := m.tickLocked(w, now)
		reminders = append(reminders, reminder...)
		if ended {
			ends = append(ends, end)
		}
	}
	return ends, reminders
}

// tickLocked runs w's timers due by now, in the order they fall due.
func (m *Manager) tickLocked(w *weapon, now time.Time) (EndOfLife, []Reminder, bool) {
	var reminders []Reminder
	for {
		next, kind := w.nextTimer()
		if next.IsZero() || now.Before(next) {
			return EndOfLife{}, reminders, false
		}
		switch kind {
		case timerDaily:
			w.dailyAt = w.dailyAt.Add(minute)
			w.hungry--
			w.dailyRuns++
			if w.hungry <= 0 {
				return m.endOfLifeLocked(w), reminders, true
			}
			if w.dailyRuns%reminderEvery == 0 {
				left := time.Duration(w.endTime-now.UnixMilli()) * time.Millisecond
				reminders = append(reminders, Reminder{ItemID: w.def.ItemID, HolderID: w.playerID, Left: left})
			}
		case timerOverall:
			if now.UnixMilli() >= w.endTime {
				return m.groundEndLocked(w, reminders)
			}
			w.overallAt = w.overallAt.Add(minute)
			if w.activated {
				row := w.row()
				m.writeLocked("update", func(ctx context.Context, st Store) error { return st.Update(ctx, row) })
			}
		case timerDrop:
			if w.dropped && !w.activated {
				return m.groundEndLocked(w, reminders)
			}
			w.dropAt = time.Time{}
		}
	}
}

// gmEndLocked ends w for a game master. A weapon lying on the ground ends
// with its ground item claimed for the removal; while a pickup holds the
// item, the end leaves it to the pickup instead, dead: the pickup arms
// nothing with it. The caller holds mu.
func (m *Manager) gmEndLocked(w *weapon) EndOfLife {
	var claimed bool
	var held int32
	if !w.activated && w.ground != nil {
		if claimed = w.ground.Claim(); !claimed {
			held = w.ground.ObjectID()
		}
	}
	end := m.endOfLifeLocked(w)
	end.GroundClaimed = claimed
	if held != 0 {
		end.GroundObjectID = 0
		if m.dead == nil {
			m.dead = make(map[int32]struct{})
		}
		m.dead[held] = struct{}{}
	}
	return end
}

// TakeDead reports whether objectID is the ground item of a weapon a game
// master ended while a pickup held it, and forgets it: the caller takes the
// item out of the world. It answers for a weapon a reload dropped from the
// list, which is no longer cursed.
func (m *Manager) TakeDead(objectID int32) bool {
	if m == nil {
		return false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	_, dead := m.dead[objectID]
	delete(m.dead, objectID)
	return dead
}

// LetGo lets go of g, which a pickup that took nothing claimed. When g is
// the item of a weapon a game master ended meanwhile, it keeps the claim
// instead and reports true: the caller takes g out of the world.
func (m *Manager) LetGo(g Ground) bool {
	if m == nil {
		g.Release()
		return false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, dead := m.dead[g.ObjectID()]; dead {
		delete(m.dead, g.ObjectID())
		return true
	}
	g.Release()
	return false
}

// groundEndLocked ends w from its timers, with reminders already due. A
// weapon lying on the ground ends only once its end claims the ground
// item: while a pickup holds the item, the timer that came due stays due
// for the next tick, and the pickup either makes its picker the holder of
// the weapon, life and all, or lets the item go for that next try. The
// caller holds mu.
func (m *Manager) groundEndLocked(w *weapon, reminders []Reminder) (EndOfLife, []Reminder, bool) {
	claimed := false
	if !w.activated && w.ground != nil {
		if !w.ground.Claim() {
			return EndOfLife{}, reminders, false
		}
		claimed = true
	}
	end := m.endOfLifeLocked(w)
	end.GroundClaimed = claimed
	return end, reminders, true
}

type timerKind int

const (
	timerDaily timerKind = iota
	timerOverall
	timerDrop
)

// nextTimer returns w's earliest armed timer, zero when none is.
func (w *weapon) nextTimer() (time.Time, timerKind) {
	var at time.Time
	var kind timerKind
	for k, t := range [...]time.Time{timerDaily: w.dailyAt, timerOverall: w.overallAt, timerDrop: w.dropAt} {
		if t.IsZero() {
			continue
		}
		if at.IsZero() || t.Before(at) {
			at, kind = t, timerKind(k)
		}
	}
	return at, kind
}

// Restore loads the held weapons. A weapon whose time ran out while the
// server was down ends at once, its holder getting its karma and PK kills
// back and losing the weapon from its stored items.
func (m *Manager) Restore(ctx context.Context) error {
	if m == nil || m.store == nil {
		return nil
	}
	rows, err := m.store.Load(ctx)
	if err != nil {
		return err
	}
	// Released once m.mu is free: without a writer a release runs at once.
	var ended []EndOfLife
	defer func() {
		for _, end := range ended {
			m.ReleaseHolder(end)
		}
	}()
	m.mu.Lock()
	defer m.mu.Unlock()
	now := m.now()
	held := 0
	for _, row := range rows {
		w := m.byID[row.ItemID]
		if w == nil {
			continue
		}
		w.activated = true
		w.playerID, w.playerKarma, w.playerPK = row.PlayerID, row.PlayerKarma, row.PlayerPKKills
		w.nbKills, w.stage, w.nextAt = row.NbKills, row.CurrentStage, row.NumberBeforeNextStage
		w.hungry, w.endTime = row.HungryTime, row.EndTime
		if w.endTime-now.UnixMilli() <= 0 {
			ended = append(ended, m.endOfLifeLocked(w))
			continue
		}
		w.dailyAt, w.overallAt = now.Add(minute), now.Add(minute)
		held++
	}
	m.log.Info().Int("weapons", len(m.order)).Int("held", held).Msg("cursed weapons: restored")
	return nil
}

// ReleaseHolder stores what an ended weapon gives its former holder back,
// on the holder's persistence lane: the weapon taken out of its stored
// items, and its karma and PK kills. The item delete holds whether the
// holder is offline, online (where it repeats the destroy the caller
// already made) or leaving the world: queued after a logout's last item
// save, it is what keeps the weapon from coming back with the holder.
//
// The release is held and run again until it lands (persist.QueueWrite). A
// holder that went on playing meanwhile has newer rows, which a late release
// leaves alone: it no longer sets the karma and PK kills once a newer save of
// the holder carried them, and does nothing once the holder holds the weapon
// again. Call it without m.mu held.
func (m *Manager) ReleaseHolder(end EndOfLife) {
	if m == nil || m.store == nil || !end.Held {
		return
	}
	id, held := end.HolderID, m.held
	// made is the newest write older than the release; only the holder's lane
	// touches it. A closing worker, which refuses to note it, takes no newer
	// save either.
	made := uint64(math.MaxUint64)
	if held != nil && m.writes != nil {
		m.writes.Enqueue(id, func() { made = held.Made(id) })
	}
	m.write(id, "release holder", func(ctx context.Context, st Store) error {
		if held != nil {
			if err := held.WriteFirst(id); err != nil {
				return fmt.Errorf("held save of character %d: %w", id, err)
			}
		}
		if m.holds(id, end.ItemID) {
			return nil
		}
		if held != nil && held.Saved(id) > made {
			return st.TakeWeapon(ctx, id, end.ItemID)
		}
		return st.ReleaseHolder(ctx, id, end.ItemID, end.Karma, end.PKKills)
	})
}

// holds reports whether playerID holds itemID's weapon.
func (m *Manager) holds(playerID, itemID int32) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	w := m.byID[itemID]
	return w != nil && w.activated && w.playerID == playerID
}

func (w *weapon) row() Row {
	return Row{
		ItemID:                w.def.ItemID,
		PlayerID:              w.playerID,
		PlayerKarma:           w.playerKarma,
		PlayerPKKills:         w.playerPK,
		NbKills:               w.nbKills,
		CurrentStage:          w.stage,
		NumberBeforeNextStage: w.nextAt,
		HungryTime:            w.hungry,
		EndTime:               w.endTime,
	}
}

func (m *Manager) deleteRowLocked(itemID int32) {
	m.writeLocked("delete", func(ctx context.Context, st Store) error { return st.Delete(ctx, itemID) })
}

// writeLocked queues fn, a write of the cursed_weapons rows, while mu is
// held: they share one owner, so they land in the order the weapons changed.
func (m *Manager) writeLocked(what string, fn func(context.Context, Store) error) {
	m.write(persist.CursedWeaponsOwner, what, fn)
}

// write queues fn on ownerID's lane, or runs it at once without a writer. A
// write that keeps failing is held and run again until it lands
// (persist.QueueWrite), so running fn again, after it failed or after it
// landed unreported, must leave the same rows.
func (m *Manager) write(ownerID int32, what string, fn func(context.Context, Store) error) {
	if m.store == nil {
		return
	}
	store := m.store
	persist.RetryWrite(m.writes, ownerID, m.log, "cursed weapons: "+what, func(ctx context.Context) error { return fn(ctx, store) })
}
