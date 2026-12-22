package zonepulse

import (
	"sync"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/zone"
	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
)

const (
	disabledInitial = time.Second
	disabledReuse   = 6 * time.Second
)

// disabledZone is a disabled effect zone with one skill, alone in its index,
// and the pulses built over it.
func disabledZone(t *testing.T, cfg Config) (*zone.Effect, *zone.Index, *Pulses) {
	t.Helper()
	z := zone.NewEffect(1, box(t))
	z.InitialDelay, z.ReuseDelay = disabledInitial, disabledReuse
	z.Skills = []zone.SkillRef{{ID: 4644, Level: 2}}
	z.SetEnabled(false)
	ix := zone.NewIndex()
	ix.Add(z)
	ps := New(ix, cfg)
	ix.Wire(&pulseEffects{pulses: ps})
	return z, ix, ps
}

func disabledConfig(in *sim.Inline, c *creature) Config {
	return Config{
		Queue: in.NewQueue("pulses"), Objects: objects{c.id: c},
		Skills:  skills{{ID: 4644, Level: 2}: {ID: 4644, Level: 2}},
		Effects: effects{},
	}
}

func assertArmed(t *testing.T, when string, in *sim.Inline, want bool) {
	t.Helper()
	if at, armed := in.NextTimer(); armed != want {
		t.Fatalf("%s: pulse armed = %t (due %v), want %t", when, armed, at, want)
	}
}

func assertLanded(t *testing.T, when string, c *creature, want int) {
	t.Helper()
	if got := c.takeLanded(); len(got) != want {
		t.Fatalf("%s: landed %v, want %d skills", when, got, want)
	}
}

// TestDisabledEffectPulseStopsOnceItsZoneIsEmpty pins that a disabled effect
// zone keeps pulsing only while it has occupants, and that the next entry
// starts a fresh task: its first pulse after the initial delay, then every
// reuse delay.
func TestDisabledEffectPulseStopsOnceItsZoneIsEmpty(t *testing.T) {
	in := sim.NewInline(time.Unix(0, 0))
	c := &creature{id: 1}
	z, ix, _ := disabledZone(t, disabledConfig(in, c))
	a := &occupant{id: c.id, class: zone.ClassPlayer}

	move(ix, a, inside)
	in.Advance(disabledInitial + 2*disabledReuse)
	assertArmed(t, "occupied", in, true)
	assertLanded(t, "occupied", c, 0)

	move(ix, a, outside)
	in.Advance(disabledReuse)
	assertArmed(t, "emptied", in, false)

	// Emptied before the first pulse of a task: that pulse stops it.
	move(ix, a, inside)
	move(ix, a, outside)
	in.Advance(disabledInitial)
	assertArmed(t, "emptied before the first pulse", in, false)

	move(ix, a, inside)
	z.SetEnabled(true)
	in.Advance(disabledInitial - time.Millisecond)
	assertLanded(t, "before the initial delay", c, 0)
	in.Advance(time.Millisecond)
	assertLanded(t, "first pulse of the fresh task", c, 1)
	in.Advance(disabledReuse)
	assertLanded(t, "second pulse of the fresh task", c, 1)
}

// TestZoneReloadsLeaveNoPulseOnTheSwappedOutZones pins that repeated zone
// reloads keep one pulse running for an occupied disabled zone: each
// swapped-out zone's task stops at its next pulse.
func TestZoneReloadsLeaveNoPulseOnTheSwappedOutZones(t *testing.T) {
	in := sim.NewInline(time.Unix(0, 0))
	c := &creature{id: 1}
	cfg := disabledConfig(in, c)
	_, ix, first := disabledZone(t, cfg)
	built := []*Pulses{first}
	tickers := func() (n int) {
		for _, ps := range built {
			for _, p := range ps.byZone {
				if p.ticker != nil {
					n++
				}
			}
		}
		return n
	}
	a := &occupant{id: c.id, class: zone.ClassPlayer}
	move(ix, a, inside)
	in.Advance(disabledReuse)

	for reload := 1; reload <= 3; reload++ {
		_, next, ps := disabledZone(t, cfg)
		built = append(built, ps)
		old := ix.Swap(next)
		ix.Rebase(a, inside, true)
		old.Clear()
		in.Advance(disabledReuse)
		if got := tickers(); got != 1 {
			t.Fatalf("after reload %d: %d live pulse tickers, want 1", reload, got)
		}
	}

	move(ix, a, outside)
	in.Advance(disabledReuse)
	if got := tickers(); got != 0 {
		t.Fatalf("after leaving: %d live pulse tickers, want 0", got)
	}
	assertArmed(t, "after leaving", in, false)
}

// TestEffectPulseSurvivesAnEntryBetweenItsLastLookAndItsStop puts an entry
// right after the pulse found the zone empty and before it releases the
// zone's latch, so the entry starts nothing itself.
func TestEffectPulseSurvivesAnEntryBetweenItsLastLookAndItsStop(t *testing.T) {
	in := sim.NewInline(time.Unix(0, 0))
	c := &creature{id: 1}
	z, ix, ps := disabledZone(t, disabledConfig(in, c))
	a := &occupant{id: c.id, class: zone.ClassPlayer}

	p := ps.byZone[z]
	tick := p.tick
	p.tick = func() bool {
		on := tick()
		if !on {
			move(ix, a, inside)
		}
		return on
	}

	move(ix, a, inside)
	move(ix, a, outside)
	in.Advance(disabledInitial)
	assertArmed(t, "entry racing the stop", in, true)

	z.SetEnabled(true)
	in.Advance(disabledInitial)
	assertLanded(t, "fresh task", c, 1)
}

// TestEffectPulseSurvivesAConcurrentEntry races an entry on another
// goroutine against the pulse that stops an empty zone's task: whichever
// runs first, the occupied zone keeps a pulse.
func TestEffectPulseSurvivesAConcurrentEntry(t *testing.T) {
	in := sim.NewInline(time.Unix(0, 0))
	c := &creature{id: 1}
	z, ix, _ := disabledZone(t, disabledConfig(in, c))
	a := &occupant{id: c.id, class: zone.ClassPlayer}

	for range 1000 {
		z.SetEnabled(false)
		move(ix, a, outside)
		in.Advance(disabledReuse)
		assertArmed(t, "emptied", in, false)
		// Arm a task and empty the zone again, so its first pulse stops it.
		move(ix, a, inside)
		move(ix, a, outside)
		in.Run()

		start := make(chan struct{})
		var wg sync.WaitGroup
		wg.Go(func() {
			<-start
			move(ix, a, inside)
		})
		close(start)
		in.Advance(disabledInitial)
		wg.Wait()
		in.Run()

		z.SetEnabled(true)
		in.Advance(disabledReuse)
		if got := c.takeLanded(); len(got) == 0 || got[0] != modelskill.ID(4644) {
			t.Fatalf("occupied zone landed %v within a reuse delay, want its skill: the entry lost its pulse", got)
		}
	}
}
