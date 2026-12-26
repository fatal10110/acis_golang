package clanhall

import (
	"slices"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/clan"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/zone"
	"github.com/fatal10110/acis_golang/internal/gameserver/siege"
	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
	"github.com/fatal10110/acis_golang/shared/commons"
)

// registrationCloseMs is how long before its siege date a hall's
// registrations close.
const registrationCloseMs = 3_600_000

// NextSiegeDate is a hall's siege date set from now: schedule's days,
// months and years after now's date, in that order, at schedule's hour and
// minute on now's clock (resolved as commons.CalendarDate does), second 0,
// now's millisecond kept. The steps move the date alone, so a step landing
// where the clock changes offset keeps its day. schedule is the hall's
// scheduleConfig (days;months;years;hour;minute); a missing value counts as
// 0.
func NextSiegeDate(now time.Time, schedule []int) time.Time {
	at := func(i int) int {
		if i < len(schedule) {
			return schedule[i]
		}
		return 0
	}
	y, m, d := now.Date()
	y, m, d = time.Date(y, m, d+at(0), 0, 0, 0, 0, time.UTC).Date()
	y, m, d = addMonths(y, m, d, at(1))
	y, m, d = addMonths(y, m, d, 12*at(2))
	ms := now.Nanosecond() / int(time.Millisecond) * int(time.Millisecond)
	return commons.CalendarDate(y, m, d, at(3), at(4), 0, ms, now.Location())
}

// addMonths moves the date y-m-d n months, the day pinned to the last of
// the month it lands in when that month is shorter.
func addMonths(y int, m time.Month, d, n int) (int, time.Month, int) {
	first := time.Date(y, m+time.Month(n), 1, 0, 0, 0, 0, time.UTC)
	last := first.AddDate(0, 1, -1).Day()
	return first.Year(), first.Month(), min(d, last)
}

// decide runs step deciding under mu, then runs the world effects it
// decided, neither mu nor the halls' held. Effects of one siege run in the
// order they were decided: those decided while earlier ones still run, or
// wait for their notices (heardLocked), run after them, so the call may
// return before they ran.
func (s *HallSiege) decide(step func(fx *sim.Effects)) {
	var fx sim.Effects
	s.ss.mu.Lock()
	step(&fx)
	drain := s.st.effects.Queue(fx)
	s.ss.mu.Unlock()
	if drain {
		s.st.effects.Drain()
	}
}

// AfterEffects runs fn once the world effects of every step of the siege
// decided so far have run: at once when none is left, or later on the
// goroutine running them.
func (s *HallSiege) AfterEffects(fn func()) {
	s.decide(func(fx *sim.Effects) { fx.Add(fn) })
}

// heardLocked has the effects queued after it wait until every player has
// taken the notices st's effects before it posted. A step queues it ahead
// of what the players are shown directly (an announcement, a headquarters
// leaving, the script's NPCs), which would otherwise overtake the teleports
// and siege states still waiting on their queues. The effects then go on on
// the halls' queue.
func (ss *sieges) heardLocked(st *hallSiege, fx *sim.Effects) {
	if n := ss.notify; n != nil {
		st.effects.AddWait(fx, ss.queue, n.WhenHeard)
	}
}

// runStep runs a step of s, serialized with every other step: the
// script's override when it has one, else the base step. A step whose due
// reports false as its turn comes does not run.
func (s *HallSiege) runStep(due func() bool, override func(SiegeScript) func(SiegeBase), base func(SiegeBase)) {
	s.ss.stepMu.Lock()
	defer s.ss.stepMu.Unlock()
	if due != nil && !due() {
		return
	}
	b := SiegeBase{s: s}
	if sc := s.script(); sc != nil {
		if o := override(*sc); o != nil {
			o(b)
			return
		}
	}
	base(b)
}

// prepareStep closes the registrations, the siege starting after delay. due
// is nil for a close run at once, else the check that its timer is still
// the step armed last.
func (s *HallSiege) prepareStep(due func() bool, delay time.Duration) {
	s.runStep(due, func(sc SiegeScript) func(SiegeBase) {
		if sc.Prepare == nil {
			return nil
		}
		return func(b SiegeBase) { sc.Prepare(b, delay) }
	}, func(b SiegeBase) { b.Prepare(delay) })
}

