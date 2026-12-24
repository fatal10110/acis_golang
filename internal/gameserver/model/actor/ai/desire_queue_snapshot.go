package ai

import "slices"

// Snapshot returns a copy of every queued Desire, in the order they were
// queued.
func (q *DesireQueue) Snapshot() []Desire {
	q.mu.RLock()
	defer q.mu.RUnlock()

	return slices.Clone(q.desires)
}
