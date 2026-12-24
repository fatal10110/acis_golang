package persist

import (
	"context"
	"time"

	"github.com/rs/zerolog"
)

// The bounds of a RetryWrite job. An attempt outlasts a statement a loaded
// database holds for seconds, a lock wait or a disk stall among them, and a
// write that fails is run again in place.
const (
	// writeTimeout bounds one attempt.
	writeTimeout = 10 * time.Second
	// writeAttempts is how many times a failing write is run in place
	// before the lane is given back and the write is held.
	writeAttempts = 3
)

// RetryWrite is QueueWrite for a caller with nothing left to do about a
// refused write: it logs msg + ": write dropped".
func RetryWrite(writes Enqueuer, ownerID int32, log zerolog.Logger, msg string, fn func(context.Context) error) {
	if QueueWrite(writes, ownerID, log, msg, fn) {
		return
	}
	log.Error().Msg(msg + ": write dropped")
	// A worker refuses a write only once it has closed, so this one is lost.
	if w, ok := writes.(*Worker); ok && w != nil {
		l := w.lane(ownerID)
		l.mu.Lock()
		l.lost++
		l.mu.Unlock()
	}
}

// QueueWrite queues fn on ownerID's lane of writes, or runs it at once when
// writes is nil, and reports false when the write was refused. fn is run up
// to three times in the one job, each attempt under 10 s.
//
// On a Worker, a write that failed them all is held and run again until it
// lands: on the retry tick (Worker.RetryHeld), when a later write of ownerID
// is queued, when a Flush names ownerID, and as the worker closes. While
// ownerID holds a write, its later writes queue behind it, so they land in the
// order they were made; other owners' jobs on the lane go on. Any other
// Enqueuer has nowhere to hold a write, so there it is given up.
//
// fn may run more than once, long after it was queued, so running it again
// after it failed, or after it landed unreported, must leave the same rows.
// It may queue further writes but must not wait for a lane.
//
// Each failed attempt is logged as msg with its number. log carries the
// fields naming what is written.
func QueueWrite(writes Enqueuer, ownerID int32, log zerolog.Logger, msg string, fn func(context.Context) error) bool {
	h := &heldWrite{owner: ownerID, log: log, msg: msg, fn: fn}
	if w, ok := writes.(*Worker); ok && w != nil {
		return w.queueWrite(h)
	}
	job := func() {
		for range writeAttempts {
			if h.attempt(writeTimeout, false) == nil {
				return
			}
		}
	}
	if writes == nil {
		job()
		return true
	}
	return writes.Enqueue(ownerID, job)
}
