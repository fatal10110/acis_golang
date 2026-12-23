package network

import (
	"maps"
	"sync"
)

// recommendLedger orders the recommendations' writes against the daily
// refresh when a write is held past it. Days are counted by the refreshes
// begun: a write belongs to the day it was made on, and the refresh that
// begins a later day settles it once stored.
//
// The refresh is stored while every persistence lane is paused, so no write
// runs between refreshedSince's answer and the write's own statement. mu
// guards the fields: a recommendation may be entered while the refresh
// before it is still being stored.
type recommendLedger struct {
	mu sync.Mutex
	// day is the refreshes begun, storedDay the last one in the database.
	day, storedDay int
	// received is the highest count of each target whose write has not
	// landed.
	received map[int32]receivedCount
}

// receivedCount is a count held on a day.
type receivedCount struct{ day, have int }

// receive enters that targetID holds have after a recommendation, still to be
// stored, and returns the day the recommendation belongs to. Two givers may
// enter their counts in either order; a day's highest is kept.
func (r *recommendLedger) receive(targetID int32, have int) (day int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if c, ok := r.received[targetID]; !ok || c.day != r.day || c.have < have {
		if r.received == nil {
			r.received = make(map[int32]receivedCount)
		}
		r.received[targetID] = receivedCount{day: r.day, have: have}
	}
	return r.day
}

// stored drops the count have of targetID entered on day: its write landed.
func (r *recommendLedger) stored(targetID int32, day, have int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.received[targetID] == (receivedCount{day: day, have: have}) {
		delete(r.received, targetID)
	}
}

// refreshedSince reports whether a refresh after day is stored, which left a
// write of that day nothing to store.
func (r *recommendLedger) refreshedSince(day int) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.storedDay > day
}

// nextDay begins the day of a new refresh and returns it.
func (r *recommendLedger) nextDay() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.day++
	return r.day
}

// unstoredBefore returns the counts entered before day that are not stored.
func (r *recommendLedger) unstoredBefore(day int) map[int32]int {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make(map[int32]int)
	for id, c := range r.received {
		if c.day < day {
			out[id] = c.have
		}
	}
	return out
}

// refreshed marks the refresh that began day as stored.
func (r *recommendLedger) refreshed(day int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.storedDay = max(r.storedDay, day)
	maps.DeleteFunc(r.received, func(_ int32, c receivedCount) bool { return c.day < day })
}
