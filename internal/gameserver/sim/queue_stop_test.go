package sim

import (
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rs/zerolog"
)

// Stop waits for the running task and drops every other one the queue
// accepted: those of the batch its drain already took, and those behind it.
func TestQueueStopWaitsForTheRunningTaskAndDropsTheRest(t *testing.T) {
	p := startPool(t, 2, zerolog.Nop())
	blocker, q, other := p.NewQueue("blocker"), p.NewQueue("q"), p.NewQueue("other")

	// Hold both workers so that q's first drain takes a full batch.
	hold := make(chan struct{})
	blocker.Post(func() { <-hold })
	other.Post(func() { <-hold })
	started, release := make(chan struct{}), make(chan struct{})
	var finished atomic.Bool
	q.Post(func() {
		close(started)
		<-release
		finished.Store(true)
	})
	for range 2 * drainSlice {
		q.Post(func() { t.Error("a task not started when Stop was called ran") })
	}
	close(hold)
	<-started

	stopped := make(chan bool)
	go func() {
		q.Stop()
		stopped <- finished.Load()
	}()
	// The running task returns only once Stop refuses posts, so Stop finds
	// it running.
	for q.Post(func() { t.Error("a task posted while Stop began ran") }) {
		time.Sleep(time.Millisecond)
	}
	select {
	case <-stopped:
		t.Fatal("Stop returned while the queue's task was still running")
	default:
	}
	close(release)
	if !<-stopped {
		t.Fatal("Stop returned before the running task did")
	}

	// Another queue of the pool goes on, and q is left drained.
	ran := make(chan struct{})
	if !other.Post(func() { close(ran) }) {
		t.Fatal("Stop closed another queue")
	}
	<-ran
	q.Stop() // idempotent
	stopPool(t, p)
	if n := q.tasks.len(); n != 0 {
		t.Fatalf("%d tasks left in the stopped queue", n)
	}
}

// Stop does not wait for a worker: with none free, or none started, it
// returns at once and the pending tasks are dropped when one comes.
func TestQueueStopNeedsNoWorker(t *testing.T) {
	p := NewPool(1, zerolog.Nop())
	q := p.NewQueue("q")
	q.Post(func() { t.Error("ran after Stop") })
	q.Stop()
	p.Start(t.Context())
	stopPool(t, p)
}

// Stop cancels every timer, an expiry already posted and those
// AfterPastClose armed included, and none can be armed afterwards. On an
// Inline loop it drops q's tasks alone and keeps the others in order.
func TestQueueStopOnAnInlineLoop(t *testing.T) {
	in := NewInline(epoch)
	q, other := in.NewQueue("q"), in.NewQueue("other")
	ms := time.Millisecond
	var ran []string
	record := func(name string) func() { return func() { ran = append(ran, name) } }

	again := q.After(ms, record("rearmed"))
	pastClose := q.AfterPastClose(ms, record("past close"))
	in.Advance(ms)
	ran = nil

	q.After(ms, record("timer"))
	q.Every(ms, record("tick"))
	q.AfterPastClose(ms, record("past close pending"))
	expired := q.After(time.Hour, record("posted expiry"))
	expired.fire()
	other.Post(record("other 1"))
	q.Post(record("task"))
	other.Post(record("other 2"))
	q.Stop()

	if q.Post(record("post")) {
		t.Error("Post accepted after Stop")
	}
	if again.Rearm(ms) || pastClose.Rearm(ms) {
		t.Error("Rearm armed a timer after Stop")
	}
	q.After(ms, record("late timer"))
	q.AfterPastClose(ms, record("late past close"))
	if at, ok := in.NextTimer(); ok {
		t.Errorf("a timer is armed for %v after Stop", at)
	}
	in.Advance(2 * time.Hour)
	if want := []string{"other 1", "other 2"}; !slices.Equal(ran, want) {
		t.Fatalf("ran %q, want %q", ran, want)
	}

	// The state the tasks owned is the caller's to finish with.
	RunOwned(q, func() { AssertOwner(q) })
}
