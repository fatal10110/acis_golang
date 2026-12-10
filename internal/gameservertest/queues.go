package gameservertest

import (
	"context"
	"errors"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
)

// SimExecutorEnv selects what actor queues drain on for a test run:
// "inline" (the default) is sim.Inline, one global FIFO run by a single
// goroutine, with a clock that moves only when a test lets time pass
// (Server.Advance, Server.AdvanceUntil, client reads); "pool" is the
// production sim.Pool, one worker per GOMAXPROCS, on the wall clock.
const SimExecutorEnv = "ACIS_SIM_EXECUTOR"

// queues is the harness executor. It records every queue it creates so
// Settle can wait for the work already posted to them.
type queues struct {
	newQueue func(id string) *sim.Queue
	// inline, advance and advanceThen are set on the inline executor: the
	// loop, a call that moves its clock by d on the runner and runs what
	// comes due, and one that runs then at the new instant ahead of the
	// timers due exactly at it.
	inline      *sim.Inline
	advance     func(d time.Duration)
	advanceThen func(d time.Duration, then func())
	// passOfSuite is set when SimExecutorEnv, not WithRealPool, put the
	// test on the real pool: the suite's inline pass covers it too.
	passOfSuite bool
	// stop stops the executor.
	stop func()

	mu  sync.Mutex
	all []*sim.Queue
}

func (q *queues) NewQueue(id string) *sim.Queue {
	queue := q.newQueue(id)
	q.mu.Lock()
	q.all = append(q.all, queue)
	q.mu.Unlock()
	return queue
}

// errTimersUndelivered reports a timer that stayed due for
// shutdownDrainTimeout without the wall clock delivering its expiry.
var errTimersUndelivered = errors.New("due timers were not delivered")

// errUnsettled reports actor queues that kept a task pending past
// shutdownDrainTimeout.
var errUnsettled = errors.New("actor queues did not settle")

// settle waits until every task posted to a still-open queue has run, those
// it posted in turn included, and until a closed queue's in-flight drain has
// returned. A task can close its own queue and keep running (a corpse's decay
// closes the corpse's queue partway through its despawn cleanup); its queue
// then refuses the barrier post, but the rest of that task's work still has
// to land before settle returns. One goroutine waits on every closed queue: a
// long test closes many, and suites settle before every read.
//
// One pass posts a barrier to each queue in turn, so a task of a later queue
// can post to a queue whose barrier already ran (a monster's reaction posting
// the effect it casts onto the player's queue). On the inline executor a
// timer armed already due (a cast that lands at once) fires only when the
// runner next looks for work, which a barrier does not wait for. Settle
// therefore runs the runner's due work around each pass, and repeats the pass
// until one accepts nothing but its own barriers. On the pool such a timer
// posts its task from the wall clock's goroutine a moment after arming, which
// is not accepted work either, so each pass also waits for the expiries
// already due; a delivered one is accepted work and forces another pass.
func (q *queues) settle() error {
	deadline := time.After(shutdownDrainTimeout)
	for {
		before := q.accepted()
		q.runDue()
		barriers, err := q.pass(deadline)
		if err != nil {
			return err
		}
		q.runDue()
		if q.advance == nil {
			if err := q.awaitDueTimers(time.Now()); err != nil {
				return err
			}
		}
		if q.accepted()-before == barriers {
			return nil
		}
	}
}

// awaitDueTimers waits until the wall clock's goroutine has delivered every
// timer expiry that was due at end, the instant the sleep returned, so a timer
// set for the instant a sleep ends has posted its task before settle runs: a
// timer fires on a goroutine of its own
// a moment after its deadline, and a barrier posted in that gap would not wait
// for it. The pool runs them on its own; the inline runner fires what is due
// when it advances.
func (q *queues) awaitDueTimers(end time.Time) error {
	deadline := time.Now().Add(shutdownDrainTimeout)
	for q.dueTimers(end) {
		if time.Now().After(deadline) {
			return errTimersUndelivered
		}
		time.Sleep(time.Millisecond)
	}
	return nil
}

// dueTimers reports whether any queue created so far holds a timer that was
// due at end and whose expiry is not yet delivered. end is fixed by the caller:
// a timer that comes due after the span ended belongs to the next one.
func (q *queues) dueTimers(end time.Time) bool {
	q.mu.Lock()
	all := append([]*sim.Queue(nil), q.all...)
	q.mu.Unlock()
	for _, queue := range all {
		if queue.DueTimers(end) {
			return true
		}
	}
	return false
}

// runDue has the inline runner run the tasks posted and the timers already
// due, without moving the clock. The pool runs them on its own.
func (q *queues) runDue() {
	if q.advance != nil {
		q.advance(0)
	}
}

