package sim

import (
	"container/heap"
	"sync"
	"time"
)

// Inline is a deterministic single-threaded executor for tests. Every queue
// it creates shares one FIFO, so tasks run in global post order, and timers
// follow a virtual clock that moves only on Advance. Post is safe from any
// goroutine but never runs a task; Run and Advance run them on the calling
// goroutine and must not be called from a task.
//
// Unlike Pool, Inline does not recover: a task's panic reaches the caller of
// Run or Advance, so a test fails instead of logging it. The queue is left
// idle and the tasks behind it run on the next call.
type Inline struct {
	mu     sync.Mutex
	at     time.Time // the virtual now
	tasks  []inlineTask
	head   int // index of the next task to run in tasks
	timers vtimerHeap
	seq    uint64
	// ready holds one token once work may be runnable: a task was posted,
	// or a timer was armed already due.
	ready chan struct{}
}

type inlineTask struct {
	q  *Queue
	fn func()
}

// NewInline returns an idle loop whose clock reads start.
func NewInline(start time.Time) *Inline {
	return &Inline{at: start, ready: make(chan struct{}, 1)}
}

// Ready receives once work may be runnable since the last receive: a task
// was posted, or a timer was armed already due. A runner that finds nothing
// to do can wait on it instead of polling. Several posts may share one
// receive, and a receive may find the work already run.
func (in *Inline) Ready() <-chan struct{} { return in.ready }

// signal leaves a token on ready unless one is already there.
func (in *Inline) signal() {
	select {
	case in.ready <- struct{}{}:
	default:
	}
}

// NewQueue returns an open queue run by in. id names it in logs.
func (in *Inline) NewQueue(id string) *Queue {
	return &Queue{id: id, exec: in}
}

// Now returns the virtual time.
func (in *Inline) Now() time.Time {
	in.mu.Lock()
	defer in.mu.Unlock()
	return in.at
}

// NextTimer returns the deadline of the earliest armed timer or ticker.
func (in *Inline) NextTimer() (time.Time, bool) {
	in.mu.Lock()
	defer in.mu.Unlock()
	if len(in.timers) == 0 {
		return time.Time{}, false
	}
	return in.timers[0].at, true
}

// Run runs posted tasks in post order, including the ones they post, until
// none remain. Those of a stopped queue are dropped.
func (in *Inline) Run() {
	for {
		in.mu.Lock()
		if in.head == len(in.tasks) {
			// Reuse the buffer, so posts at a steady rate allocate nothing.
			in.tasks, in.head = in.tasks[:0], 0
			in.mu.Unlock()
			return
		}
		t := in.tasks[in.head]
		in.tasks[in.head] = inlineTask{}
		in.head++
		in.mu.Unlock()
		drainAs(t.q, func() {
			if !t.q.stopped.Load() {
				t.fn()
			}
		})
	}
}

// Advance runs pending tasks, then moves the clock forward by d. Each timer
// due by the new time fires at its own deadline, in deadline order (ties in
// arming order), and the tasks it posts run before the next timer fires.
func (in *Inline) Advance(d time.Duration) { in.advance(d, true) }

// AdvanceBefore is Advance, except that the timers due exactly at the new
// time stay armed: they fire on the next Advance, after the tasks posted
// before it. A caller that posts work for the new instant in between runs
// that work ahead of the timers due at the same instant.
func (in *Inline) AdvanceBefore(d time.Duration) { in.advance(d, false) }

// advance moves the clock forward by d, firing the timers due before the
// new time, and also those due exactly at it when inclusive.
func (in *Inline) advance(d time.Duration, inclusive bool) {
	in.Run()
	in.mu.Lock()
	end := in.at.Add(d)
	for len(in.timers) > 0 && (in.timers[0].at.Before(end) || inclusive && in.timers[0].at.Equal(end)) {
		v := heap.Pop(&in.timers).(*vtimer)
		if v.at.After(in.at) { // a negative delay fires now, not in the past
			in.at = v.at
		}
		in.mu.Unlock()
		v.fn()
		in.Run()
		in.mu.Lock()
	}
	in.at = end
	in.mu.Unlock()
}

func (in *Inline) enqueue(q *Queue, fn func()) bool {
	in.mu.Lock()
	in.tasks = append(in.tasks, inlineTask{q: q, fn: fn})
	in.mu.Unlock()
	in.signal()
	return true
}

func (in *Inline) afterFunc(d time.Duration, fn func()) clockTimer {
	v := &vtimer{in: in, fn: fn, index: -1}
	v.Reset(d)
	return v
}

// vtimer is a timer on the Inline clock. Its fields are guarded by in.mu.
type vtimer struct {
	in    *Inline
	fn    func()
	at    time.Time
	seq   uint64
	index int // position in in.timers, -1 when not armed
}

func (v *vtimer) Stop() bool {
	v.in.mu.Lock()
	defer v.in.mu.Unlock()
	if v.index < 0 {
		return false
	}
	heap.Remove(&v.in.timers, v.index)
	return true
}

func (v *vtimer) Reset(d time.Duration) bool {
	in := v.in
	in.mu.Lock()
	defer in.mu.Unlock()
	armed := v.index >= 0
	if armed {
		heap.Remove(&in.timers, v.index)
	}
	in.seq++
	v.at, v.seq = in.at.Add(d), in.seq
	heap.Push(&in.timers, v)
	if d <= 0 {
		in.signal()
	}
	return armed
}

type vtimerHeap []*vtimer

func (h vtimerHeap) Len() int { return len(h) }

func (h vtimerHeap) Less(i, j int) bool {
	if !h[i].at.Equal(h[j].at) {
		return h[i].at.Before(h[j].at)
	}
	return h[i].seq < h[j].seq
}

func (h vtimerHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
	h[i].index, h[j].index = i, j
}

func (h *vtimerHeap) Push(x any) {
	v := x.(*vtimer)
	v.index = len(*h)
	*h = append(*h, v)
}

func (h *vtimerHeap) Pop() any {
	old := *h
	v := old[len(old)-1]
	old[len(old)-1] = nil
	*h = old[:len(old)-1]
	v.index = -1
	return v
}
