package clanhall

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/clan"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/zone"
	"github.com/fatal10110/acis_golang/internal/gameserver/siege"
	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/rs/zerolog"
)

// hallOwner is one hall's owner, as the hall sieges read and change it. It
// is valid only while the withOwner call that hands it out runs.
type hallOwner interface {
	// OwnerID is the clan owning the hall, 0 for none.
	OwnerID() int32
	// Set gives the hall to cl (Halls.setOwnerLocked).
	Set(cl *clan.Clan)
	// Free takes the hall from its owner (Halls.freeLocked).
	Free()
	// Store stores the hall's owner and next siege date.
	Store()
	// Bidding reports whether clanID bids on a hall at auction.
	Bidding(clanID int32) bool
}

// sieges runs the siegable halls' sieges. It shares with Halls only the
// halls' owners, which it reaches through withOwner, and the queue: the
// siege steps and script timers expire in one order with the leases and the
// auctions, whose messages and row writes would otherwise reorder.
//
// Locks, each taken before the ones after it:
//
//   - stepMu, held for a whole siege step, its script's override included,
//     and for the rest of a script's step (HallSiege.AfterNotices); or a
//     siege's registering, held for one clan's registration. The world
//     effects of a step that wait for its notices, the script's NPC hooks
//     among them, run later, on the queue, without it: those of one siege
//     still run one at a time, in the order decided (hallSiege.effects);
//   - mu, held for a whole change of the sieges. It guards cfg, notify, queue
//     and grounds;
//   - the halls' mu (withOwner), held for a change of a hall's owner and
//     while a clan joins the attackers;
//   - stateMu, a leaf held while calling nothing outside the halls. It guards
//     the sieges' state with mu (see hallSiege), and storedAttackers, flagWar
//     and decrees alone;
//   - fieldMu, held while a battlefield is switched, swept or read. The halls
//     read one under their mu as they clear a hall's grounds, so no code
//     holding it may take mu or the halls'.
//
// Halls never takes stepMu, registering or mu while it holds its own mu.
type sieges struct {
	clans  Clans
	writes Writer
	log    zerolog.Logger
	// withOwner runs f on hall hallID's owner, with every hall's owner,
	// lease and auction held still.
	withOwner func(hallID int32, f func(hallOwner))
	// byID and order, by id, never change.
	byID  map[int32]*hallSiege
	order []*hallSiege
	// store is set once at boot (restore), before the halls start.
	store SiegeStore

	stepMu sync.Mutex

	mu      sync.Mutex
	cfg     SiegeConfig
	notify  SiegeNotifier
	queue   *sim.Queue
	grounds Grounds

	stateMu         sync.Mutex
	storedAttackers map[int32][]int32
	flagWar         FlagWarRows
	decrees         map[int32]int

	fieldMu sync.Mutex
}

// newSieges returns the sieges of the siegable ones of halls, listed by
// id.
func newSieges(halls []*hall, clans Clans, writes Writer, log zerolog.Logger, withOwner func(int32, func(hallOwner))) *sieges {
	ss := &sieges{clans: clans, writes: writes, log: log, withOwner: withOwner, byID: map[int32]*hallSiege{}}
	for _, h := range halls {
		if h.data.IsSiegable() {
			st := &hallSiege{data: h.data}
			ss.byID[st.id()] = st
			ss.order = append(ss.order, st)
		}
	}
	return ss
}

// start runs the sieges on queue from now on, grounds clearing the halls'
// grounds.
func (ss *sieges) start(queue *sim.Queue, grounds Grounds) {
	ss.mu.Lock()
	defer ss.mu.Unlock()
	ss.queue, ss.grounds = queue, grounds
}

// get returns siegable hall hallID's siege.
func (ss *sieges) get(hallID int32) (*HallSiege, bool) {
	st, ok := ss.byID[hallID]
	if !ok {
		return nil, false
	}
	return &HallSiege{ss: ss, st: st}, true
}

