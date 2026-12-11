package walk

import (
	"math"
	"time"

	"github.com/fatal10110/acis_golang/shared/geo/block"
	"github.com/fatal10110/acis_golang/shared/model/location"
)

// MaxZ is the highest a walker stands where no water surface caps it lower.
const MaxZ = 16410

// Terrain is the geodata a ground step reads. *engine.Engine is one.
type Terrain interface {
	// Height is the floor of the cell at (x, y) nearest z.
	Height(x, y, z int) int16
	// CanMove reports whether the straight line from (ox, oy, oz) to
	// (tx, ty, tz) is open on the ground.
	CanMove(ox, oy, oz, tx, ty, tz int) bool
}

// Point is a walker's accurate position, between cells. It is a struct of
// three fields rather than an array so that a step's values stay in
// registers.
type Point struct{ X, Y, Z float64 }

// PointAt is the accurate position of a walker that stands on at.
func PointAt(at location.Location) Point {
	return Point{X: float64(at.X), Y: float64(at.Y), Z: float64(at.Z)}
}

// Cell is the cell a mover at p lands in: a player rounds to it, any other
// mover truncates.
func (p Point) Cell(player bool) (x, y int) {
	if player {
		return RoundHalfUp(p.X), RoundHalfUp(p.Y)
	}
	return int(p.X), int(p.Y)
}

// Leg is a walker partway along a straight leg.
type Leg struct {
	// Origin is the cell the walker stands on.
	Origin location.Location
	// Accurate is its position between cells, which the updates of a leg
	// add up. A leg starts with it on Origin (PointAt).
	Accurate Point
	// Destination is the point the leg runs to.
	Destination location.Location
}

// PlayerPassed is how far a player's position update covering elapsed
// advances at speed: the elapsed whole milliseconds, at least one, of the
// speed per second. Any other mover advances speed times the elapsed
// seconds.
func PlayerPassed(speed float64, elapsed time.Duration) float64 {
	ms := elapsed.Milliseconds()
	if ms <= 0 {
		ms = 1
	}
	return speed / (1000 / float64(ms))
}

// RoundHalfUp rounds v to the nearest integer, halves toward +Inf.
func RoundHalfUp(v float64) int {
	return int(math.Floor(v + 0.5))
}

// Span is the length of the leg (dx, dy, dz): on the ground plane for a
// walker, through space for a swimmer or a flier.
func Span(spatial bool, dx, dy, dz float64) float64 {
	if !spatial {
		return math.Sqrt(float64(dx*dx) + float64(dy*dy))
	}
	return math.Sqrt(float64(dx*dx) + float64(dy*dy) + float64(dz*dz))
}

// Advance takes a walker passed units along leg, the leg measured on the
// ground plane, or through space with spatial. to is the walker's accurate
// position there and fraction the part of the leg left that it covered;
// reached reports that passed covers all of it, and to is then still the
// leg's. A player measures from the cell it stands in, any other mover from
// its accurate position (see Point.Cell).
func Advance(leg *Leg, passed float64, player, spatial bool) (to Point, fraction float64, reached bool) {
	fromX, fromY := leg.Accurate.X, leg.Accurate.Y
	if player {
		fromX, fromY = float64(leg.Origin.X), float64(leg.Origin.Y)
	}
	dx := float64(leg.Destination.X) - fromX
	dy := float64(leg.Destination.Y) - fromY
	dz := float64(leg.Destination.Z) - float64(leg.Origin.Z)
	left := Span(spatial, dx, dy, dz)
	if left == 0 || passed >= left {
		return leg.Accurate, 1, true
	}
	fraction = passed / left
	// Each product is rounded before it is added: the position accumulates
	// over the leg and a fused multiply-add rounds once.
	return Point{X: leg.Accurate.X + float64(dx*fraction), Y: leg.Accurate.Y + float64(dy*fraction), Z: leg.Accurate.Z + float64(dz*fraction)}, fraction, false
}

// Land is at moved onto the floor of its cell nearest its height, no higher
// than maxZ: where a ground walk that arrives on at stands.
func Land(t Terrain, at location.Location, maxZ int) location.Location {
	at.Z = min(int(t.Height(at.X, at.Y, at.Z)), maxZ)
	return at
}

// Step runs one position update of a ground walker advancing passed units
// along leg, no higher than maxZ. player selects the player rules (see
// Advance); a player also carries its accurate height from one step to the
// next, where any other mover steps from the floor it landed on.
//
// open reports that the geodata allows the step: next is then the cell the
// walker steps to and accurate its accurate position there. A refused step
// leaves the walker where it stands, and next and accurate mean nothing.
// reached reports that the step covers the rest of the leg: next is the
// destination, the walk arrives on Land of leg.Destination, and accurate is
// still the leg's, which the arrival replaces. Step moves leg.Destination
// onto its floor, whether or not the step is allowed, and changes nothing
// else of leg; the caller moves the walker.
//
// The step lands on the floor of its cell, read up to two cell heights above
// the walker, and must pass the straight line from the walker's cell. A
// walker left between two layers of a cell, on neither (a swimmer risen above
// its water under a deck), may read there the upper layer, which its line,
// starting from the layer nearest its own height, cannot reach. Rather than
// stand stranded, it then steps onto the layer nearest its own height, the
// floor it stands over, when that line is open. A walker standing on a layer
// keeps the refused step.
func Step(t Terrain, leg *Leg, passed float64, player bool, maxZ int) (next location.Location, accurate Point, reached, open bool) {
	leg.Destination = Land(t, leg.Destination, maxZ)
	accurate, _, reached = Advance(leg, passed, player, false)
	from := leg.Origin
	if reached {
		next = leg.Destination
	} else {
		next.X, next.Y = accurate.Cell(player)
		next.Z = min(int(t.Height(next.X, next.Y, from.Z+2*block.CellHeight)), maxZ)
		if !player {
			accurate.Z = float64(next.Z)
		}
	}

	if t.CanMove(from.X, from.Y, from.Z, next.X, next.Y, next.Z) {
		return next, accurate, reached, true
	}
	if int(t.Height(from.X, from.Y, from.Z)) == from.Z {
		return next, accurate, reached, false
	}
	floor := next
	floor.Z = min(int(t.Height(next.X, next.Y, from.Z)), maxZ)
	if floor.Z == next.Z || !t.CanMove(from.X, from.Y, from.Z, floor.X, floor.Y, floor.Z) {
		return next, accurate, reached, false
	}
	if !player {
		accurate.Z = float64(floor.Z)
	}
	if reached {
		// The arrival lands on the destination's floor; keep it on this one.
		leg.Destination.Z = floor.Z
	}
	return floor, accurate, reached, true
}
