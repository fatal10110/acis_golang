package summon

import (
	"sync"

	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
)

// MoveTo moves all of a's work onto q: its commands, movement and effects,
// its attack and cast timers, its offensive-follow recheck, and its
// owner-heal and lifetime tasks when they run. A corpse whose owner leaves
// moves to a queue of its own, since the owner's closes with the session,
// and a pet moves on to its owner's next session (RelinkOwner).
//
// Call it as the owner of the queue a leaves, and close that queue next, as
// part of the same hand-over or with the session it belongs to. Nothing
// armed on the left queue may act for a after the move:
//
//   - The recurring tasks are stopped there and started again on q.
//   - A one-shot timer in flight there (a walk's arrival, a swing's hit or
//     finish, a cast's steps) is not carried over. A corpse has none that
//     matters: its death stopped its walk, swing and cast. A pet revived
//     meanwhile loses the rest of the swing or cast it is in when its
//     owner's session takes it over, since closing the queue cancels every
//     timer left on it, an expiry already waiting to run included.
//   - A job the left queue accepted before the move still runs there; one
//     posted through Post is handed on to q.
func (a *Actor) MoveTo(q *sim.Queue) {
	// Movement reads the queue at each use, so this moves it as well.
	a.queue.Store(q)
	a.effects.SetQueue(q)
	if a.attack != nil {
		a.attack.SetQueue(q)
	}
	if a.cast != nil {
		a.cast.SetQueue(q)
	}
	a.moveOffensiveFollow()
	a.moveBabyHeal()
	a.moveLifeTask()
}

// followTask is a summon's offensive-follow recheck. mu orders its start and
// its moves, on the summon's queue, with its end: another actor's queue can
// take the summon out of the world.
type followTask struct {
	mu sync.Mutex
	// stop ends the running task, nil while none runs.
	stop func()
	// gone is set once the summon has left the world; the task never starts
	// again after that.
	gone bool
}

// StartOffensiveFollow starts a's offensive-follow recheck on its queue,
// where it runs until a leaves the world. It does nothing when a is already
// gone, has no brain or queue, or the recheck already runs.
func (a *Actor) StartOffensiveFollow() {
	t := &a.follow
	t.mu.Lock()
	defer t.mu.Unlock()
	q := a.Queue()
	if t.gone || t.stop != nil || a.brain == nil || q == nil {
		return
	}
	t.stop = a.brain.StartOffensiveFollowTicker(q)
}

// moveOffensiveFollow moves a running recheck onto a's queue, which a has
// just moved to: its next run is a full period away.
func (a *Actor) moveOffensiveFollow() {
	if a.stopOffensiveFollow(false) {
		a.StartOffensiveFollow()
	}
}

// stopOffensiveFollow stops a's recheck and reports whether it ran. gone
// also keeps it from ever starting again.
func (a *Actor) stopOffensiveFollow(gone bool) bool {
	t := &a.follow
	t.mu.Lock()
	defer t.mu.Unlock()
	if gone {
		t.gone = true
	}
	if t.stop == nil {
		return false
	}
	t.stop()
	t.stop = nil
	return true
}
