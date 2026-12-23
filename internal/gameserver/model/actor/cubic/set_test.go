package cubic

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/event"
	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
	"github.com/fatal10110/acis_golang/shared/model/location"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
)

type fakeTarget struct {
	id int32
	at location.Location
}

func (f fakeTarget) ObjectID() int32           { return f.id }
func (f fakeTarget) Position() (int, int, int) { return f.at.X, f.at.Y, f.at.Z }

// fakeHost is an owner whose cubics always find the target. It logs what they
// do, in order.
type fakeHost struct {
	fakeTarget
	event.Recorder
	queue                   *sim.Queue
	target                  fakeTarget
	dead, detached, atPeace bool
	onPick                  func()
	log                     []string
}

func (h *fakeHost) Emit(e event.Event) {
	h.log = append(h.log, fmt.Sprintf("%T", e))
	h.Recorder.Emit(e)
}
func (h *fakeHost) Queue() *sim.Queue    { return h.queue }
func (h *fakeHost) Dead() bool           { return h.dead }
func (h *fakeHost) Detached() bool       { return h.detached }
func (h *fakeHost) InAttackStance() bool { return !h.atPeace }

func (h *fakeHost) PickEnemy(skillIDs []int, _ int) (int, Target, bool) {
	if h.onPick != nil {
		h.onPick()
	}
	return skillIDs[0], h.target, true
}
func (h *fakeHost) PickHealTarget() (Target, bool) { return h.target, true }
func (h *fakeHost) Definition(ref modelskill.Ref) (*modelskill.Definition, bool) {
	return &modelskill.Definition{ID: ref.ID, Level: ref.Level}, true
}

func (h *fakeHost) Heal(def *modelskill.Definition, _ Target) {
	h.log = append(h.log, fmt.Sprintf("heal %d", def.Level))
}

func (h *fakeHost) ReadyStrike(def *modelskill.Definition, mAtk int, _ Target) func() {
	h.log = append(h.log, "ready")
	return func() { h.log = append(h.log, fmt.Sprintf("strike %d/%d", def.Level, mAtk)) }
}

func (h *fakeHost) casts() int { return event.Count[event.MagicSkillUse](&h.Recorder) }

// newOwned returns an empty set and its owner, on a virtual clock that moves
// only on Advance.
func newOwned() (*sim.Inline, *Set, *fakeHost) {
	in := sim.NewInline(time.Unix(1000, 0))
	h := &fakeHost{
		fakeTarget: fakeTarget{id: 1, at: location.Location{X: 10, Y: 20, Z: 30}},
		queue:      in.NewQueue("owner"),
		target:     fakeTarget{id: 2, at: location.Location{X: 40, Y: 50, Z: 60}},
	}
	s := &Set{}
	s.SetHost(h)
	return in, s, h
}

func grant(id ID, level int) Grant {
	return Grant{ID: id, Level: level, ActivationChance: 100, MAtk: 7, Interval: 5 * time.Second, Lifetime: time.Minute}
}

func wantIDs(t *testing.T, s *Set, want ...ID) {
	t.Helper()
	ids := make([]int, len(want))
	for i, id := range want {
		ids[i] = int(id)
	}
	if got := s.IDs(); !slices.Equal(got, ids) {
		t.Fatalf("IDs() = %v, want %v", got, ids)
	}
}

// CubicList.isFull is size() > the slot count, so one more cubic than the
// slots fits before the oldest is evicted.
func TestSetEvictsTheOldestPastTheCap(t *testing.T) {
	var s Set
	for _, id := range []ID{Storm, Vampiric} {
		if !s.Grant(grant(id, 1), false, 1) {
			t.Fatalf("granting %d reported a refresh, want an admission", id)
		}
	}
	wantIDs(t, &s, Storm, Vampiric)
	if s.Grant(grant(Storm, 1), false, 1) {
		t.Fatal("granting an active cubic reported an admission, want a refresh")
	}
	wantIDs(t, &s, Storm, Vampiric)
	s.Grant(grant(Life, 1), false, 1)
	wantIDs(t, &s, Vampiric, Life)
}

func TestSetRemoves(t *testing.T) {
	var s Set
	if s.RemoveAll() || s.RemoveGivenByOthers() {
		t.Fatal("removing from an empty set reported a removal")
	}
	s.Grant(grant(Storm, 1), false, 5)
	if s.RemoveGivenByOthers() {
		t.Fatal("RemoveGivenByOthers() reported a removal with only the owner's own cubic")
	}
	s.Grant(grant(Vampiric, 1), true, 5)
	s.Grant(grant(Life, 1), true, 5)
	if !s.RemoveGivenByOthers() {
		t.Fatal("RemoveGivenByOthers() reported no removal")
	}
	wantIDs(t, &s, Storm)
	if !s.RemoveAll() {
		t.Fatal("RemoveAll() reported no removal")
	}
	wantIDs(t, &s)
}