// accepted sums what every queue created so far has accepted.
func (q *queues) accepted() (total uint64) {
	q.mu.Lock()
	all := append([]*sim.Queue(nil), q.all...)
	q.mu.Unlock()
	for _, queue := range all {
		total += queue.Accepted()
	}
	return total
}

// pass posts one barrier to each queue created so far and waits for it, then
// waits out the in-flight drains of the queues that refused it. It returns
// how many barriers the queues accepted.
func (q *queues) pass(deadline <-chan time.Time) (barriers uint64, err error) {
	q.mu.Lock()
	all := append([]*sim.Queue(nil), q.all...)
	q.mu.Unlock()
	var closed []*sim.Queue
	for _, queue := range all {
		done := make(chan struct{})
		if !queue.Post(func() { close(done) }) {
			closed = append(closed, queue)
			continue
		}
		barriers++
		select {
		case <-done:
		case <-deadline:
			return barriers, errUnsettled
		}
	}
	if len(closed) == 0 {
		return barriers, nil
	}
	done := make(chan struct{})
	go func() {
		for _, queue := range closed {
			sim.RunOwned(queue, func() {})
		}
		close(done)
	}()
	select {
	case <-done:
		return barriers, nil
	case <-deadline:
		return barriers, errUnsettled
	}
}

// newQueues starts the executor WithRealPool or SimExecutorEnv selects, in
// that order of precedence; its stop field stops it. The pool executor is
// pool, the shared graph's; the inline executor leaves it unused. Register
// stop before anything whose cleanup still posts to queues (the listener,
// whose connection handlers detach players on their queues).
func newQueues(tb testing.TB, pool *sim.Pool, realPool bool, start time.Time) *queues {
	tb.Helper()
	mode := os.Getenv(SimExecutorEnv)
	if realPool {
		mode = "pool"
	}
	switch mode {
	case "pool":
		pool.Start(context.Background())
		stop := func() {
			ctx, cancel := context.WithTimeout(context.Background(), shutdownDrainTimeout)
			defer cancel()
			if err := pool.Stop(ctx); err != nil {
				tb.Errorf("stop sim pool: %v", err)
			}
		}
		return &queues{newQueue: pool.NewQueue, passOfSuite: !realPool, stop: stop}
	case "", "inline":
		return newInline(start)
	default:
		tb.Fatalf("%s=%q: want pool or inline", SimExecutorEnv, mode)
		return nil
	}
}

// startInline is newInline, stopped on cleanup.
func startInline(tb testing.TB, start time.Time) *queues {
	q := newInline(start)
	cleanup(tb, q.stop)
	return q
}

// newInline runs a sim.Inline loop on one runner goroutine, which is the
// only caller of Run and Advance. Connection goroutines post each frame's
// work and wait for it, so the runner runs posted tasks on its own as soon as
// Ready reports them; its clock moves only through the returned advance.
func newInline(start time.Time) *queues {
	if start.IsZero() {
		start = time.Now()
	}
	inline := sim.NewInline(start)
	type step struct {
		d    time.Duration
		then func()
		done chan struct{}
	}
	steps := make(chan step)
	stop, stopped := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(stopped)
		for {
			inline.Advance(0) // runs tasks and the timers already due
			select {
			case s := <-steps:
				if s.then == nil {
					inline.Advance(s.d)
				} else {
					// The timers due at the new instant fire on the next
					// pass, after the tasks then posts.
					inline.AdvanceBefore(s.d)
					s.then()
				}
				close(s.done)
			case <-stop:
				inline.Run()
				return
			case <-inline.Ready():
			}
		}
	}()
	run := func(s step) {
		steps <- s
		<-s.done
	}
	return &queues{
		newQueue: inline.NewQueue,
		inline:   inline,
		stop: func() {
			close(stop)
			<-stopped
		},
		advance: func(d time.Duration) {
			run(step{d: d, done: make(chan struct{})})
		},
		advanceThen: func(d time.Duration, then func()) {
			run(step{d: d, then: then, done: make(chan struct{})})
		},
	}
}

// OpenActorQueues counts the actor queues created so far that still accept a
// task. Every queue belongs to an actor that owns it until it detaches, so a
// queue left open with nobody behind it is a leak; posting a no-op is the
// only way to ask a queue whether it is still open.
func (s *Server) OpenActorQueues() int {
	s.queues.mu.Lock()
	all := append([]*sim.Queue(nil), s.queues.all...)
	s.queues.mu.Unlock()
	open := 0
	for _, queue := range all {
		if queue.Post(func() {}) {
			open++
		}
	}
	return open
}
