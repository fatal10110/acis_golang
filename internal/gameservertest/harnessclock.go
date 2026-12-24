package gameservertest

import (
	"os"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
)

// drivenStart is what the harness clock reads as a driven Boot starts: a
// Wednesday at 14:00, noon in the game. A fixed day keeps every weekly and
// daily schedule at the same distance whenever the tests run: the next
// calendar event is Saturday's, and night falls in the game two hours later.
// It is local time, as the calendars production reads are, and January is
// clear of daylight saving changes.
//
// The year lies ahead of the wall clock for the production code that checks
// an instant the server dated against time.Now itself (the saved reuse
// timers a login restores, a corpse's age for the corpse skills): it finds
// none of them expired, and leaves that to the harness clock. It also fits
// the packets' 32-bit unix seconds.
var drivenStart = time.Date(2036, time.January, 9, 14, 0, 0, 0, time.Local)

// BootTime is what the clock of a server booted now starts from: a fixed
// instant on the driven clock, the wall clock on the real pool. A test dates
// the rows and fixtures it hands Boot by it, and uses Server.Now after that.
// It knows neither WithDrivenClockStart nor WithRealPool: a test passing the
// first dates its fixtures by that start, the second by the wall clock.
func BootTime() time.Time {
	if os.Getenv(SimExecutorEnv) == "pool" {
		return time.Now()
	}
	return drivenStart
}

// Now reads the harness clock: the one Advance moves, or the wall clock on
// the real pool.
func (s *Server) Now() time.Time { return s.queues.now() }

// harnessClock is the one clock a Boot's subsystems read unless an option
// gives one its own. It is the inline executor's, so everything moves
// together through Advance; on the real pool, inline is nil and it is the
// wall clock.
type harnessClock struct {
	inline *sim.Inline
	start  time.Time
}

// newHarnessClock returns the clock of the executor WithRealPool or
// SimExecutorEnv selects, in that order of precedence. A driven one starts
// at start, or at drivenStart when that is zero.
func newHarnessClock(tb testing.TB, realPool bool, start time.Time) harnessClock {
	tb.Helper()
	mode := os.Getenv(SimExecutorEnv)
	if realPool {
		mode = "pool"
	}
	switch mode {
	case "pool":
		return harnessClock{start: time.Now()}
	case "", "inline":
		if start.IsZero() {
			start = drivenStart
		}
		return harnessClock{inline: sim.NewInline(start), start: start}
	default:
		tb.Fatalf("%s=%q: want pool or inline", SimExecutorEnv, mode)
		return harnessClock{}
	}
}

// Now reads the clock.
func (c harnessClock) Now() time.Time {
	if c.inline == nil {
		return time.Now()
	}
	return c.inline.Now()
}

// Dated is the wall clock plus the time Advance let pass. It feeds the
// respawn task, whose deadlines the NPC population takes from time.Now
// itself, so they still run out as Advance moves. On the real pool it is
// the wall clock alone.
func (c harnessClock) Dated() time.Time {
	if c.inline == nil {
		return time.Now()
	}
	return time.Now().Add(c.Now().Sub(c.start))
}

// own returns a clock that follows c and that the harness also moves alone.
// On the real pool it stands still in between, so a test counting its spans
// is not off by the wall time it took.
func (c harnessClock) own() *ownClock {
	base := c.Now
	if c.inline == nil {
		base = func() time.Time { return c.start }
	}
	return &ownClock{base: base}
}
