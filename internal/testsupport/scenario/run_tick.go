package scenario

import (
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
)

// holdLimit is how long a held character queue waits for the NPCs' cycles
// before it is let go: an NPC cycle that waits on the character's queue
// would otherwise wait for ever.
const holdLimit = 10 * time.Second

// tickAI runs one AI cycle and lets it settle.
//
// On the inline executor the NPCs' cycles run to the end before a task they
// posted to the character's queue starts. On the real pool that task starts
// as soon as it is posted, in the middle of the cycle: a hook that sends the
// character away (a teleport) takes it off the grid before the cycle's own
// desire pruning reads who the NPC still knows, and the desires the hook
// queued are dropped. So on the pool the character's queue is held while
// the live NPCs' queues drain, then released: what a cycle asks of the
// character runs after the cycle, as it does inline.
//
// This pins the order the design has today, not one the pool guarantees in
// production, and it is not the reference behavior: there the teleport
// happens inside the hook, so the same cycle prunes the desires. Remove the
// hold when #5602 makes the caller's view of the teleport deterministic.
func (r *run) tickAI(t *testing.T) error {
	t.Helper()
	release := func() {}
	if !r.srv.DrivesClock() {
		release = r.holdPlayer(t)
	}
	defer release()
	if err := r.srv.AI.Tick(); err != nil {
		return err
	}
	if !r.srv.DrivesClock() {
		r.drainNPCs(t)
	}
	release()
	r.srv.Settle(t)
	return nil
}

// holdPlayer stops the character's queue from running tasks until the
// returned release is called (more than once is fine), and returns once the
// queue is stopped. It is a no-op when the character's queue is closed.
func (r *run) holdPlayer(t *testing.T) (release func()) {
	t.Helper()
	gate := make(chan struct{})
	held := make(chan struct{})
	if !r.srv.PlayerQueue(t, r.player).Post(func() {
		close(held)
		<-gate
	}) {
		return func() {}
	}
	<-held
	released := false
	return func() {
		if !released {
			released = true
			close(gate)
		}
	}
}

// drainNPCs waits until every live NPC's queue has run what was posted to
// it, the work those tasks posted to another NPC's queue included: it
// repeats a pass of barriers until one accepts nothing but its own. It
// gives up after holdLimit.
func (r *run) drainNPCs(t *testing.T) {
	t.Helper()
	queues := make([]*sim.Queue, 0, len(r.live))
	for _, h := range r.live {
		queues = append(queues, h.Queue())
	}
	deadline := time.After(holdLimit)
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
				t.Logf("%s: an NPC's AI cycle did not finish while the character's queue was held; letting it go", r.sc.Name)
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
