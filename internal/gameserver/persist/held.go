package persist

import (
	"container/list"
	"context"
	"errors"
	"time"

	"github.com/fatal10110/acis_golang/internal/commons/scheduler"
	"github.com/rs/zerolog"
)

const (
	// HeldRetryTick is how often the held writes are run again.
	HeldRetryTick = time.Minute
	// heldRetryTimeout bounds one attempt at a held write while the worker
	// runs. It is short because every owner of the lane waits behind it.
	heldRetryTimeout = 2 * time.Second
)

// ErrWritesHeld reports rows left alone because an older write of the same
// owner has not landed yet (Worker.Holds).
var ErrWritesHeld = errors.New("older writes are still held")

// heldWrite is one write QueueWrite accepted. Only its lane's goroutine
// touches tries.
type heldWrite struct {
	owner int32
	log   zerolog.Logger
	msg   string
	fn    func(context.Context) error
	tries int
	// seq orders the writes of a lane by when they were accepted.
	seq uint64
	// at is when the write was accepted, and elem its place among the lane's
	// unwritten ones.
	at   time.Time
	elem *list.Element
	// lost is set once the write is counted as lost, under its lane's mu.
	lost bool
}

// attempt runs the write once and logs a failure; holds marks the failure
// that leaves the write held.
func (h *heldWrite) attempt(timeout time.Duration, holds bool) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	h.tries++
	err := h.fn(ctx)
	if err != nil {
		e := h.log.Error().Err(err).Int("attempt", h.tries)
		if holds {
			e = e.Bool("held", true)
		}
		e.Msg(h.msg)
	}
	return err
}

// logLost reports a write the shutdown ends without.
func (h *heldWrite) logLost() {
	h.log.Error().Int("attempts", h.tries).Msg(h.msg + ": write lost at shutdown")
}

// queueWrite queues h on its owner's lane. A lane that is closing takes a
// write until its goroutine is done, so a held write landing at shutdown can
// still queue the write that follows from it.
func (w *Worker) queueWrite(h *heldWrite) bool {
	l := w.lane(h.owner)
	l.mu.Lock()
	if l.exited {
		l.mu.Unlock()
		return false
	}
	l.nextWrite++
	h.seq = l.nextWrite
	h.at = time.Now()
	h.elem = l.unwritten.PushBack(h)
	l.jobs = append(l.jobs, queuedJob{run: func() { l.runWrite(h) }, at: h.at})
	l.mu.Unlock()
	l.cond.Signal()
	return true
}

// WriteHeld runs the writes held for ownerID, oldest first, until one fails.
// Call it from a job on ownerID's lane that saves rows the held writes also
// touch: the save then lands after them, as it was made after them.
func (w *Worker) WriteHeld(ownerID int32) {
	if w == nil {
		return
	}
	w.lane(ownerID).writeHeld(ownerID)
}

// Held reports how many writes wait for their next retry. A write counts
// from when its lane takes it off the queue until it lands.
func (w *Worker) Held() int {
	if w == nil {
		return 0
	}
	n := 0
	for i := range w.lanes {
		l := &w.lanes[i]
		l.mu.Lock()
		n += l.heldCount
		l.mu.Unlock()
	}
	return n
}

// Holds reports whether ownerID has a write waiting for its next retry.
func (w *Worker) Holds(ownerID int32) bool {
	return w != nil && w.lane(ownerID).oldestHeld(ownerID) != nil
}

// RetryHeld has every lane run its held writes again, without waiting for
// them. A lane runs one write per job and queues the next job behind
// whatever else waits by then, so no other owner waits for more than one
// attempt; an owner whose write fails again is passed over until the next
// call. A lane still busy with the previous call is left to it.
func (w *Worker) RetryHeld() {
	if w == nil {
		return
	}
	for i := range w.lanes {
		l := &w.lanes[i]
		l.mu.Lock()
		var owners []int32
		if !l.retrying {
			for id := range l.held {
				owners = append(owners, id)
			}
			l.retrying = len(owners) > 0
		}
		l.mu.Unlock()
		if len(owners) > 0 {
			l.retryNext(owners)
		}
	}
}

// Retrying reports whether a RetryHeld round is still under way on any lane.
// A Flush does not wait for the round to end: it queues its next job behind
// the Flush.
func (w *Worker) Retrying() bool {
	if w == nil {
		return false
	}
	for i := range w.lanes {
		l := &w.lanes[i]
		l.mu.Lock()
		retrying := l.retrying
		l.mu.Unlock()
		if retrying {
			return true
		}
	}
	return false
}

