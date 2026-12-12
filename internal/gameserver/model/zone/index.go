package zone

import (
	"sync"
	"sync/atomic"

	"github.com/fatal10110/acis_golang/shared/model/location"
	zonedata "github.com/fatal10110/acis_golang/shared/model/zone"
)

// Index holds every loaded zone and attaches each one to the world grid
// regions its footprint touches, so position lookups only scan the zones
// near a point. Build it with Add before it is shared; afterwards its zones
// only change all at once, through Swap, and it is safe for concurrent
// readers (per-zone occupancy state has its own locking).
type Index struct {
	zones atomic.Pointer[zoneSet]
}

// zoneSet is the zones an Index holds at one time. Once swapped out, it
// keeps which of its zones held each creature (holders), so a creature
// still synced against it can leave them.
type zoneSet struct {
	zonedata.Grid[Kind]

	retire sync.Once
	held   map[int32][]Kind
}

// NewIndex returns an empty Index.
func NewIndex() *Index {
	ix := &Index{}
	ix.zones.Store(&zoneSet{})
	return ix
}

// NewIndexOf returns an Index of the zones definitions declare, attached to
// the regions definitions holds them in.
func NewIndexOf(definitions *zonedata.Index) (*Index, error) {
	grid, err := zonedata.MapGrid(definitions, FromDefinition)
	if err != nil {
		return nil, err
	}
	ix := &Index{}
	ix.zones.Store(&zoneSet{Grid: *grid})
	return ix, nil
}

// set returns the zones ix holds now.
func (ix *Index) set() *zoneSet { return ix.zones.Load() }

// Swap makes the zones of next the ones ix holds, for every holder of ix at
// once, and returns an index of the zones ix held until then. next must not
// be used afterwards.
func (ix *Index) Swap(next *Index) *Index {
	old := &Index{}
	old.zones.Store(ix.zones.Swap(next.set()))
	return old
}

// Add registers k and attaches it to every region whose rectangle its
// footprint overlaps (see zonedata.Grid). Add only builds an index no one
// else holds yet.
func (ix *Index) Add(k Kind) { ix.set().Add(k, k.Core().Form()) }

// All returns every zone in load order.
func (ix *Index) All() []Kind { return ix.set().All() }

// ByID returns the first zone with the given id.
func (ix *Index) ByID(id int) (Kind, bool) {
	for _, k := range ix.set().All() {
		if k.Core().ID() == id {
			return k, true
		}
	}
	return nil, false
}

// At returns the zones attached to the region containing (x, y); nil when
// the point falls outside the world or no zone touches that region.
func (ix *Index) At(x, y int) []Kind { return ix.set().At(x, y) }

// Around returns the zones attached to the region containing (x, y) and to
// the regions around it, each once: the region's own zones first, then
// those of the three-by-three block centred on it, column by column. nil
// when the point falls outside the world.
func (ix *Index) Around(x, y int) []Kind { return ix.set().Around(x, y) }

// Revalidate syncs a's zone occupancy against its current position: every
// zone near a is entered or left as needed. Call it whenever an actor
// moves or teleports. A creature last synced against zones a reload has
// swapped out leaves them first (see Rebase).
func (ix *Index) Revalidate(a Actor) {
	set := ix.set()
	dropped := set.sync(a)
	set.revalidate(a)
	settleDropped(a, dropped)
}

func (s *zoneSet) revalidate(a Actor) {
	pos := a.Position()
	for _, k := range s.At(pos.X, pos.Y) {
		Revalidate(k, a)
	}
}

// RevalidateIn syncs a's zone occupancy, at its current position, against
// the zones attached to the region containing held: the region holding a,
// which an instant teleport leaves a in until its next move.
func (ix *Index) RevalidateIn(a Actor, held location.Location) {
	set := ix.set()
	dropped := set.sync(a)
	for _, k := range set.At(held.X, held.Y) {
		Revalidate(k, a)
	}
	settleDropped(a, dropped)
}

// RevalidateMove synchronizes zones near both the prior and current
// positions, so crossing a world-region boundary evicts zones left behind
// without restarting zones that span the boundary.
func (ix *Index) RevalidateMove(a Actor, previous location.Location) {
	set := ix.set()
	dropped := set.sync(a)
	for _, k := range set.At(previous.X, previous.Y) {
		Revalidate(k, a)
	}
	set.revalidate(a)
	settleDropped(a, dropped)
}

// RemoveFrom evicts a from every zone attached to the region containing
// (x, y). Call it with the actor's previous position when it leaves a
// region or the world entirely.
func (ix *Index) RemoveFrom(a Actor, x, y int) {
	set := ix.set()
	dropped := set.sync(a)
	for _, k := range set.At(x, y) {
		Remove(k, a)
	}
	settleDropped(a, dropped)
}

// FindAt returns the first zone of type T whose volume contains
// (x, y, z).
func FindAt[T Kind](ix *Index, x, y, z int) (T, bool) {
	for _, k := range ix.At(x, y) {
		if t, ok := k.(T); ok && k.Core().ContainsPoint(x, y, z) {
			return t, true
		}
	}
	var zero T
	return zero, false
}

// FindAtXY returns the first zone of type T whose footprint contains
// (x, y), probed at each zone's upper z bound.
func FindAtXY[T Kind](ix *Index, x, y int) (T, bool) {
	for _, k := range ix.At(x, y) {
		if t, ok := k.(T); ok && k.Core().ContainsXY(x, y) {
			return t, true
		}
	}
	var zero T
	return zero, false
}

// EffectRangeInPeaceZone reports whether a skill's effect range around
// (x, y, z) overlaps a peace-suspending zone attached to the region
// containing (regionX, regionY) — the caster's own region, not necessarily
// the region containing (x, y, z): the zone lookup is region-only. It
// samples the center point and the four axis-aligned range offsets (a
// diamond sample). A nil index, a server
// booted without zones, holds none.
func (ix *Index) EffectRangeInPeaceZone(regionX, regionY, x, y, z, effectRange int) bool {
	if ix == nil {
		return false
	}
	zones := ix.At(regionX, regionY)
	if len(zones) == 0 {
		return false
	}
	samples := [5][2]int{
		{x, y},
		{x + effectRange, y},
		{x - effectRange, y},
		{x, y + effectRange},
		{x, y - effectRange},
	}
	for _, k := range zones {
		if !peaceCapable(k) {
			continue
		}
		for _, s := range samples {
			if k.Core().ContainsPoint(s[0], s[1], z) {
				return true
			}
		}
	}
	return false
}

// MotherTreeBonus reports the flat HP and MP regeneration bonuses of the
// first Mother Tree zone whose volume contains (x, y, z), whatever race it
// admits.
func (ix *Index) MotherTreeBonus(x, y, z int) (hp, mp int, ok bool) {
	t, ok := FindAt[*MotherTree](ix, x, y, z)
	if !ok {
		return 0, 0, false
	}
	return t.HPBonus, t.MPBonus, true
}

// peaceCapable reports whether k is one of the zone kinds that can suspend
// hostilities: an explicit Peace zone, a monster-race derby track, or a
// town whose data marks it peaceful.
func peaceCapable(k Kind) bool {
	switch v := k.(type) {
	case *Peace:
		return true
	case *DerbyTrack:
		return true
	case *Town:
		return v.Peaceful
	}
	return false
}

// OfKind returns every zone of type T, in load order.
func OfKind[T Kind](ix *Index) []T {
	var out []T
	for _, k := range ix.set().All() {
		if t, ok := k.(T); ok {
			out = append(out, t)
		}
	}
	return out
}