// activeAt is Halls.ActiveSiegeAt.
func (ss *sieges) activeAt(x, y, z int) (*HallSiege, bool) {
	for _, st := range ss.order {
		s := &HallSiege{ss: ss, st: st}
		if f := s.Battlefield(); f != nil && f.Active() && f.ContainsPoint(x, y, z) && s.Scripted() {
			return s, true
		}
	}
	return nil, false
}

// attacking reports whether clanID attacks a hall's siege. It takes stateMu
// alone, so the halls may ask it under their mu.
func (ss *sieges) attacking(clanID int32) bool {
	ss.stateMu.Lock()
	defer ss.stateMu.Unlock()
	return ss.attackingLocked(clanID)
}

func (ss *sieges) attackingLocked(clanID int32) bool {
	return slices.ContainsFunc(ss.order, func(st *hallSiege) bool {
		return st.script != nil && slices.Contains(st.attackers, clanID)
	})
}

// besieging reports whether clanID attacks a hall siege being fought.
func (ss *sieges) besieging(clanID int32) bool {
	ss.stateMu.Lock()
	defer ss.stateMu.Unlock()
	return slices.ContainsFunc(ss.order, func(st *hallSiege) bool {
		return st.status == siege.StatusInProgress && slices.Contains(st.attackers, clanID)
	})
}

// date is siegable hall hallID's next siege date, in Unix milliseconds. It
// takes stateMu alone, so the halls may ask it under their mu.
func (ss *sieges) date(hallID int32) int64 {
	ss.stateMu.Lock()
	defer ss.stateMu.Unlock()
	return ss.byID[hallID].next
}

// dropAttackerLocked drops clanID from every siege's attackers, and stores
// it. mu is held.
func (ss *sieges) dropAttackerLocked(clanID int32) {
	ss.setSiege(func() {
		for _, st := range ss.order {
			ss.removeAttackerLocked(st, clanID)
		}
	})
}

// now is the time on the clock the halls run on, in Unix milliseconds.
func (ss *sieges) now() int64 {
	ss.mu.Lock()
	defer ss.mu.Unlock()
	return ss.nowLocked()
}

func (ss *sieges) nowLocked() int64 { return sim.ClockNow(ss.queue).UnixMilli() }

// siegeDelay is how long from now until ms, in Unix milliseconds.
func (ss *sieges) siegeDelay(ms int64) time.Duration {
	return time.Duration(ms-ss.nowLocked()) * time.Millisecond
}

// restore is Halls.RestoreSieges.
func (ss *sieges) restore(ctx context.Context, store SiegeStore) error {
	rows, err := store.LoadSiegeAttackers(ctx)
	if err != nil {
		return fmt.Errorf("load hall siege attackers: %w", err)
	}
	decrees, err := store.LoadRainbowDecrees(ctx)
	if err != nil {
		return fmt.Errorf("load rainbow springs decrees: %w", err)
	}
	flagWar, err := store.LoadFlagWar(ctx)
	if err != nil {
		return fmt.Errorf("load flag war registrations: %w", err)
	}
	ss.stateMu.Lock()
	defer ss.stateMu.Unlock()
	ss.store = store
	ss.flagWar = flagWar
	ss.storedAttackers = map[int32][]int32{}
	for _, r := range rows {
		ss.storedAttackers[r.HallID] = append(ss.storedAttackers[r.HallID], r.ClanID)
	}
	ss.decrees = map[int32]int{}
	for _, d := range decrees {
		ss.decrees[d.ClanID] = d.Count
	}
	return nil
}

func (ss *sieges) rainbowDecrees() map[int32]int {
	ss.stateMu.Lock()
	defer ss.stateMu.Unlock()
	out := make(map[int32]int, len(ss.decrees))
	maps.Copy(out, ss.decrees)
	return out
}

