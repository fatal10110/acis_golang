package cubic

import (
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/event"
	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
)

// raceHost checks what a set's cubics do while other goroutines change the
// set. Every grant has its own level, and ended is the highest level known to
// be over: raised only after the call that ended it, and every one before it,
// returned. The host reads ended in the call the tick makes just before it
// makes sure its cubic is still active, so acting for a level already ended
// by then breaks the set's promise.
type raceHost struct {
	fakeTarget
	t     *testing.T
	in    *sim.Inline
	queue *sim.Queue
	ended atomic.Int64

	// The rest belongs to the owner's queue.
	settled      int64 // ended, as the tick or the landing under way read it
	lastTick     map[int]time.Time
	casts, lands int
	stanceReads  int
}

func (h *raceHost) raise(level int64) {
	for {
		old := h.ended.Load()
		if level <= old || h.ended.CompareAndSwap(old, level) {
			return
		}
	}
}

func (h *raceHost) Queue() *sim.Queue { return h.queue }

func (h *raceHost) Dead() bool { return false }

// InAttackStance finds the owner at peace on every third tick, so the tick
// stops itself while another actor starts it again.
func (h *raceHost) InAttackStance() bool {
	h.stanceReads++
	return h.stanceReads%3 != 0
}

func (h *raceHost) Detached() bool {
	h.settled = h.ended.Load()
	return false
}

func (h *raceHost) PickEnemy(skillIDs []int, _ int) (int, Target, bool) {
	return skillIDs[0], fakeTarget{id: 2}, true
}
func (h *raceHost) PickHealTarget() (Target, bool) { return fakeTarget{id: 2}, true }

func (h *raceHost) Definition(ref modelskill.Ref) (*modelskill.Definition, bool) {
	now := h.in.Now()
	if last, ok := h.lastTick[ref.Level]; ok && now.Sub(last) < raceInterval {
		h.t.Errorf("cubic %d ticked %v after its last tick, want at least %v: two chains of ticks run", ref.Level, now.Sub(last), raceInterval)
	}
	h.lastTick[ref.Level] = now
	h.settled = h.ended.Load()
	return &modelskill.Definition{ID: ref.ID, Level: ref.Level}, true
}

func (h *raceHost) Emit(e event.Event) {
	use, ok := e.(event.MagicSkillUse)
	if !ok {
		return
	}
	h.casts++
	if int64(use.Level) <= h.settled {
		h.t.Errorf("cubic %d cast after it had ended", use.Level)
	}
}

func (h *raceHost) land(level int) {
	h.lands++
	if int64(level) <= h.settled {
		h.t.Errorf("a cast of cubic %d landed after the cubic had ended", level)
	}
}

func (h *raceHost) Heal(def *modelskill.Definition, _ Target) { h.land(def.Level) }

func (h *raceHost) ReadyStrike(def *modelskill.Definition, _ int, _ Target) func() {
	return func() { h.land(def.Level) }
}

const raceInterval = time.Second

// TestCubicsEndedByOtherActorsNeverAct lets the owner's queue tick while one
// actor grants and replaces cubics, one strips them and one enters the owner
// into combat stance, each on its own goroutine. An ended or replaced cubic
// neither casts nor lands a cast, and no cubic ever has two chains of ticks.
func TestCubicsEndedByOtherActorsNeverAct(t *testing.T) {
	const wantCasts, wantLands = 500, 100
	in := sim.NewInline(time.Unix(1000, 0))
	h := &raceHost{fakeTarget: fakeTarget{id: 1}, t: t, in: in, queue: in.NewQueue("owner"), lastTick: map[int]time.Time{}}
	var s Set
	s.SetHost(h)

	var (
		stop    atomic.Bool
		granted atomic.Int64
		wg      sync.WaitGroup
	)
	actor := func(act func(turn int)) {
		wg.Go(func() {
			for turn := 0; !stop.Load(); turn++ {
				act(turn)
				runtime.Gosched()
			}
		})
	}
	// The caster of a mass cubic. With no slots a new cubic replaces the one
	// before it, so once admitted every earlier level is over. A refresh
	// admits nothing: its level never acts.
	level := int64(100) // clear of the Life Cubic's level 8 display rule
	actor(func(turn int) {
		id := Storm
		if turn/16%2 == 1 {
			id = Life
		}
		level++
		g := Grant{ID: id, Level: int(level), Interval: raceInterval, Lifetime: 7 * raceInterval}
		if s.Grant(g, true, 0) {
			h.raise(level - 1)
		}
		granted.Store(level)
	})
	actor(func(turn int) {
		if turn%32 != 0 {
			return
		}
		over := granted.Load()
		if turn%64 == 0 {
			s.RemoveAll()
		} else {
			s.RemoveGivenByOthers()
		}
		h.raise(over)
	})
	actor(func(int) {
		for _, c := range s.Active() {
			c.Action()
		}
	})

	for !t.Failed() && (h.casts < wantCasts || h.lands < wantLands) {
		in.Advance(raceInterval / 4)
		runtime.Gosched()
	}
	stop.Store(true)
	wg.Wait()
}
