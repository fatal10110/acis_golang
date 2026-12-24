// Package persist runs database writes off the goroutines that mutate game
// state. Jobs for one owner run one at a time in the order they were
// enqueued, so a later save for an owner can never land before an earlier
// one.
package persist

import (
	"container/list"
	"context"
	"math"
	"sync"
	"time"

	"github.com/rs/zerolog"
)

// Lanes is how many goroutines run jobs. Every owner id maps to one lane:
// the services' ids (ServiceOwner and those after it) to a lane of their own,
// every other id to one of the rest by its value.
const Lanes = ownerLanes + 1

// ownerLanes is how many lanes the owners other than the services share.
const ownerLanes = 4

// ServiceOwner is the owner id of the game-wide services' writes that have no
// id of their own (castle manor). Only the services' ids are on its lane, so
// a slow service write never holds a player's saves, and every write queued
// under it lands in the order it was queued, one after another. No character,
// item, clan or list has this id.
const ServiceOwner int32 = math.MinInt32

// Worker runs persistence jobs on a fixed set of lanes. Each lane is one
// goroutine draining an unbounded FIFO, so Enqueue never blocks the caller.
//
// A nil *Worker runs every job inline on the caller, for code built without
// a worker.
type Worker struct {
	log   zerolog.Logger
	lanes [Lanes]lane
	done  sync.WaitGroup
}

// lane is one FIFO of jobs. mu guards every field below it; cond wakes the
// lane goroutine when jobs or closed change, and settled wakes a Flush
// waiting for owed work.
type lane struct {
	mu      sync.Mutex
	cond    sync.Cond
	settled sync.Cond
	jobs    []queuedJob
	// running is what is left of the jobs the lane goroutine has taken off
	// jobs, the one it is running first. Only that goroutine changes it.
	running []queuedJob
	closed  bool
	// owed is the work accepted on this lane that outlives the job that
	// started it, keyed by the order it was accepted in. A job that hands
	// itself back to the lane has returned but is not finished, so a Flush
	// that only waited for the jobs it can see would report a lane clear
	// while such work is still queued behind its own marker.
	owed     map[uint64]struct{}
	nextOwed uint64
	// held is each owner's writes that wait to be run again, in the order
	// they were made (see QueueWrite). An owner with none has no entry.
	// Only the lane goroutine changes it.
	held map[int32][]*heldWrite
	// heldCount is how many writes held has in all, kept so that reading it
	// does not walk the owners.
	heldCount int
	// unwritten is every accepted write that has not landed, held or still
	// queued, oldest first, for the shutdown to name. Its values are
	// *heldWrite.
	unwritten list.List
	nextWrite uint64
	// failed and lost are Stats.Failed and Stats.Lost of this lane's writes.
	failed, lost int
	// retrying is set while a RetryHeld round is under way.
	retrying bool
	// exited is set once the lane goroutine is done and takes no more writes.
	exited bool
}

// queuedJob is a job waiting on a lane, and when the lane accepted it.
type queuedJob struct {
	run func()
	at  time.Time
}

// New starts a worker's lane goroutines. Close stops them.
func New(log zerolog.Logger) *Worker {
	w := &Worker{log: log}
	w.done.Add(Lanes)
	for i := range w.lanes {
		l := &w.lanes[i]
		l.cond.L = &l.mu
		l.settled.L = &l.mu
		go w.run(l)
	}
	return w
}

// Enqueue appends job to ownerID's lane. It reports false, without running
// job, once the worker is closed.
func (w *Worker) Enqueue(ownerID int32, job func()) bool {
	if w == nil {
		job()
		return true
	}
	if !w.lane(ownerID).push(job) {
		w.log.Warn().Int32("owner_id", ownerID).Msg("persist: worker closed, job refused")
		return false
	}
	return true
}

// Owe records work accepted on ownerID's lane that outlives the job that
// started it: a job that gives the lane back rather than waiting on it, and
// comes back later to finish. Flush waits for that work too, so a caller that
// waits for a lane still learns when nothing it queued is outstanding. Every
// Owe has to be matched by one Settle, whichever way the work ends.
func (w *Worker) Owe(ownerID int32) Owed {
	if w == nil {
		return Owed{}
	}
	l := w.lane(ownerID)
	l.mu.Lock()
	defer l.mu.Unlock()
	l.nextOwed++
	if l.owed == nil {
		l.owed = make(map[uint64]struct{})
	}
	l.owed[l.nextOwed] = struct{}{}
	return Owed{lane: l, seq: l.nextOwed}
}

// Owed is one piece of work a lane is still waiting on. The zero value
// settles nothing, for code built without a worker.
type Owed struct {
	lane *lane
	seq  uint64
}

// Settle reports the work as finished, however it ended — written, dropped as
// superseded, or cancelled.
func (o Owed) Settle() {
	if o.lane == nil {
		return
	}
	o.lane.mu.Lock()
	defer o.lane.mu.Unlock()
	delete(o.lane.owed, o.seq)
	o.lane.settled.Broadcast()
}

