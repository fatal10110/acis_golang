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
	// writeAttempts is how many times a failing write is run before it is
	// given up.
	writeAttempts = 3
)

// RetryWrite queues on ownerID's lane of writes a job that runs fn until it
// succeeds or has failed three times, each attempt under 10 s, or runs that
// job at once when writes is nil. The attempts run in the one job, so no
// later write of the lane lands between them. fn may run more than once, so
// running it again after it failed, or after it landed unreported, must
// leave the same rows.
//
// Each failed attempt is logged as msg with its number; after the last one
// the write is given up. A job writes refused is logged as msg +
// ": write dropped". log carries the fields naming what is written.
func RetryWrite(writes Enqueuer, ownerID int32, log zerolog.Logger, msg string, fn func(context.Context) error) {
	attempt := func() error {
		ctx, cancel := context.WithTimeout(context.Background(), writeTimeout)
		defer cancel()
		return fn(ctx)
	}
	job := func() {
		for n := 1; n <= writeAttempts; n++ {
			err := attempt()
			if err == nil {
				return
			}
			log.Error().Err(err).Int("attempt", n).Msg(msg)
		}
	}
	if writes == nil {
		job()
		return
	}
	if !writes.Enqueue(ownerID, job) {
		log.Error().Msg(msg + ": write dropped")
	}
}