func (ss *sieges) addRainbowDecrees(clanID int32, count int) {
	ss.stateMu.Lock()
	defer ss.stateMu.Unlock()
	if ss.decrees == nil {
		ss.decrees = map[int32]int{}
	}
	ss.decrees[clanID] = count
	row := DecreeRow{ClanID: clanID, Count: count}
	ss.write("store rainbow springs decree", RainbowSprings, func(ctx context.Context, st SiegeStore) error {
		return st.AddRainbowDecree(ctx, row)
	})
}

func (ss *sieges) removeRainbowDecrees(clanID int32) (int, bool) {
	ss.stateMu.Lock()
	defer ss.stateMu.Unlock()
	count, ok := ss.decrees[clanID]
	delete(ss.decrees, clanID)
	ss.write("delete rainbow springs decree", RainbowSprings, func(ctx context.Context, st SiegeStore) error {
		return st.DeleteRainbowDecree(ctx, clanID)
	})
	return count, ok
}

func (ss *sieges) forgetRainbowDecrees(clanID int32) {
	ss.stateMu.Lock()
	defer ss.stateMu.Unlock()
	delete(ss.decrees, clanID)
}

func (ss *sieges) clearRainbowDecrees() {
	ss.stateMu.Lock()
	defer ss.stateMu.Unlock()
	clear(ss.decrees)
	ss.write("delete rainbow springs decrees", RainbowSprings, func(ctx context.Context, st SiegeStore) error {
		return st.DeleteRainbowDecrees(ctx)
	})
}

// bind is Halls.BindSiege.
func (ss *sieges) bind(hallID int32, script SiegeScript) (*HallSiege, bool) {
	st, ok := ss.byID[hallID]
	if !ok {
		return nil, false
	}
	ss.mu.Lock()
	defer ss.mu.Unlock()
	if st.script != nil || st.next == 0 {
		return nil, false
	}
	var stored []int32
	if hallID != RainbowSprings && !script.OwnAttackers {
		ss.stateMu.Lock()
		rows := ss.storedAttackers[hallID]
		ss.stateMu.Unlock()
		for _, id := range rows {
			if _, ok := ss.clans.Get(id); ok && !slices.Contains(stored, id) {
				stored = append(stored, id)
			}
		}
	}
	ss.setSiege(func() {
		st.script = &script
		st.attackers = append(st.attackers, stored...)
	})
	if ss.notify != nil {
		ss.armPrepareLocked(st)
	}
	return &HallSiege{ss: ss, st: st}, true
}

// run is Halls.RunSieges.
func (ss *sieges) run(cfg SiegeConfig, notify SiegeNotifier, fields []*zone.Siege) {
	ss.rebind(fields)
	if notify != nil {
		for _, st := range ss.order {
			if gates := st.data.Gates; len(gates) > 0 {
				notify.GuardDoors(gates, &HallSiege{ss: ss, st: st})
			}
		}
	}
	ss.mu.Lock()
	defer ss.mu.Unlock()
	ss.cfg, ss.notify = cfg, notify
	for _, st := range ss.order {
		if st.script != nil && !st.armed {
			ss.armPrepareLocked(st)
		}
	}
}

// rebind is Halls.RebindBattlefields.
func (ss *sieges) rebind(fields []*zone.Siege) {
	ss.fieldMu.Lock()
	defer ss.fieldMu.Unlock()
	for _, st := range ss.order {
		var next *zone.Siege
		for _, f := range fields {
			if int32(f.ResidenceID) == st.id() {
				next = f
				break
			}
		}
		if next != nil && st.field != nil && st.field.Active() {
			next.SetActive(true)
		}
		st.field = next
	}
}

// restartPoint is where s keeps clanID's players' restart to town.
func (s *HallSiege) restartPoint(clanID int32) (location.Location, bool) {
	s.ss.stateMu.Lock()
	defer s.ss.stateMu.Unlock()
	at, ok := s.st.restartPoints[clanID]
	return at, ok
}