// startStep starts the siege, its timer still the step armed last.
func (s *HallSiege) startStep(due func() bool) {
	s.runStep(due, func(sc SiegeScript) func(SiegeBase) { return sc.Start }, SiegeBase.Start)
}

// endStep ends the siege, once: an end whose turn comes with the siege no
// longer fought, another end having run first (the armed end and a script's
// End racing), does not run, and the win the script recorded for it is
// dropped so that it does not decide the next siege. due is nil for an end
// run at once, else the check that its timer is still the step armed last.
func (s *HallSiege) endStep(due func() bool) {
	s.runStep(func() bool {
		if !s.InProgress() {
			s.SetMissionAccomplished(false)
			s.ss.log.Debug().Int32("hall_id", s.st.id()).Msg("clanhall: siege end dropped, the siege is not fought")
			return false
		}
		return due == nil || due()
	}, func(sc SiegeScript) func(SiegeBase) { return sc.End }, SiegeBase.End)
}

// setSiege runs f, a change of the sieges' state, under stateMu. mu is held
// too: every change of a hall siege holds both, so a read holds either.
func (ss *sieges) setSiege(f func()) {
	ss.stateMu.Lock()
	defer ss.stateMu.Unlock()
	f()
}

// armLocked arms fire after d as st's only step: the step armed before it
// is stopped, and fire is handed the check that it is still the step armed
// last, which drops it once another step is armed or the task cancelled
// while its expiry was under way (#4693).
func (ss *sieges) armLocked(st *hallSiege, d time.Duration, fire func(due func() bool)) {
	var gen uint64
	ss.setSiege(func() {
		stopTaskLocked(st)
		gen = st.gen
	})
	due := func() bool {
		ss.stateMu.Lock()
		defer ss.stateMu.Unlock()
		return st.gen == gen
	}
	var t *sim.Timer
	if ss.queue != nil {
		t = ss.queue.After(max(d, 0), func() { fire(due) })
	}
	ss.setSiege(func() { st.task, st.armed = t, true })
}

// stopTaskLocked stops st's step armed last and drops its expiry if under
// way. stateMu is held.
func stopTaskLocked(st *hallSiege) {
	if st.task != nil {
		st.task.Stop()
		st.task = nil
	}
	st.gen++
}

// armPrepareLocked arms st's registrations' close an hour before its siege
// date, the siege then starting at that date.
func (ss *sieges) armPrepareLocked(st *hallSiege) {
	next := st.next
	s := &HallSiege{ss: ss, st: st}
	ss.armLocked(st, ss.siegeDelay(next-registrationCloseMs), func(due func() bool) {
		s.prepareStep(due, time.Duration(s.Date()-ss.now())*time.Millisecond)
	})
	ss.log.Info().Int32("hall_id", st.id()).Time("date", time.UnixMilli(next)).Msg("clanhall: siege scheduled")
}

// armEndLocked arms the end of st's siege after d.
func (ss *sieges) armEndLocked(st *hallSiege, d time.Duration) {
	ss.armLocked(st, d, (&HallSiege{ss: ss, st: st}).endStep)
}

// armStartLocked arms the start of st's siege after d.
func (ss *sieges) armStartLocked(st *hallSiege, d time.Duration) {
	ss.armLocked(st, d, (&HallSiege{ss: ss, st: st}).startStep)
}

// Instant closes the registrations now and starts the siege at once,
// reporting false when no script runs it.
func (s *HallSiege) Instant() bool {
	if s.script() == nil {
		return false
	}
	s.prepareStep(nil, 0)
	return true
}

// End ends the siege now, as its time running out does, reporting false
// when no script runs it. A siege no longer fought as the end's turn comes
// is left as it is (see endStep).
func (s *HallSiege) End() bool {
	if s.script() == nil {
		return false
	}
	s.endStep(nil)
	return true
}

// CancelTask stops the step armed last, its expiry dropped if under way.
func (s *HallSiege) CancelTask() {
	s.ss.stateMu.Lock()
	defer s.ss.stateMu.Unlock()
	stopTaskLocked(s.st)
}