// The Life Cubic acts one interval after its grant, every interval, and its
// heal lands two seconds after the cast is shown. Its level 8 shows as 20.
func TestLifeCubicTicksFromItsGrant(t *testing.T) {
	in, s, h := newOwned()
	h.atPeace = true // the Life Cubic does not mind
	s.Grant(grant(Life, 8), false, 0)

	in.Advance(5*time.Second - time.Millisecond)
	if n := h.casts(); n != 0 {
		t.Fatalf("casts before the first interval = %d, want 0", n)
	}
	in.Advance(time.Millisecond)
	want := event.MagicSkillUse{
		CasterID: 1, CasterAt: h.at, TargetID: 2, TargetAt: h.target.at,
		SkillID: 4051, Level: 20, HitTime: 2000, ReuseDelay: 2000,
	}
	if got := event.Of[event.MagicSkillUse](&h.Recorder); len(got) != 1 || got[0] != want {
		t.Fatalf("casts = %+v, want [%+v]", got, want)
	}
	in.Advance(2 * time.Second)
	if want := []string{"event.MagicSkillUse", "heal 8"}; !slices.Equal(h.log, want) {
		t.Fatalf("log = %v, want %v", h.log, want)
	}
	in.Advance(3 * time.Second)
	if n := h.casts(); n != 2 {
		t.Fatalf("casts after two intervals = %d, want 2", n)
	}
}

// Every other cubic waits for combat stance. Entering it again does not
// restart the interval, leaving it stops the tick, and the next entry starts
// a new interval.
func TestCubicTicksOnlyInCombatStance(t *testing.T) {
	in, s, h := newOwned()
	s.Grant(grant(Storm, 3), false, 0)
	c := s.Active()[0]
	in.Advance(20 * time.Second)
	if n := h.casts(); n != 0 {
		t.Fatalf("casts before combat stance = %d, want 0", n)
	}

	c.Action()
	in.Advance(3 * time.Second)
	c.Action()
	in.Advance(2 * time.Second)
	if want := []string{"event.MagicSkillUse", "ready"}; !slices.Equal(h.log, want) {
		t.Fatalf("log one interval after the first entry = %v, want %v", h.log, want)
	}
	in.Advance(2 * time.Second)
	if got, want := h.log[len(h.log)-1], "strike 3/7"; got != want {
		t.Fatalf("landed %q, want %q", got, want)
	}

	h.atPeace = true
	in.Advance(3 * time.Second) // this tick finds the owner at peace
	h.atPeace = false
	in.Advance(10 * time.Second)
	if n := h.casts(); n != 1 {
		t.Fatalf("casts after leaving combat stance = %d, want still 1", n)
	}
	c.Action()
	in.Advance(5 * time.Second)
	if n := h.casts(); n != 2 {
		t.Fatalf("casts one interval after the next entry = %d, want 2", n)
	}
}

// A refresh restarts the lifetime with the new grant's and keeps the level
// and magic attack the cubic was admitted with.
func TestRefreshExtendsTheLifetimeAlone(t *testing.T) {
	in, s, h := newOwned()
	s.Grant(grant(Storm, 1), false, 0)
	c := s.Active()[0]
	in.Advance(50 * time.Second)
	stronger := grant(Storm, 9)
	stronger.MAtk = 99
	s.Grant(stronger, true, 0)

	c.Action()
	in.Advance(7 * time.Second)
	if got, want := h.log[len(h.log)-1], "strike 1/7"; got != want {
		t.Fatalf("landed %q, want %q", got, want)
	}
	if s.RemoveGivenByOthers() {
		t.Fatal("another player's refresh took over the owner's own cubic")
	}
	h.atPeace = true
	in.Advance(53*time.Second - time.Millisecond)
	wantIDs(t, s, Storm)
	in.Advance(time.Millisecond)
	wantIDs(t, s)
	if n := event.Count[event.CubicsChanged](&h.Recorder); n != 1 {
		t.Fatalf("CubicsChanged on expiry = %d, want 1", n)
	}
}

func TestDeadOwnerEndsTheCubic(t *testing.T) {
	in, s, h := newOwned()
	s.Grant(grant(Life, 1), false, 0)
	h.dead = true
	in.Advance(5 * time.Second)
	wantIDs(t, s)
	if want := []string{"event.CubicsChanged"}; !slices.Equal(h.log, want) {
		t.Fatalf("log = %v, want %v", h.log, want)
	}
}

