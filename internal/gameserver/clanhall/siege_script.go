package clanhall

import (
	"slices"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/clan"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/attackable"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/residence"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/zone"
	"github.com/fatal10110/acis_golang/internal/gameserver/siege"
	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
	"github.com/fatal10110/acis_golang/shared/model/location"
)

// SiegeBase is a hall siege as a step override of its script runs it: the
// siege and the base steps, which the override runs as part of its own. It
// is valid only while the override runs.
type SiegeBase struct {
	s *HallSiege
}

// Siege is the siege the step runs on.
func (b SiegeBase) Siege() *HallSiege { return b.s }

// Prepare runs the base close of the registrations: an owner that is a
// clan joins the attackers and the hall is remembered as owned, the hall is
// freed, everyone is thrown out of its grounds, everyone is told and the
// siege starts after delay.
func (b SiegeBase) Prepare(delay time.Duration) {
	b.s.decide(func(fx *sim.Effects) {
		b.s.ss.withOwner(b.s.st.id(), func(o hallOwner) { b.s.ss.prepareLocked(b.s.st, o, fx, delay) })
	})
}

// Start runs the base start of the siege (see startLocked).
func (b SiegeBase) Start() {
	b.s.decide(func(fx *sim.Effects) { b.s.ss.startLocked(b.s.st, fx) })
}

// End runs the base end of the siege, the script naming the winner first
// (see endLocked).
func (b SiegeBase) End() {
	var winner int32
	if sc := b.s.script(); sc != nil && sc.Winner != nil {
		winner = sc.Winner()
	}
	b.s.decide(func(fx *sim.Effects) {
		b.s.ss.withOwner(b.s.st.id(), func(o hallOwner) { b.s.ss.endLocked(b.s.st, o, fx, winner) })
	})
}

// The operations below are the parts a script's own steps are made of. None
// takes a step: an override and a script's other hooks may run them.

// Name is the hall's name.
func (s *HallSiege) Name() string { return s.st.data.Name }

// OwnerID is the clan owning the hall, 0 for none.
func (s *HallSiege) OwnerID() (id int32) {
	s.ss.withOwner(s.st.id(), func(o hallOwner) { id = o.OwnerID() })
	return id
}

// Spawns are the hall's spawn points of kind.
func (s *HallSiege) Spawns(kind residence.SpawnType) []location.Location {
	return slices.Clone(s.st.data.Spawns[kind])
}

// SetOwner gives the hall to clanID, reporting false for no clan (see
// Halls.SetOwner).
func (s *HallSiege) SetOwner(clanID int32) (ok bool) {
	s.ss.withOwner(s.st.id(), func(o hallOwner) {
		var cl *clan.Clan
		if cl, ok = s.ss.clans.Get(clanID); ok {
			o.Set(cl)
		}
	})
	return ok
}

// Free takes the hall from its owner (see Halls.Free).
func (s *HallSiege) Free() { s.ss.withOwner(s.st.id(), hallOwner.Free) }

// Registering reports whether the siege takes registrations.
func (s *HallSiege) Registering() bool { return s.Status() == siege.StatusRegistrationOpened }

// SiegeLength is how long the siege is fought.
func (s *HallSiege) SiegeLength() time.Duration {
	return time.Duration(s.st.data.SiegeLength) * time.Millisecond
}

// SetStatus sets where the siege stands in its cycle.
func (s *HallSiege) SetStatus(st siege.Status) {
	s.ss.mu.Lock()
	defer s.ss.mu.Unlock()
	s.ss.setSiege(func() { s.st.status = st })
}

// UpdateNextSiege sets the next siege's date from now and stores it.
func (s *HallSiege) UpdateNextSiege() {
	s.ss.mu.Lock()
	defer s.ss.mu.Unlock()
	s.ss.withOwner(s.st.id(), func(o hallOwner) { s.ss.updateNextSiegeLocked(s.st, sim.ClockNow(s.ss.queue), o) })
}

// WithRegistration runs register, one clan's registration with the siege from
// its first check through its payment to its joining, as a single step
// against every other registration of the hall: two clans never both take
// its last place, and a clan refused for a full siege has paid nothing.
// register may take the hall's locks; none is held while waiting here.
func (s *HallSiege) WithRegistration(register func()) {
	mu := &s.st.registering
	mu.Lock()
	defer mu.Unlock()
	register()
}

// AddAttacker makes clanID an attacker of the siege, and stores it,
// reporting false when no script runs the siege, the clan attacks it
// already, or it bids on a hall at auction: it could win both halls. The
// owners are held from that check to the joining, so that no bid of the
// clan slips in between.
func (s *HallSiege) AddAttacker(clanID int32) (added bool) {
	ss, st := s.ss, s.st
	ss.mu.Lock()
	defer ss.mu.Unlock()
	ss.withOwner(st.id(), func(o hallOwner) {
		if st.script == nil || clanID == 0 || o.Bidding(clanID) || slices.Contains(st.attackers, clanID) {
			return
		}
		ss.setSiege(func() {
			st.attackers = append(st.attackers, clanID)
			ss.saveAttackersLocked(st)
		})
		added = true
	})
	return added
}

// Bidding reports whether clanID bids on a hall at auction, which keeps it
// out of every hall's siege.
func (s *HallSiege) Bidding(clanID int32) (bidding bool) {
	s.ss.withOwner(s.st.id(), func(o hallOwner) { bidding = o.Bidding(clanID) })
	return bidding
}

// RemoveAttacker drops clanID from the attackers, and stores it, whatever
// the siege's status.
func (s *HallSiege) RemoveAttacker(clanID int32) {
	ss := s.ss
	ss.mu.Lock()
	defer ss.mu.Unlock()
	ss.setSiege(func() { ss.removeAttackerLocked(s.st, clanID) })
}

