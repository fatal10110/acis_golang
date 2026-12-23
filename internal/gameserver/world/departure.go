package world

import (
	"math"
	"slices"
	"sync"
)

// departure is the mark of an object some other queue has asked to move
// while the move itself, made on the object's own queue, is still to come.
// Until then the grid holds the object where it stood, but whoever looks
// around there leaves it out: Knows, the known-list scans and the recipients
// of a broadcast. Around the landing of a move that puts the object back on
// the grid at once, Knows already holds; the scans, which find objects where
// the grid has them, return it there once it has landed.
//
// Marks are numbered in the order the moves were asked, which is the order
// they count as made in. So an object marked itself, making its own move on
// its own queue, still finds there everyone marked after it: they are to see
// that move before their own. Who sees a marked object act, and the Forget
// and Discover a region change reports, are as the grid has them.
type departure struct {
	seq uint64
	// to is the region the move puts the object back on the grid in at
	// once, nil for nowhere.
	to *Region
}

// unmarked is the departingSince of an object with no mark.
const unmarked = math.MaxUint64

// Depart marks t gone from the grid: the move takes it off (Leave) and only
// its client's answer puts it back. arrive ends the mark; call it once the
// move has taken t off the grid, or put it back on for DepartTo, or was given
// up. Calling it again does
// nothing. Marks add up: t stays marked until every one of them has ended.
// Both may be called from any queue.
func (s *State) Depart(t Tracked) (arrive func()) {
	return s.depart(t.presence(), nil)
}

// DepartTo is Depart for a move that puts t back on the grid at (x, y) at
// once: those whose surroundings hold that point know t, whether or not they
// did where it stands, and everyone else has lost it. Of several marks the
// last one's point counts. A point off the grid holds t nowhere.
func (s *State) DepartTo(t Tracked, x, y int) (arrive func()) {
	to, ok := s.RegionAt(x, y)
	if !ok {
		to = nil
	}
	return s.depart(t.presence(), to)
}

func (s *State) depart(p *Presence, to *Region) (arrive func()) {
	for {
		old := p.departures.Load()
		var marks []departure
		if old != nil {
			marks = *old
		}
		// Numbered after the load, the new mark is the highest of the list.
		seq := s.departureSeq.Add(1)
		marks = append(slices.Clip(marks), departure{seq: seq, to: to})
		if p.departures.CompareAndSwap(old, &marks) {
			return sync.OnceFunc(func() { p.endDeparture(seq) })
		}
	}
}

func (p *Presence) endDeparture(seq uint64) {
	for {
		old := p.departures.Load()
		var next *[]departure
		if len(*old) > 1 {
			left := slices.DeleteFunc(slices.Clone(*old), func(d departure) bool { return d.seq == seq })
			next = &left
		}
		if p.departures.CompareAndSwap(old, next) {
			return
		}
	}
}

// departingSince returns the number of p's first mark, unmarked for none.
func (p *Presence) departingSince() uint64 {
	marks := p.departures.Load()
	if marks == nil {
		return unmarked
	}
	return (*marks)[0].seq
}

// departingTo returns the region the last of p's marks numbered below before
// (the observer's departingSince) puts it in, nil for nowhere, and whether
// it has such a mark.
func (p *Presence) departingTo(before uint64) (to *Region, departing bool) {
	marks := p.departures.Load()
	if marks == nil {
		return nil, false
	}
	for _, d := range slices.Backward(*marks) {
		if d.seq < before {
			return d.to, true
		}
	}
	return nil, false
}

// around reports whether p is in one of the regions up to depth rings around
// r: by the region holding it or, marked below before, by where its move puts
// it, which holds through the moment that move has it off the grid (Leave
// until Rejoin). A despawned p is nowhere.
//
// The marks are read before the region. A mark ends only once its move has
// changed the region, so whoever finds it ended finds p moved: p, collected
// from the grid before its move, does not slip through as staying.
func (p *Presence) around(r *Region, depth int, before uint64) bool {
	to, departing := p.departingTo(before)
	at := p.currentRegion()
	if departing {
		if !p.Spawned() {
			return false
		}
		at = to
	}
	return at != nil && within(r, at, depth)
}

// within reports whether b lies up to depth rings from a.
func within(a, b *Region, depth int) bool {
	dx, dy := a.tileX-b.tileX, a.tileY-b.tileY
	return dx >= -depth && dx <= depth && dy >= -depth && dy <= depth
}

// dropGone removes from objects[from:], in place and in order, those not
// around r: marked gone below before, or moved off since they were collected.
func dropGone(objects []Tracked, from int, r *Region, before uint64) []Tracked {
	kept := objects[:from]
	for _, o := range objects[from:] {
		if o.presence().around(r, 1, before) {
			kept = append(kept, o)
		}
	}
	clear(objects[len(kept):])
	return kept
}
