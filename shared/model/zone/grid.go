package zone

import (
	"slices"

	"github.com/fatal10110/acis_golang/shared/geo"
)

// Grid attaches each item added to it to the world grid regions its
// footprint touches, so a lookup only scans the items near a point. Fill it
// with Add before it is shared; afterwards it is read-only and safe for
// concurrent readers. The zero value is empty.
type Grid[K comparable] struct {
	all      []K
	byRegion [geo.RegionsX][geo.RegionsY][]K
}

// Add registers k and attaches it to every region whose rectangle form, k's
// footprint, overlaps. Region rectangles span to the start of the next
// region, so a footprint on a boundary attaches to both sides.
func (g *Grid[K]) Add(k K, form Form) {
	g.all = append(g.all, k)
	// Only the rows near the footprint can overlap it. Columns cannot be
	// narrowed the same way: IntersectsRect's corner-in-ring probe wraps in
	// 32-bit arithmetic, so a wide ring can claim a corner far outside it
	// on the x axis, but never one outside the y range of its edges.
	_, _, minY, maxY := form.Bounds()
	ry1, ry2 := regionSpan(minY, maxY, geo.WorldYMin, geo.RegionsY)
	for rx := 0; rx < geo.RegionsX; rx++ {
		x1 := geo.WorldXMin + rx*geo.RegionSize
		x2 := x1 + geo.RegionSize
		for ry := ry1; ry <= ry2; ry++ {
			y1 := geo.WorldYMin + ry*geo.RegionSize
			y2 := y1 + geo.RegionSize
			if form.IntersectsRect(x1, x2, y1, y2) {
				g.byRegion[rx][ry] = append(g.byRegion[rx][ry], k)
			}
		}
	}
}

// regionSpan returns the region indexes, clamped to 0..n-1, worth testing
// for a footprint spanning lo..hi on an axis whose grid starts at origin:
// the regions under the span plus one on each side. A region further out
// is a whole region edge away from the footprint, so no boundary
// convention lets it touch. first > last when the footprint lies off the
// grid.
func regionSpan(lo, hi, origin, n int) (first, last int) {
	// Truncating division rounds a negative offset up, which only widens
	// the span.
	return max((lo-origin)/geo.RegionSize-1, 0), min((hi-origin)/geo.RegionSize+1, n-1)
}

// All returns every item in the order it was added.
func (g *Grid[K]) All() []K { return g.all }

// Cell returns the items attached to the region in column rx and row ry,
// both counted from the region at the world's minimum corner.
func (g *Grid[K]) Cell(rx, ry int) []K { return g.byRegion[rx][ry] }

// At returns the items attached to the region containing (x, y); nil when
// the point falls outside the world or nothing touches that region.
func (g *Grid[K]) At(x, y int) []K {
	rx, ry, ok := region(x, y)
	if !ok {
		return nil
	}
	return g.byRegion[rx][ry]
}

// Around returns the items attached to the region containing (x, y) and to
// the regions around it, each once: the region's own items first, then
// those of the three-by-three block centred on it, column by column. nil
// when the point falls outside the world.
func (g *Grid[K]) Around(x, y int) []K {
	rx, ry, ok := region(x, y)
	if !ok {
		return nil
	}
	var out []K
	add := func(items []K) {
		for _, k := range items {
			if !slices.Contains(out, k) {
				out = append(out, k)
			}
		}
	}
	add(g.byRegion[rx][ry])
	for nx := rx - 1; nx <= rx+1; nx++ {
		for ny := ry - 1; ny <= ry+1; ny++ {
			if nx >= 0 && nx < geo.RegionsX && ny >= 0 && ny < geo.RegionsY {
				add(g.byRegion[nx][ny])
			}
		}
	}
	return out
}

// region returns the column and row of the region containing (x, y); ok is
// false when the point falls outside the world.
func region(x, y int) (rx, ry int, ok bool) {
	if x < geo.WorldXMin || x > geo.WorldXMax || y < geo.WorldYMin || y > geo.WorldYMax {
		return 0, 0, false
	}
	return (x - geo.WorldXMin) / geo.RegionSize, (y - geo.WorldYMin) / geo.RegionSize, true
}

// MapGrid returns a grid holding what to makes of every item of g, attached
// to the same regions in the same order, without testing any footprint
// again. It stops at the first error of to.
func MapGrid[K, T comparable](g *Grid[K], to func(K) (T, error)) (*Grid[T], error) {
	out := &Grid[T]{all: make([]T, 0, len(g.all))}
	mapped := make(map[K]T, len(g.all))
	for _, k := range g.all {
		t, err := to(k)
		if err != nil {
			return nil, err
		}
		mapped[k] = t
		out.all = append(out.all, t)
	}
	for rx := range g.byRegion {
		for ry, cell := range g.byRegion[rx] {
			if len(cell) == 0 {
				continue
			}
			to := make([]T, len(cell))
			for i, k := range cell {
				to[i] = mapped[k]
			}
			out.byRegion[rx][ry] = to
		}
	}
	return out, nil
}