// ClearAttackers drops every attacker, and stores it.
func (s *HallSiege) ClearAttackers() {
	ss := s.ss
	ss.mu.Lock()
	defer ss.mu.Unlock()
	ss.setSiege(func() {
		if len(s.st.attackers) == 0 {
			return
		}
		s.st.attackers = nil
		ss.saveAttackersLocked(s.st)
	})
}

// ReleaseAttackers lets the attackers go: each loses its headquarters and
// its members in the world their siege state, the players still on the
// battlefield are flagged and the attackers are dropped, and stored.
func (s *HallSiege) ReleaseAttackers() {
	s.decide(func(fx *sim.Effects) { s.ss.releaseAttackersLocked(s.st, fx, s.OwnerID(), false) })
}

// RespawnDoors stands the hall's doors again at full HP, closed.
func (s *HallSiege) RespawnDoors() {
	s.decide(func(fx *sim.Effects) { s.ss.respawnDoorsLocked(s.st, fx) })
}

// BanishForeigners throws the players of other clans than the owner's out
// of the hall's grounds.
func (s *HallSiege) BanishForeigners() {
	s.decide(func(fx *sim.Effects) { s.ss.banishLocked(s.st, fx, s.OwnerID()) })
}

// SetBattlefieldActive turns the siege's battlefield on or off.
func (s *HallSiege) SetBattlefieldActive(on bool) {
	s.withBattlefield(func(f *zone.Siege) { f.SetActive(on) })
}

// Announce tells every player in the world m.
func (s *HallSiege) Announce(m siege.Message) {
	s.decide(func(fx *sim.Effects) { s.ss.announceLocked(fx, m) })
}

// TellClans tells m to the members in the world of each of clanIDs still a
// clan, clan by clan.
func (s *HallSiege) TellClans(clanIDs []int32, m siege.Message) {
	s.decide(func(fx *sim.Effects) {
		if n := s.ss.notify; n != nil {
			clans := s.ss.resolveClans(clanIDs)
			fx.Add(func() { n.TellClans(clans, m) })
		}
	})
}

// After runs fn on the halls' queue once d has passed and returns its
// timer, which Stop cancels; nil, running nothing, before the halls start.
func (s *HallSiege) After(d time.Duration, fn func()) *sim.Timer {
	s.ss.mu.Lock()
	q := s.ss.queue
	s.ss.mu.Unlock()
	if q == nil {
		return nil
	}
	return q.After(max(d, 0), fn)
}

// AfterNotices runs rest, the rest of a script's step, on the halls' queue
// once the siege's effects decided so far have run and every player has
// taken what was posted to it. The effects decided after it, the rests of
// later steps among them, wait for rest. It runs serialized with every siege
// step, but a step decided meanwhile, an end included, may take its turn
// first. Before the halls start, or once their queue closed, rest never
// runs.
func (s *HallSiege) AfterNotices(rest func()) {
	ss := s.ss
	s.decide(func(fx *sim.Effects) {
		q := ss.queue
		if q == nil {
			return
		}
		ss.heardLocked(s.st, fx)
		// The effects may run under stepMu, so rest takes it in a task of
		// its own, which the effects behind wait for.
		s.st.effects.AddWait(fx, q, func(then func()) {
			ran := q.Post(func() {
				defer then()
				ss.stepMu.Lock()
				defer ss.stepMu.Unlock()
				rest()
			})
			if !ran {
				then()
			}
		})
	})
}

// MinClanLevel is the clan level the hall sieges ask of a clan
// (ChSiegeClanMinLevel).
func (s *HallSiege) MinClanLevel() int {
	s.ss.mu.Lock()
	defer s.ss.mu.Unlock()
	return s.ss.cfg.MinClanLevel
}

// ArmPrepare arms the registrations' close an hour before the siege's date,
// as the step armed last.
func (s *HallSiege) ArmPrepare() {
	s.ss.mu.Lock()
	defer s.ss.mu.Unlock()
	s.ss.armPrepareLocked(s.st)
}

// ArmStart arms the siege's start after d, as the step armed last.
func (s *HallSiege) ArmStart(d time.Duration) {
	s.ss.mu.Lock()
	defer s.ss.mu.Unlock()
	s.ss.armStartLocked(s.st, d)
}

// ArmEnd arms the siege's end after d, as the step armed last.
func (s *HallSiege) ArmEnd(d time.Duration) {
	s.ss.mu.Lock()
	defer s.ss.mu.Unlock()
	s.ss.armEndLocked(s.st, d)
}

// SetClanRestartPoint makes at where clanID's players restart to town
// while the siege's battlefield is on and holds them.
func (s *HallSiege) SetClanRestartPoint(clanID int32, at location.Location) {
	s.ss.stateMu.Lock()
	defer s.ss.stateMu.Unlock()
	st := s.st
	if st.restartPoints == nil {
		st.restartPoints = map[int32]location.Location{}
	}
	st.restartPoints[clanID] = at
}

// DropClanRestartPoint drops clanID's restart point.
func (s *HallSiege) DropClanRestartPoint(clanID int32) {
	s.ss.stateMu.Lock()
	defer s.ss.stateMu.Unlock()
	delete(s.st.restartPoints, clanID)
}

// SetMiniGameWinner tells the hall's script that winner broke gourd in the
// hall's mini game. Without a script, or a script that keeps no mini game,
// nothing happens.
func (s *HallSiege) SetMiniGameWinner(gourd, winner attackable.Combatant) {
	if sc := s.script(); sc != nil && sc.MiniGameWinner != nil {
		sc.MiniGameWinner(gourd, winner)
	}
}
