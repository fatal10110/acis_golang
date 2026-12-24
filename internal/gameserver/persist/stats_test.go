package persist

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/rs/zerolog"
)

func wantStats(t *testing.T, w *Worker, want Stats) {
	t.Helper()
	if got := w.Stats(); got != want {
		t.Fatalf("Stats() = %+v, want %+v", got, want)
	}
}

// A job that stalls its lane, and everything taken off the queue with it,
// stays in the reading until it returns, and the wait is the oldest one's.
func TestStatsCountsUnfinishedJobsAndTheOldestWait(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := New(zerolog.Nop())
		defer func() { _ = w.Close(context.Background()) }()
		wantStats(t, w, Stats{})

		first, second := make(chan struct{}), make(chan struct{})
		w.Enqueue(1, func() { <-first })
		time.Sleep(time.Second)
		w.Enqueue(1, func() { <-second })
		w.Enqueue(1, func() {})
		time.Sleep(time.Second)
		synctest.Wait()
		wantStats(t, w, Stats{Queued: 3, OldestWait: 2 * time.Second})

		// Another lane's job adds to the count, not to the wait.
		other := make(chan struct{})
		w.Enqueue(2, func() { <-other })
		synctest.Wait()
		wantStats(t, w, Stats{Queued: 4, OldestWait: 2 * time.Second})

		close(first)
		synctest.Wait()
		wantStats(t, w, Stats{Queued: 3, OldestWait: time.Second})

		close(second)
		close(other)
		synctest.Wait()
		wantStats(t, w, Stats{})
	})
}

// A write the database refuses leaves the queue but stays outstanding: it is
// counted as held and its age keeps growing until it lands.
func TestStatsCountsHeldWritesUntilTheyLand(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := New(zerolog.Nop())
		defer func() { _ = w.Close(context.Background()) }()
		down := true
		write := func(context.Context) error {
			if down {
				return errors.New("database down")
			}
			return nil
		}
		QueueWrite(w, 1, zerolog.Nop(), "first write", write)
		time.Sleep(time.Second)
		QueueWrite(w, 1, zerolog.Nop(), "second write", write)
		time.Sleep(time.Second)
		synctest.Wait()
		// Three attempts at the first write, and one more as the second
		// queues behind it.
		wantStats(t, w, Stats{Held: 2, OldestWait: 2 * time.Second, Failed: writeAttempts + 1})

		down = false
		w.RetryHeld()
		synctest.Wait()
		// The failed attempts stay counted once the writes land.
		wantStats(t, w, Stats{Failed: writeAttempts + 1})
	})
}

// A write still waiting behind a stalled job is queued, not held, and counts
// towards the wait.
func TestStatsCountsAQueuedWriteAsQueued(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := New(zerolog.Nop())
		defer func() { _ = w.Close(context.Background()) }()

		release := make(chan struct{})
		w.Enqueue(1, func() { <-release })
		QueueWrite(w, 1, zerolog.Nop(), "write", func(context.Context) error { return nil })
		time.Sleep(time.Second)
		synctest.Wait()
		wantStats(t, w, Stats{Queued: 2, OldestWait: time.Second})

		close(release)
		synctest.Wait()
		wantStats(t, w, Stats{})
	})
}

func TestStatsOfNilWorkerIsEmpty(t *testing.T) {
	var w *Worker
	wantStats(t, w, Stats{})
}
