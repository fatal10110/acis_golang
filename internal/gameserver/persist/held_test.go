package persist

import (
	"bytes"
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/rs/zerolog"
)

var errDown = errors.New("store down")

// flakyStore refuses its first fails writes, and every write naming refused,
// and keeps the names of those it took in order.
type flakyStore struct {
	mu      sync.Mutex
	fails   int
	refused string
	landed  []string
	calls   []string
}

func (s *flakyStore) write(name string) func(context.Context) error {
	return func(context.Context) error {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.calls = append(s.calls, name)
		if s.fails > 0 || name == s.refused {
			s.fails--
			return errDown
		}
		s.landed = append(s.landed, name)
		return nil
	}
}

func (s *flakyStore) set(fails int, refused string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.fails, s.refused = fails, refused
}

func (s *flakyStore) assertLanded(t *testing.T, want ...string) {
	t.Helper()
	s.mu.Lock()
	defer s.mu.Unlock()
	if !slices.Equal(s.landed, want) {
		t.Fatalf("landed %q, want %q (tried %q)", s.landed, want, s.calls)
	}
}

// drainLanes waits until every lane ran what it holds, a round of retries
// included, which takes one Flush per attempt.
func drainLanes(t *testing.T, w *Worker) {
	t.Helper()
	for range 10 {
		if err := w.Flush(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
}

func assertHeld(t *testing.T, w *Worker, want int) {
	t.Helper()
	if got := w.Held(); got != want {
		t.Fatalf("held writes = %d, want %d", got, want)
	}
}

// Owners 4 and 8 share a lane, clear of owner 5's.
const (
	heldOwner  = 4
	laneMate   = 8
	otherOwner = 5
)

// TestHeldWriteLandsAheadOfNewerOnes has a store fail past a write's
// attempts. The write is held, its owner's newer writes wait behind it, a
// lane mate's do not, and once the store recovers a retry round lands them in
// the order they were made.
func TestHeldWriteLandsAheadOfNewerOnes(t *testing.T) {
	w := New(zerolog.Nop())
	defer w.Close(context.Background())
	store := &flakyStore{}

	store.set(1000, "")
	RetryWrite(w, heldOwner, zerolog.Nop(), "write", store.write("old"))
	drainLanes(t, w)
	if got := len(store.calls); got != writeAttempts {
		t.Fatalf("the failing write ran %d times, want %d before the lane is given back", got, writeAttempts)
	}
	RetryWrite(w, heldOwner, zerolog.Nop(), "write", store.write("newer"))
	RetryWrite(w, heldOwner, zerolog.Nop(), "write", store.write("newest"))
	drainLanes(t, w)
	assertHeld(t, w, 3)
	if slices.Contains(store.calls, "newer") || slices.Contains(store.calls, "newest") {
		t.Fatalf("a newer write ran ahead of the held one: %q", store.calls)
	}

	store.set(0, "old")
	RetryWrite(w, laneMate, zerolog.Nop(), "write", store.write("lane mate"))
	w.RetryHeld()
	drainLanes(t, w)
	store.assertLanded(t, "lane mate")
	assertHeld(t, w, 3)

	store.set(0, "")
	w.RetryHeld()
	drainLanes(t, w)
	store.assertLanded(t, "lane mate", "old", "newer", "newest")
	assertHeld(t, w, 0)
}

// TestRetryHeldPassesOverARefusedOwner keeps refusing one owner's write: the
// round still reaches the other owner of the lane, and the next round runs.
func TestRetryHeldPassesOverARefusedOwner(t *testing.T) {
	w := New(zerolog.Nop())
	defer w.Close(context.Background())
	store := &flakyStore{fails: 2 * writeAttempts}
	RetryWrite(w, heldOwner, zerolog.Nop(), "write", store.write("refused"))
	RetryWrite(w, laneMate, zerolog.Nop(), "write", store.write("mate"))
	drainLanes(t, w)
	assertHeld(t, w, 2)

	store.set(0, "refused")
	w.RetryHeld()
	drainLanes(t, w)
	store.assertLanded(t, "mate")
	assertHeld(t, w, 1)

	store.set(0, "")
	w.RetryHeld()
	drainLanes(t, w)
	store.assertLanded(t, "mate", "refused")
}

// TestRetryingUntilTheRoundEnds holds writes of two owners of one lane: the
// round counts as under way until it reached both.
func TestRetryingUntilTheRoundEnds(t *testing.T) {
	w := New(zerolog.Nop())
	defer w.Close(context.Background())
	store := &flakyStore{fails: 2 * writeAttempts}
	RetryWrite(w, heldOwner, zerolog.Nop(), "write", store.write("one"))
	RetryWrite(w, laneMate, zerolog.Nop(), "write", store.write("two"))
	drainLanes(t, w)
	assertHeld(t, w, 2)
	if w.Retrying() {
		t.Fatal("a round is under way before RetryHeld")
	}

	release := make(chan struct{})
	w.Enqueue(heldOwner, func() { <-release })
	w.RetryHeld()
	if !w.Retrying() {
		t.Fatal("no round is under way after RetryHeld")
	}
	close(release)
	for w.Retrying() {
		if err := w.Flush(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	assertHeld(t, w, 0)
}

// TestNewerWriteRetriesTheHeldOne queues a newer write once the store is
// back: both land without waiting for the tick.
func TestNewerWriteRetriesTheHeldOne(t *testing.T) {
	w := New(zerolog.Nop())
	defer w.Close(context.Background())
	store := &flakyStore{fails: writeAttempts}
	RetryWrite(w, heldOwner, zerolog.Nop(), "write", store.write("old"))
	RetryWrite(w, heldOwner, zerolog.Nop(), "write", store.write("newer"))
	drainLanes(t, w)
	store.assertLanded(t, "old", "newer")
	assertHeld(t, w, 0)
}

// TestFlushRetriesItsOwnersHeldWrites pins that a Flush naming an owner runs
// its held write again, and that one the store still refuses does not fail
// the Flush.
func TestFlushRetriesItsOwnersHeldWrites(t *testing.T) {
	w := New(zerolog.Nop())
	defer w.Close(context.Background())
	store := &flakyStore{fails: writeAttempts + 1}
	RetryWrite(w, heldOwner, zerolog.Nop(), "write", store.write("old"))
	for _, want := range []int{1, 0} {
		if err := w.Flush(context.Background(), heldOwner); err != nil {
			t.Fatalf("flush: %v", err)
		}
		assertHeld(t, w, want)
	}
	store.assertLanded(t, "old")
}

// TestPanickingHeldWriteIsLetGo pins that a write that panics leaves the lane
// rather than panic again on every retry, and the next one lands.
func TestPanickingHeldWriteIsLetGo(t *testing.T) {
	w := New(zerolog.Nop())
	defer w.Close(context.Background())
	store := &flakyStore{}
	runs := 0
	RetryWrite(w, heldOwner, zerolog.Nop(), "write", func(context.Context) error {
		if runs++; runs > writeAttempts {
			panic("broken write")
		}
		return errDown
	})
	drainLanes(t, w)
	RetryWrite(w, heldOwner, zerolog.Nop(), "write", store.write("next"))
	drainLanes(t, w)
	w.RetryHeld()
	drainLanes(t, w)
	store.assertLanded(t, "next")
	assertHeld(t, w, 0)
}

// TestCloseGivesHeldWritesALastAttempt closes the worker over held writes:
// those the recovered store takes land in order, the one it refuses is
// logged as lost, and the newer one behind it still lands.
func TestCloseGivesHeldWritesALastAttempt(t *testing.T) {
	var log bytes.Buffer
	logger := zerolog.New(&log)
	w := New(zerolog.Nop())
	store := &flakyStore{fails: 1000}
	for _, name := range []string{"old", "refused", "newest"} {
		RetryWrite(w, heldOwner, logger.With().Str("row", name).Logger(), "write", store.write(name))
	}
	RetryWrite(w, laneMate, logger, "write", store.write("lane mate"))
	drainLanes(t, w)
	assertHeld(t, w, 4)

	store.set(0, "refused")
	if err := w.Close(context.Background()); err != nil {
		t.Fatalf("close: %v", err)
	}
	store.assertLanded(t, "old", "newest", "lane mate")
	assertHeld(t, w, 0)
	for _, line := range strings.Split(log.String(), "\n") {
		if strings.Contains(line, "write lost at shutdown") != (strings.Contains(line, "lost") && strings.Contains(line, `"row":"refused"`)) {
			t.Errorf("unexpected loss line %s", line)
		}
	}
	if got := strings.Count(log.String(), "write lost at shutdown"); got != 1 {
		t.Fatalf("lost writes logged = %d, want 1:\n%s", got, log.String())
	}
	if QueueWrite(w, heldOwner, zerolog.Nop(), "write", store.write("late")) {
		t.Fatal("a closed worker took a write")
	}
}

// TestCloseTakesTheWriteAHeldOneQueues has a held write queue another on a
// second lane as it lands at shutdown. That lane is still busy, so it takes
// the write after what it holds.
func TestCloseTakesTheWriteAHeldOneQueues(t *testing.T) {
	w := New(zerolog.Nop())
	store := &flakyStore{fails: writeAttempts}
	busy := make(chan struct{})
	RetryWrite(w, heldOwner, zerolog.Nop(), "write", func(ctx context.Context) error {
		if err := store.write("paid")(ctx); err != nil {
			return err
		}
		defer close(busy)
		if !QueueWrite(w, otherOwner, zerolog.Nop(), "write", store.write("follow-up")) {
			t.Error("the lane still running refused the follow-up")
		}
		return nil
	})
	drainLanes(t, w)
	assertHeld(t, w, 1)
	w.Enqueue(otherOwner, func() { <-busy })
	if err := w.Close(context.Background()); err != nil {
		t.Fatalf("close: %v", err)
	}
	store.assertLanded(t, "paid", "follow-up")
}

// TestCloseEndsWithTheStoreStuck closes a worker whose store never answers:
// Close ends with its context, and the writes it leaves behind, the running
// one and those queued behind it, are logged as lost in order.
func TestCloseEndsWithTheStoreStuck(t *testing.T) {
	var log bytes.Buffer
	logger := zerolog.New(&log)
	w := New(zerolog.Nop())
	started, release := make(chan struct{}), make(chan struct{})
	RetryWrite(w, heldOwner, logger, "running", func(context.Context) error {
		close(started)
		<-release
		return nil
	})
	<-started
	RetryWrite(w, heldOwner, logger, "queued", func(context.Context) error { return nil })
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := w.Close(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("close = %v, want the context's end", err)
	}
	w.LogUnwritten()
	running, queued := strings.Index(log.String(), "running: write lost at shutdown"), strings.Index(log.String(), "queued: write lost at shutdown")
	if running < 0 || queued < running {
		t.Fatalf("log does not name the lost writes in order:\n%s", log.String())
	}
	close(release)
	if err := w.Close(context.Background()); err != nil {
		t.Fatalf("close: %v", err)
	}
}

// TestQueueWriteWithoutAWorkerGivesUp pins the writers with no lane to hold a
// write on: the attempts run and the write is given up.
func TestQueueWriteWithoutAWorkerGivesUp(t *testing.T) {
	var none *Worker
	for name, writes := range map[string]Enqueuer{"nil writer": nil, "nil worker": none} {
		store := &flakyStore{fails: 1000}
		if !QueueWrite(writes, heldOwner, zerolog.Nop(), "write", store.write("row")) {
			t.Errorf("%s refused the write", name)
		}
		if got := len(store.calls); got != writeAttempts {
			t.Errorf("%s ran the write %d times, want %d", name, got, writeAttempts)
		}
	}
}
