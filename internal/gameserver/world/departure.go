package world

import "sync"

// departure is the mark of an object some other queue has asked to move
// while the move itself, made on the object's own queue, is still to come.
// Until then the grid holds the object where it stood, but whoever looks
// around there leaves it out: Knows, the known-list scans and the recipients
// of a broadcast. What the object itself sees, who sees it act, and the
// Forget and Discover a region change reports are as the grid has them, so
// the move's own packets do not depend on the mark. It is read and written
// lock-free from any queue.

// Depart marks t gone from the grid: the move takes it off (Leave) and only
// its client's answer puts it back. arrive ends the mark; call it once the
// move has taken t off the grid or was given up. Calling it again does
// nothing. Marks add up: t stays marked until every one of them has ended.
func (s *State) Depart(t Tracked) (arrive func()) {
	return t.presence().depart(nil)
}

// DepartTo is Depart for a move that puts t back on the grid at (x, y) at
// once: those whose surroundings hold that point go on knowing t from where
// it stands, everyone else has lost it. Of several marks the last one's
// point counts. A point off the grid holds t nowhere.
func (s *State) DepartTo(t Tracked, x, y int) (arrive func()) {
	to, ok := s.RegionAt(x, y)
	if !ok {
		to = nil
	}
	return t.presence().depart(to)
}

func (p *Presence) depart(to *Region) (arrive func()) {
	p.departTo.Store(to)
	p.departures.Add(1)
	return sync.OnceFunc(func() { p.departures.Add(-1) })
}

// goneFrom reports whether p is marked departing for somewhere out of the
// regions up to depth rings around r.
func (p *Presence) goneFrom(r *Region, depth int) bool {
	if p.departures.Load() == 0 {
		return false
	}
	to := p.departTo.Load()
	return to == nil || !within(r, to, depth)
}

// within reports whether b lies up to depth rings from a.
func within(a, b *Region, depth int) bool {
	dx, dy := a.tileX-b.tileX, a.tileY-b.tileY
	return dx >= -depth && dx <= depth && dy >= -depth && dy <= depth
}

// dropGone removes from objects[from:], in place and in order, those gone
// from the surroundings of r.
func dropGone(objects []Tracked, from int, r *Region) []Tracked {
	kept := objects[:from]
	for _, o := range objects[from:] {
		if !o.presence().goneFrom(r, 1) {
			kept = append(kept, o)
		}
	}
	clear(objects[len(kept):])
	return kept
}