func (s *HallSiege) script() *SiegeScript {
	s.ss.stateMu.Lock()
	defer s.ss.stateMu.Unlock()
	return s.st.script
}

// prepareLocked closes st's registrations: an owner that is a clan joins the
// attackers and the hall is remembered as owned, the hall is freed, the
// players of every clan are thrown out of its grounds, everyone is then
// told and the siege starts after delay. o is held for the whole step, so
// no other change of the owner slips in, and nobody reads the hall freed
// with its registrations still open.
func (ss *sieges) prepareLocked(st *hallSiege, o hallOwner, fx *sim.Effects, delay time.Duration) {
	owner := o.OwnerID()
	owned := owner > 0
	_, ownerIsClan := ss.clans.Get(owner)
	ss.setSiege(func() {
		st.previouslyOwned = owned
		if owned && ownerIsClan && !slices.Contains(st.attackers, owner) {
			st.attackers = append(st.attackers, owner)
			ss.saveAttackersLocked(st)
		}
	})
	o.Free()
	ss.banishLocked(st, fx, 0)
	ss.setSiege(func() { st.status = siege.StatusRegistrationOver })
	ss.armStartLocked(st, delay)
	ss.heardLocked(st, fx)
	ss.announceLocked(fx, siege.Message{ID: siege.MsgRegistrationTermEnded, CastleID: int(st.id())})
}

// startLocked starts st's siege. With no attacker, and the hall not the
// Fortress of Resistance, it is called off instead: the next date is set,
// the registrations open again and everyone is told. Otherwise the hall's
// doors stand again, everyone is thrown out of its grounds, its battlefield
// turns on, the attackers' members in the world take the attacker state,
// the siege is under way, the script spawns its NPCs and the siege ends
// once its length has passed.
func (ss *sieges) startLocked(st *hallSiege, fx *sim.Effects) {
	id := st.id()
	if len(st.attackers) == 0 && id != FortressOfResistance {
		ss.withOwner(id, func(o hallOwner) { ss.updateNextSiegeLocked(st, sim.ClockNow(ss.queue), o) })
		ss.armPrepareLocked(st)
		ss.setSiege(func() { st.status = siege.StatusRegistrationOpened })
		ss.announceLocked(fx, siege.Message{ID: siege.MsgSiegeCanceledNoInterest, CastleID: int(id)})
		return
	}
	s := &HallSiege{ss: ss, st: st}
	ss.respawnDoorsLocked(st, fx)
	ss.banishLocked(st, fx, -1)
	fx.Add(func() { s.withBattlefield(func(f *zone.Siege) { f.SetActive(true) }) })
	if n := ss.notify; n != nil {
		attackers := ss.resolveClans(st.attackers)
		fx.Add(func() { n.SetSiegeState(attackers, siege.StateAttacker) })
	}
	ss.setSiege(func() { st.status = siege.StatusInProgress })
	if sc := st.script; sc.SpawnNPCs != nil {
		ss.heardLocked(st, fx)
		fx.Add(sc.SpawnNPCs)
	}
	ss.armEndLocked(st, time.Duration(st.data.SiegeLength)*time.Millisecond)
}

// endLocked ends st's siege, winnerID being the clan the script names. A won
// siege gives the hall to the winner, if still a clan, and tells everyone;
// otherwise everyone is told of a draw. Everyone is told the siege is over,
// the battlefield turns off, the next date is set, the hall's doors stand
// again, the players of other clans than the owner's are thrown out of its
// grounds, each attacker loses its headquarters and its members in the
// world their siege state, the players still on the battlefield are
// flagged, the attackers are dropped, the registrations open again for the
// next siege and the script takes its NPCs away. o is held for the whole
// step, so nobody reads the new owner with the siege still fought.
func (ss *sieges) endLocked(st *hallSiege, o hallOwner, fx *sim.Effects, winnerID int32) {
	id := st.id()
	s := &HallSiege{ss: ss, st: st}
	winner, isClan := ss.clans.Get(winnerID)
	if st.accomplished && winnerID != 0 && isClan {
		o.Set(winner)
		ss.announceLocked(fx, siege.Message{ID: MsgClanDefeated, Text: winner.Name(), CastleID: int(id)})
	} else {
		ss.announceLocked(fx, siege.Message{ID: siege.MsgSiegeDraw, CastleID: int(id)})
	}
	ss.announceLocked(fx, siege.Message{ID: MsgSiegeFinished, CastleID: int(id)})
	ss.setSiege(func() { st.accomplished = false })
	fx.Add(func() { s.withBattlefield(func(f *zone.Siege) { f.SetActive(false) }) })
	ss.updateNextSiegeLocked(st, sim.ClockNow(ss.queue), o)
	ss.respawnDoorsLocked(st, fx)
	ss.banishLocked(st, fx, o.OwnerID())
	ss.releaseAttackersLocked(st, fx, o.OwnerID(), true)
	ss.armPrepareLocked(st)
	ss.setSiege(func() { st.status = siege.StatusRegistrationOpened })
	if sc := st.script; sc.UnspawnNPCs != nil {
		ss.heardLocked(st, fx)
		fx.Add(sc.UnspawnNPCs)
	}
}

