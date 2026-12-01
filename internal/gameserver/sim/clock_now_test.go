package sim

import (
	"testing"
	"time"
)

// TestClockNowReadsTheQueueClock pins ClockNow: a queue's own clock (the
// virtual clock of an Inline loop), and the wall clock without a queue.
func TestClockNowReadsTheQueueClock(t *testing.T) {
	q := NewInline(epoch).NewQueue("clock")
	if got := ClockNow(q); !got.Equal(epoch) {
		t.Fatalf("ClockNow(inline queue) = %v, want %v", got, epoch)
	}
	before := time.Now()
	got := ClockNow(nil)
	if got.Before(before) || got.After(time.Now()) {
		t.Fatalf("ClockNow(nil) = %v, want the wall clock", got)
	}
}