// A cast under way does not land once its cubic is removed, even when the
// same id is active again, nor for an owner that died or left meanwhile.
func TestPendingCastIsDropped(t *testing.T) {
	for name, stop := range map[string]func(*Set, *fakeHost){
		"removed":   func(s *Set, _ *fakeHost) { s.RemoveAll() },
		"evicted":   func(s *Set, _ *fakeHost) { s.Grant(grant(Storm, 1), true, 0) },
		"regranted": func(s *Set, _ *fakeHost) { s.RemoveAll(); s.Grant(grant(Life, 2), false, 0) },
		"dead":      func(_ *Set, h *fakeHost) { h.dead = true },
		"detached":  func(_ *Set, h *fakeHost) { h.detached = true },
	} {
		t.Run(name, func(t *testing.T) {
			in, s, h := newOwned()
			s.Grant(grant(Life, 1), false, 0)
			in.Advance(5 * time.Second)
			stop(s, h)
			in.Advance(2 * time.Second)
			if want := []string{"event.MagicSkillUse"}; !slices.Equal(h.log, want) {
				t.Fatalf("log = %v, want %v", h.log, want)
			}
		})
	}
}

// A combat-stance entry can list a cubic, lose the race to an eviction, and
// start it afterwards: nothing runs, and the cubic granted under the same id
// lives its own lifetime.
func TestRemovedCubicStaysDead(t *testing.T) {
	in, s, h := newOwned()
	s.Grant(grant(Storm, 1), false, 0)
	evicted := s.Active()[0]
	s.Grant(grant(Viper, 1), true, 0)
	in.Advance(30 * time.Second)
	s.Grant(grant(Storm, 2), false, 0)

	evicted.Action()
	in.Advance(30*time.Second + time.Millisecond) // past the evicted cubic's lifetime
	if len(h.log) != 0 {
		t.Fatalf("log = %v, want nothing", h.log)
	}
	wantIDs(t, s, Storm)
}

// A cubic removed while its tick picks an enemy casts nothing.
func TestCubicRemovedWhileItPicksDoesNotCast(t *testing.T) {
	in, s, h := newOwned()
	h.onPick = func() { s.RemoveAll() }
	s.Grant(grant(Storm, 1), false, 0)
	s.Active()[0].Action()
	in.Advance(time.Minute)
	if len(h.log) != 0 {
		t.Fatalf("log = %v, want nothing", h.log)
	}
}

// A cubic stopped and started again while its tick picks an enemy leaves the
// act to the new run: one chain of ticks goes on, not two.
func TestCubicRestartedWhileItPicksTicksOnce(t *testing.T) {
	in, s, h := newOwned()
	s.Grant(grant(Storm, 1), false, 0)
	c := s.Active()[0]
	h.onPick = func() {
		h.onPick = nil
		s.Halt()
		c.Action()
	}
	c.Action()
	in.Advance(5 * time.Second)
	if n := h.casts(); n != 0 {
		t.Fatalf("casts of the stopped run = %d, want 0", n)
	}
	in.Advance(5 * time.Second)
	if n := h.casts(); n != 1 {
		t.Fatalf("casts one interval after the restart = %d, want 1", n)
	}
}

func TestHaltStopsTheTimersAndKeepsTheCubics(t *testing.T) {
	in, s, h := newOwned()
	s.Grant(grant(Life, 1), false, 1)
	s.Grant(grant(Storm, 1), false, 1)
	s.Halt()
	in.Advance(2 * time.Minute)
	wantIDs(t, s, Life, Storm)
	if len(h.log) != 0 {
		t.Fatalf("log = %v, want nothing", h.log)
	}
}

// A panicking tick reaches the caller (the owner's queue contains and logs
// it) and leaves the cubic able to start again on the next stance entry.
func TestPanickingTickCanStartAgain(t *testing.T) {
	in, s, h := newOwned()
	h.onPick = func() { panic("boom") }
	s.Grant(grant(Storm, 1), false, 0)
	c := s.Active()[0]
	c.Action()
	func() {
		defer func() {
			if p := recover(); p != "boom" {
				t.Fatalf("recovered %v, want boom", p)
			}
		}()
		in.Advance(5 * time.Second)
	}()
	h.onPick = nil
	in.Advance(10 * time.Second)
	if n := h.casts(); n != 0 {
		t.Fatalf("casts after a panicking tick = %d, want 0 (no reschedule)", n)
	}
	c.Action()
	in.Advance(5 * time.Second)
	if n := h.casts(); n != 1 {
		t.Fatalf("casts after the restart = %d, want 1", n)
	}
}
