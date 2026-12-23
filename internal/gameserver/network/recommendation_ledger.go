package network

import (
	"maps"
	"sync"
)

// recommendLedger orders the recommendations' writes against the daily
// refresh when either is held (persist.QueueWrite). Days are counted by the
// refreshes begun: a write belongs to the day it was made on, and the refresh
// that begins a later day settles it once stored. Refreshes are stored in
// order, each once.
type recommendLedger struct {
	// landing keeps a refresh from being tried or stored between a write's
	// look at the days and its statement: a refresh is stored under its write
	// side, a recommendation looks and is stored under its read side. Only
	// database work with a deadline runs under it.
	landing sync.RWMutex

	// mu guards the fields below it; a recommendation may be entered while a
	// refresh is being stored. It is taken after landing, never before.
	mu sync.Mutex
	// day is the refreshes begun, storedDay the last one known to be in the
	// database, triedDay the last one that was sent there. One tried and not
	// known to be stored may have landed unreported.
	day, storedDay, triedDay int
	// received is the last day's highest count of each target whose write
	// has not landed.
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

// awaitsRefresh reports whether a write of day must not run before the
// refreshes still owed: one that began day or an earlier one would subtract
// from what the write stores, and one that may have landed unreported would
// have the write put back what it took. The answer holds while the caller
// holds landing.
func (r *recommendLedger) awaitsRefresh(day int) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.storedDay < max(day, r.triedDay)
}

// nextDay begins the day of a new refresh.
func (r *recommendLedger) nextDay() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.day++
}

// today returns the refreshes begun.
func (r *recommendLedger) today() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.day
}

// owed returns the oldest refresh not known to be stored and the counts
// entered before it that are not stored, or false when every one is. The
// caller sends it to the database.
func (r *recommendLedger) owed() (day int, received map[int32]int, ok bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.storedDay == r.day {
		return 0, nil, false
	}
	day = r.storedDay + 1
	r.triedDay = day
	received = make(map[int32]int)
	for id, c := range r.received {
		if c.day < day {
			received[id] = c.have
		}
	}
	return day, received, true
}

// refreshed marks the refresh that began day as stored.
func (r *recommendLedger) refreshed(day int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.storedDay = day
	maps.DeleteFunc(r.received, func(_ int32, c receivedCount) bool { return c.day < day })
}