// StartHeldRetry retries the held writes every HeldRetryTick.
func (w *Worker) StartHeldRetry(log zerolog.Logger) *scheduler.Ticker {
	return scheduler.StartContext(HeldRetryTick, func(context.Context) { w.RetryHeld() }, log)
}

// LogUnwritten logs every accepted write that has not landed. Call it once
// a Close gave up waiting: the process is about to end without them.
func (w *Worker) LogUnwritten() {
	if w == nil {
		return
	}
	for i := range w.lanes {
		l := &w.lanes[i]
		l.mu.Lock()
		lost := make([]*heldWrite, 0, l.unwritten.Len())
		for e := l.unwritten.Front(); e != nil; e = e.Next() {
			h := e.Value.(*heldWrite)
			l.countLost(h)
			lost = append(lost, h)
		}
		l.mu.Unlock()
		for _, h := range lost {
			h.log.Error().Msg(h.msg + ": write lost at shutdown")
		}
	}
}

// retryNext queues one attempt at the oldest held write of owners[0], and
// behind it the rest: the owner's next write when that one landed, the next
// owner otherwise.
func (l *lane) retryNext(owners []int32) {
	queued := len(owners) > 0 && l.push(func() {
		rest := owners[1:]
		// Deferred, so a write that panics does not end the round.
		defer func() { l.retryNext(rest) }()
		if h := l.oldestHeld(owners[0]); h != nil && l.try(h, heldRetryTimeout, true) {
			rest = owners
		}
	})
	if !queued {
		l.mu.Lock()
		l.retrying = false
		l.mu.Unlock()
	}
}

// runWrite is h's job. A write whose owner already holds one goes behind it;
// that one gets a retry, since the database may be back.
func (l *lane) runWrite(h *heldWrite) {
	l.mu.Lock()
	behind := len(l.held[h.owner]) > 0
	if l.held == nil {
		l.held = make(map[int32][]*heldWrite)
	}
	l.held[h.owner] = append(l.held[h.owner], h)
	l.heldCount++
	l.mu.Unlock()
	if behind {
		l.writeHeld(h.owner)
		return
	}
	for n := 1; n <= writeAttempts; n++ {
		if l.try(h, writeTimeout, n == writeAttempts) {
			return
		}
	}
}

func (l *lane) writeHeld(ownerID int32) {
	for {
		h := l.oldestHeld(ownerID)
		if h == nil || !l.try(h, heldRetryTimeout, true) {
			return
		}
	}
}

// writeLast gives one held write its last attempt as the lane closes. One
// that fails is logged as lost, and its owner's later writes still run: with
// the older one gone for good, they are the newest rows there are.
func (l *lane) writeLast() {
	l.mu.Lock()
	var h *heldWrite
	for _, writes := range l.held {
		if h == nil || writes[0].seq < h.seq {
			h = writes[0]
		}
	}
	l.mu.Unlock()
	if !l.try(h, writeTimeout, false) {
		l.mu.Lock()
		l.countLost(h)
		l.mu.Unlock()
		l.settleWrite(h)
		h.logLost()
	}
}

// countLost counts h as lost, once: the shutdown can give up on a write its
// lane goroutine still gets to afterwards. It runs under l.mu.
func (l *lane) countLost(h *heldWrite) {
	if !h.lost {
		h.lost = true
		l.lost++
	}
}

// try runs h, its owner's oldest held write, once, and lets go of it when it
// landed. One that panics is let go of too: the job's recovery logs it, and
// running it again would panic again.
func (l *lane) try(h *heldWrite, timeout time.Duration, holds bool) bool {
	landed, keep := false, false
	defer func() {
		if !landed {
			l.mu.Lock()
			l.failed++
			l.mu.Unlock()
		}
		if !keep {
			l.settleWrite(h)
		}
	}()
	landed = h.attempt(timeout, holds) == nil
	keep = !landed
	return landed
}

// settleWrite takes h, its owner's oldest held write, off the lane.
func (l *lane) settleWrite(h *heldWrite) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.unwritten.Remove(h.elem)
	l.heldCount--
	if rest := l.held[h.owner][1:]; len(rest) > 0 {
		l.held[h.owner] = rest
	} else {
		delete(l.held, h.owner)
	}
}

func (l *lane) oldestHeld(ownerID int32) *heldWrite {
	l.mu.Lock()
	defer l.mu.Unlock()
	if writes := l.held[ownerID]; len(writes) > 0 {
		return writes[0]
	}
	return nil
}
