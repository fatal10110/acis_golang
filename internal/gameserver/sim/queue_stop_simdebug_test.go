//go:build simdebug

package sim

import "testing"

// Stop called from a task would wait on a queue, its own included.
func TestQueueStopPanicsFromATask(t *testing.T) {
	in := NewInline(epoch)
	q, other := in.NewQueue("q"), in.NewQueue("other")
	for _, target := range []*Queue{q, other} {
		var panicked bool
		q.Post(func() { panicked = panics(target.Stop) })
		in.Run()
		if !panicked {
			t.Fatalf("Stop of %s did not panic from a task", target.name())
		}
	}
	if !other.Post(func() {}) {
		t.Fatal("the refused Stop closed the queue")
	}
}
