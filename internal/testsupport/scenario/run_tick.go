package scenario

import (
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
)

// drainLimit is how long tickAI waits for the NPCs' cycles.
const drainLimit = 10 * time.Second

// tickAI runs one AI cycle and lets it settle. On the real pool the live
// NPCs' queues are drained first, so what a cycle posted on to another NPC
// has run before the settle.
func (r *run) tickAI(t *testing.T) error {
	t.Helper()
	if err := r.srv.AI.Tick(); err != nil {
		return err
	}
	if !r.srv.DrivesClock() {
		r.drainNPCs(t)
	}
	r.srv.Settle(t)
	return nil
}

// drainNPCs waits until every live NPC's queue has run what was posted to
// it, the work those tasks posted to another NPC's queue included: it
// repeats a pass of barriers until one accepts nothing but its own. It
// gives up after drainLimit.
func (r *run) drainNPCs(t *testing.T) {
	t.Helper()
	queues := make([]*sim.Queue, 0, len(r.live))
	for _, h := range r.live {
		queues = append(queues, h.Queue())
	}
	deadline := time.After(drainLimit)
	for {
		var before uint64
		for _, q := range queues {
			before += q.Accepted()
		}
		barriers := 0
		for _, q := range queues {
			done := make(chan struct{})
			if !q.Post(func() { close(done) }) {
				continue
			}
			barriers++
			select {
			case <-done:
			case <-deadline:
				t.Logf("%s: an NPC's AI cycle did not finish in time; letting it go", r.sc.Name)
				return
			}
		}
		var after uint64
		for _, q := range queues {
			after += q.Accepted()
		}
		if after-before == uint64(barriers) {
			return
		}
	}
}
