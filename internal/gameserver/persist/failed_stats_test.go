package persist

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"

	"github.com/rs/zerolog"
)

// A write the store still refuses as the worker closes is lost: its last
// attempt is one more failed one, and the writes that land are not lost.
func TestStatsCountsAWriteLostAtItsLastAttempt(t *testing.T) {
	w := New(zerolog.Nop())
	store := &flakyStore{refused: "refused"}
	RetryWrite(w, heldOwner, zerolog.Nop(), "write", store.write("refused"))
	RetryWrite(w, laneMate, zerolog.Nop(), "write", store.write("lane mate"))
	drainLanes(t, w)
	got := w.Stats()
	got.OldestWait = 0
	if want := (Stats{Held: 1, Failed: writeAttempts}); got != want {
		t.Fatalf("Stats() = %+v, want %+v", got, want)
	}

	if err := w.Close(context.Background()); err != nil {
		t.Fatalf("close: %v", err)
	}
	wantStats(t, w, Stats{Failed: writeAttempts + 1, Lost: 1})
}

// The writes a Close gave up on are lost once each, however their lane fares
// with them afterwards. A write refused by the closed worker is lost when
// RetryWrite drops it; a QueueWrite caller is handed it back instead.
func TestStatsCountsEachLostWriteOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := New(zerolog.Nop())
		down := errors.New("database down")
		release := make(chan struct{})
		RetryWrite(w, heldOwner, zerolog.Nop(), "running", func(context.Context) error {
			<-release
			return down
		})
		synctest.Wait()
		RetryWrite(w, heldOwner, zerolog.Nop(), "queued", func(context.Context) error { return down })
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		if err := w.Close(ctx); !errors.Is(err, context.Canceled) {
			t.Fatalf("close = %v, want the context's end", err)
		}
		w.LogUnwritten()
		if got := w.Stats().Lost; got != 2 {
			t.Fatalf("lost = %d, want 2", got)
		}

		close(release)
		if err := w.Close(context.Background()); err != nil {
			t.Fatalf("close: %v", err)
		}
		// Three attempts in place, one as the second write queues behind, one
		// more for the first as that happens, and a last one for each.
		got := w.Stats()
		if got.Lost != 2 || got.Held != 0 || got.Failed != writeAttempts+3 {
			t.Fatalf("Stats() = %+v, want 2 lost and %d failed", got, writeAttempts+3)
		}

		write := func(context.Context) error { return nil }
		if QueueWrite(w, heldOwner, zerolog.Nop(), "late", write) {
			t.Fatal("a closed worker took a write")
		}
		if got := w.Stats().Lost; got != 2 {
			t.Fatalf("lost after a refused QueueWrite = %d, want 2", got)
		}
		RetryWrite(w, heldOwner, zerolog.Nop(), "late", write)
		if got := w.Stats().Lost; got != 3 {
			t.Fatalf("lost after a dropped RetryWrite = %d, want 3", got)
		}
	})
}

// A write that panics is a failed attempt, and is not run again.
func TestStatsCountsAPanickingWriteAsFailed(t *testing.T) {
	w := New(zerolog.Nop())
	defer func() { _ = w.Close(context.Background()) }()
	RetryWrite(w, heldOwner, zerolog.Nop(), "write", func(context.Context) error { panic("broken write") })
	drainLanes(t, w)
	wantStats(t, w, Stats{Failed: 1})
}

// A job queued any other way reports its own failure; the worker sees none.
func TestStatsDoesNotCountAPlainJob(t *testing.T) {
	w := New(zerolog.Nop())
	defer func() { _ = w.Close(context.Background()) }()
	w.Enqueue(heldOwner, func() { panic("broken job") })
	drainLanes(t, w)
	wantStats(t, w, Stats{})
}
