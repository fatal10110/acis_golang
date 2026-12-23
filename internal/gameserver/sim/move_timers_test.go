package sim

import (
	"slices"
	"testing"
	"time"

	"github.com/rs/zerolog"
)

// TestMoveTimersKeepsDeadlines: the armed one-shots run on the new queue at
// their own deadlines, in order, and closing the old queue takes nothing
// from them. One that ran and one that was stopped stay behind.
func TestMoveTimersKeepsDeadlines(t *testing.T) {
	in := NewInline(epoch)
	from, to := in.NewQueue("from"), in.NewQueue("to")
	ms := time.Millisecond
	type run struct {
		name string
		at   time.Duration
	}
	var ran []run
	record := func(q *Queue, name string) func() {
		return func() {
			AssertOwner(q)
			ran = append(ran, run{name, in.Now().Sub(epoch)})
		}
	}

	stopped := from.After(25*ms, record(to, "stopped"))
	timers := []*Timer{
		from.After(10*ms, record(from, "ran")),
		stopped,
		from.After(20*ms, record(to, "first")),
		from.After(30*ms, record(to, "second")),
		from.AfterPastClose(40*ms, record(to, "past close")),
	}
	stopped.Stop()
	in.Advance(15 * ms)
	timers = MoveTimers(timers, to)
	from.Close()
	if len(timers) != 3 {
		t.Fatalf("moved %d timers, want 3", len(timers))
	}
	if from.DueTimers(epoch.Add(time.Hour)) {
		t.Fatal("the old queue still holds an armed timer")
	}
	in.Advance(20 * ms)
	to.Close()
	in.Advance(time.Second)

	want := []run{{"ran", 10 * ms}, {"first", 20 * ms}, {"second", 30 * ms}, {"past close", 40 * ms}}
	if !slices.Equal(ran, want) {
		t.Fatalf("ran %v, want %v", ran, want)
	}
}

// TestMoveTimersCarriesAPostedExpiry: a timer that came due while its queue
// was busy, whose expiry is still waiting there, runs on the new queue at
// once and not on the old one as well.
func TestMoveTimersCarriesAPostedExpiry(t *testing.T) {
	p := NewPool(2, zerolog.Nop())
	p.Start(t.Context())
	defer p.Stop(t.Context())
	from, to := p.NewQueue("from"), p.NewQueue("to")
	busy, release := make(chan struct{}), make(chan struct{})
	from.Post(func() { close(busy); <-release })
	<-busy

	accepted := from.Accepted()
	ran := make(chan struct{}, 2)
	timer := from.After(0, func() { AssertOwner(to); ran <- struct{}{} })
	for from.Accepted() == accepted {
		time.Sleep(time.Millisecond)
	}
	if got := len(MoveTimers([]*Timer{timer}, to)); got != 1 {
		t.Fatalf("moved %d timers, want 1", got)
	}
	<-ran

	drained := make(chan struct{})
	from.Post(func() { close(drained) })
	close(release)
	<-drained
	if len(ran) != 0 {
		t.Fatal("the expiry ran on the old queue too")
	}
}