// releaseAttackersLocked lets st's attackers go: each loses its
// headquarters and its members in the world their siege state, the players
// still on the battlefield are flagged and the attackers are dropped. With
// ordered set each headquarters leaves behind the notices before it, the
// siege states of the clans before its own included. A script letting the
// attackers go inside a step of its own does not wait: what it does next
// is not queued here and must stay behind the siege states.
func (ss *sieges) releaseAttackersLocked(st *hallSiege, fx *sim.Effects, ownerID int32, ordered bool) {
	s := &HallSiege{ss: ss, st: st}
	n := ss.notify
	for _, cl := range ss.resolveClans(st.attackers) {
		if ordered {
			ss.heardLocked(st, fx)
		}
		fx.Add(func() {
			cl.DropHeadquarters()
			if n != nil {
				n.SetSiegeState([]*clan.Clan{cl}, siege.StateNone)
			}
		})
	}
	if n != nil {
		id := st.id()
		fx.Add(func() { s.withBattlefield(func(f *zone.Siege) { n.FlagPvP(f, id, ownerID) }) })
	}
	ss.setSiege(func() {
		st.attackers = nil
		ss.saveAttackersLocked(st)
	})
}

// updateNextSiegeLocked sets st's next siege date from now and stores the
// hall's row.
func (ss *sieges) updateNextSiegeLocked(st *hallSiege, now time.Time, o hallOwner) {
	next := NextSiegeDate(now, st.data.ScheduleConfig).UnixMilli()
	ss.setSiege(func() { st.next = next })
	o.Store()
}

// banishLocked throws every player not of clan clanID out of st's grounds,
// everyone for -1.
func (ss *sieges) banishLocked(st *hallSiege, fx *sim.Effects, clanID int32) {
	if g := ss.grounds; g != nil {
		id := st.id()
		fx.Add(func() { g.BanishForeigners(id, clanID) })
	}
}

// respawnDoorsLocked stands st's doors again at full HP, closed.
func (ss *sieges) respawnDoorsLocked(st *hallSiege, fx *sim.Effects) {
	if n := ss.notify; n != nil && len(st.data.Gates) > 0 {
		gates := st.data.Gates
		fx.Add(func() { n.RespawnDoors(gates, false) })
	}
}

// announceLocked tells every player in the world m.
func (ss *sieges) announceLocked(fx *sim.Effects, m siege.Message) {
	if n := ss.notify; n != nil {
		fx.Add(func() { n.Announce(m) })
	}
}

// resolveClans resolves ids to the clans still existing, in order.
func (ss *sieges) resolveClans(ids []int32) []*clan.Clan {
	out := make([]*clan.Clan, 0, len(ids))
	for _, id := range ids {
		if cl, ok := ss.clans.Get(id); ok {
			out = append(out, cl)
		}
	}
	return out
}

// restoreDateLocked sets the next siege date of o's hall hallID from next,
// its stored row's, at boot: a date already passed is set anew from now and
// the row stored.
func (ss *sieges) restoreDateLocked(hallID int32, next int64, now time.Time, o hallOwner) {
	st := ss.byID[hallID]
	if next < now.UnixMilli() {
		ss.updateNextSiegeLocked(st, now, o)
		return
	}
	ss.setSiege(func() { st.next = next })
}