// Flush waits until every job enqueued before the call on the lanes of
// ownerIDs has run and every piece of work those lanes already owed (Owe) has
// settled, or ctx ends. With no ownerIDs it waits on every lane.
//
// The writes held for ownerIDs (QueueWrite) are run once more first. One that
// fails again stays held and does not fail the Flush: a write the database
// keeps refusing must not hold its owner, or the owners it shares a lane
// with, for good.
func (w *Worker) Flush(ctx context.Context, ownerIDs ...int32) error {
	if w == nil {
		return nil
	}
	var lanes [Lanes]bool
	for _, id := range ownerIDs {
		lanes[LaneIndex(id)] = true
		// Refused only once the lane closes, whose drain runs them anyway.
		w.lane(id).push(func() { w.WriteHeld(id) })
	}
	var pending sync.WaitGroup
	for i := range w.lanes {
		if len(ownerIDs) > 0 && !lanes[i] {
			continue
		}
		// Taken before the marker: work owed after this point belongs to a
		// later caller, and waiting for it could hold this one open for as
		// long as the lane keeps busy.
		high := w.lanes[i].owedHigh()
		pending.Add(2)
		// A closed lane still runs every job it accepted before its
		// goroutine exits, and Close marks lanes closed before that drain
		// finishes, so a refused marker waits for the drain instead.
		if !w.lanes[i].push(pending.Done) {
			// ponytail: waits for every lane's drain, not just this one;
			// only reachable while Close is running, per-lane exit signal if
			// that window ever matters.
			go func() {
				w.done.Wait()
				pending.Done()
			}()
		}
		go w.lanes[i].waitSettled(high, pending.Done)
	}
	return wait(ctx, &pending)
}

// Close refuses new jobs, runs every job already enqueued, gives every held
// write one last attempt, and waits for the lane goroutines to exit, or for
// ctx to end. A held write that fails its last attempt is logged as lost.
func (w *Worker) Close(ctx context.Context) error {
	if w == nil {
		return nil
	}
	for i := range w.lanes {
		l := &w.lanes[i]
		l.mu.Lock()
		l.closed = true
		l.mu.Unlock()
		l.cond.Signal()
	}
	return wait(ctx, &w.done)
}

// owedHigh reports the last piece of work this lane has accepted.
func (l *lane) owedHigh() uint64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.nextOwed
}

// waitSettled calls done once nothing the lane owed up to high is left.
func (l *lane) waitSettled(high uint64, done func()) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for l.owedBefore(high) {
		l.settled.Wait()
	}
	done()
}

// owedBefore reports whether any work accepted up to high is still owed. It
// runs under l.mu.
func (l *lane) owedBefore(high uint64) bool {
	for seq := range l.owed {
		if seq <= high {
			return true
		}
	}
	return false
}

func (w *Worker) lane(ownerID int32) *lane {
	return &w.lanes[LaneIndex(ownerID)]
}

// LaneIndex is the lane ownerID's jobs run on.
func LaneIndex(ownerID int32) uint32 {
	if ownerID < serviceOwnersEnd {
		return ownerLanes
	}
	return uint32(ownerID) % ownerLanes
}

func (l *lane) push(job func()) bool {
	l.mu.Lock()
	if l.closed {
		l.mu.Unlock()
		return false
	}
	l.jobs = append(l.jobs, queuedJob{run: job, at: time.Now()})
	l.mu.Unlock()
	l.cond.Signal()
	return true
}

func (w *Worker) run(l *lane) {
	defer w.done.Done()
	for {
		l.mu.Lock()
		for len(l.jobs) == 0 && !l.closed {
			l.cond.Wait()
		}
		jobs := l.jobs
		l.jobs = nil
		l.running = jobs
		if len(jobs) == 0 && len(l.held) == 0 {
			l.exited = true
			l.mu.Unlock()
			return
		}
		l.mu.Unlock()
		if len(jobs) == 0 {
			// Closing, with writes still held. One at a time, so a job a
			// landing write queues runs before the next.
			w.runJob(l.writeLast)
			continue
		}
		for _, job := range jobs {
			w.runJob(job.run)
			l.mu.Lock()
			l.running = l.running[1:]
			l.mu.Unlock()
		}
	}
}

func (w *Worker) runJob(job func()) {
	defer func() {
		if r := recover(); r != nil {
			w.log.Error().Interface("panic", r).Msg("persist: recovered panic in job")
		}
	}()
	job()
}

func wait(ctx context.Context, wg *sync.WaitGroup) error {
	done := make(chan struct{})
	// Outlives an expired ctx only until wg drains; jobs bound their own I/O.
	go func() {
		wg.Wait()
		close(done)
	}()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Pause holds every lane at the point it is called: each lane runs the jobs
// enqueued before Pause, then waits; jobs enqueued after Pause wait behind
// it. The caller must call Run on the result exactly once, which is what
// releases the lanes.
//
// It lets a write that spans every owner (a table-wide reset) land between
// two sets of per-owner jobs: those already queued land before it, and those
// queued once Pause returns land after it.
func (w *Worker) Pause() *Paused {
	p := &Paused{release: make(chan struct{})}
	if w == nil {
		return p
	}
	for i := range w.lanes {
		p.arrived.Add(1)
		// A closed lane refuses the marker; it is draining what it already
		// holds and takes nothing new, so there is nothing to order against.
		if !w.lanes[i].push(func() {
			p.arrived.Done()
			<-p.release
		}) {
			p.arrived.Done()
		}
	}
	return p
}

// Paused is a hold on every lane taken by Pause.
type Paused struct {
	arrived sync.WaitGroup
	release chan struct{}
	once    sync.Once
}

// Run waits until every lane has run what was queued before Pause, calls fn
// with every lane held, and then releases the lanes. If ctx ends first it
// releases the lanes without calling fn and returns ctx's error.
func (p *Paused) Run(ctx context.Context, fn func() error) error {
	defer p.once.Do(func() { close(p.release) })
	if err := wait(ctx, &p.arrived); err != nil {
		return err
	}
	return fn()
}
