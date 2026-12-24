package siege

import (
	"sync"

	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
)

// StepEffects runs the world effects of one siege's steps in the order the
// steps were decided, one at a time. An effect queued with AddWait holds
// those after it, without blocking anyone, until the players have taken the
// notices posted before it. The zero value is ready to use.
type StepEffects struct {
	// mu is a leaf: nothing is called while it is held.
	mu sync.Mutex
	// pending are the effects decided and not yet run; draining is set
	// while a goroutine runs them. waiting is set while the next ones wait
	// for the players to hear the notices before them, and parked once the
	// goroutine running them left them for heard to go on with, draining
	// staying set.
	pending  sim.Effects
	draining bool
	waiting  bool
	parked   bool
}

// Queue queues fx, a step's effects, behind those of the steps before it.
// Call it under the lock the steps are decided under, so that effects queue
// in the order their steps were decided. When it reports true the caller
// must call Drain once it released that lock; otherwise there is nothing to
// run, or whoever runs the effects before fx runs these too.
func (e *StepEffects) Queue(fx sim.Effects) (drain bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.pending = append(e.pending, fx...)
	if e.draining || len(e.pending) == 0 {
		return false
	}
	e.draining = true
	return true
}

// Drain runs the pending effects until none is left, or until the next ones
// wait for the players to hear a notice: heard goes on with them. A
// panicking effect frees the queue; the effects behind it run on the next
// step's call.
func (e *StepEffects) Drain() {
	done := false
	defer func() {
		if !done {
			e.mu.Lock()
			e.draining = false
			e.mu.Unlock()
		}
	}()
	for {
		e.mu.Lock()
		if e.waiting || len(e.pending) == 0 {
			e.parked = e.waiting
			e.draining = e.waiting
			done = true
			e.mu.Unlock()
			return
		}
		fn := e.pending[0]
		e.pending[0] = nil
		e.pending = e.pending[1:]
		e.mu.Unlock()
		fn()
	}
}

// AddWait has the effects added to fx after it wait until whenHeard calls
// back: every player has taken the notices posted by those before it. A
// step adds it ahead of what the players are shown directly, which would
// otherwise overtake the notices still waiting on their queues. The effects
// then go on on queue, or on the goroutine calling back when queue is nil
// or takes no more tasks.
func (e *StepEffects) AddWait(fx *sim.Effects, queue *sim.Queue, whenHeard func(then func())) {
	fx.Add(func() {
		e.mu.Lock()
		e.waiting = true
		e.mu.Unlock()
		whenHeard(func() { e.heard(queue) })
	})
}

// heard ends the wait AddWait queued. Effects left parked meanwhile go on.
func (e *StepEffects) heard(queue *sim.Queue) {
	e.mu.Lock()
	parked := e.parked
	e.waiting, e.parked = false, false
	e.mu.Unlock()
	if parked && (queue == nil || !queue.Post(e.Drain)) {
		e.Drain()
	}
}
