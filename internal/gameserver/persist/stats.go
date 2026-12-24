package persist

import "time"

// Stats is one reading of what a worker's lanes have accepted and not yet
// finished, and of the writes they could not make since the worker started.
type Stats struct {
	// Queued is the jobs on the lanes that have not returned, the running
	// ones and the worker's own markers included.
	Queued int `json:"queued"`
	// Held is the QueueWrite writes a lane has taken off its queue and not
	// landed (see Worker.Held).
	Held int `json:"held"`
	// OldestWait is how long ago the oldest of those jobs, or the oldest
	// accepted write not yet landed, was accepted. It is zero with nothing
	// outstanding. As JSON it is in nanoseconds.
	OldestWait time.Duration `json:"oldestWait"`
	// Failed is the attempts at QueueWrite writes that returned an error or
	// panicked. A job queued with Enqueue reports its own failures, so none of
	// them is counted.
	Failed int `json:"failed"`
	// Lost is the QueueWrite writes the shutdown ended without: those that
	// failed their last attempt, those a Close gave up waiting for
	// (LogUnwritten), and those RetryWrite dropped on a closed worker.
	Lost int `json:"lost"`
}

// Stats reads the lanes one after another. It holds each lane's lock only to
// read what the lane already keeps, however much is waiting on it, so it never
// holds up an Enqueue on a backlog. A nil *Worker has nothing outstanding.
func (w *Worker) Stats() Stats {
	var s Stats
	if w == nil {
		return s
	}
	for i := range w.lanes {
		l := &w.lanes[i]
		l.mu.Lock()
		s.Queued += len(l.running) + len(l.jobs)
		s.Held += l.heldCount
		s.Failed += l.failed
		s.Lost += l.lost
		since := l.oldestAccepted()
		l.mu.Unlock()
		if !since.IsZero() {
			s.OldestWait = max(s.OldestWait, time.Since(since))
		}
	}
	return s
}

// oldestAccepted reports when the oldest job or write the lane has not
// finished was accepted, or the zero time. It runs under l.mu.
func (l *lane) oldestAccepted() time.Time {
	var oldest time.Time
	switch {
	case len(l.running) > 0:
		oldest = l.running[0].at
	case len(l.jobs) > 0:
		oldest = l.jobs[0].at
	}
	// A held write outlives its job, so it can be older than every job.
	if e := l.unwritten.Front(); e != nil {
		if at := e.Value.(*heldWrite).at; oldest.IsZero() || at.Before(oldest) {
			oldest = at
		}
	}
	return oldest
}
