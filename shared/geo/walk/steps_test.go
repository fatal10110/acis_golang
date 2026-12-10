package walk_test

import (
	"errors"
	"math"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/shared/geo/engine"
	"github.com/fatal10110/acis_golang/shared/geo/walk"
	"github.com/fatal10110/acis_golang/shared/model/location"
)

// A client walks over the engine it loaded.
var _ walk.Terrain = (*engine.Engine)(nil)

// terrain is a Terrain from two functions; a nil one is flat open ground.
type terrain struct {
	height  func(x, y, z int) int
	canMove func(ox, oy, oz, tx, ty, tz int) bool
}

func (g terrain) Height(x, y, z int) int16 {
	if g.height == nil {
		return 0
	}
	return int16(g.height(x, y, z))
}

func (g terrain) CanMove(ox, oy, oz, tx, ty, tz int) bool {
	return g.canMove == nil || g.canMove(ox, oy, oz, tx, ty, tz)
}

func repeat(n int, d time.Duration) []time.Duration {
	steps := make([]time.Duration, n)
	for i := range steps {
		steps[i] = d
	}
	return steps
}

func TestSteps(t *testing.T) {
	// wall closes every line that crosses x = 30.
	wall := terrain{canMove: func(ox, _, _, tx, _, _ int) bool { return (ox <= 30) == (tx <= 30) }}
	at := func(x, y, z int) location.Location { return location.Location{X: x, Y: y, Z: z} }

	tests := []struct {
		name              string
		terrain           terrain
		from, to          location.Location
		speed, startSpeed float64
		steps             []time.Duration
		points            []location.Location
		reached, blocked  bool
	}{
		{
			name: "start speed for five updates, then run speed",
			to:   at(500, 0, 0), speed: 100, startSpeed: 10, steps: repeat(6, time.Second),
			points: []location.Location{at(10, 0, 0), at(20, 0, 0), at(30, 0, 0), at(40, 0, 0), at(50, 0, 0), at(150, 0, 0)},
		},
		{
			name: "the cell stepped to rounds half up",
			to:   at(100, 100, 0), speed: 100, startSpeed: 100, steps: repeat(1, 100*time.Millisecond),
			points: []location.Location{at(7, 7, 0)},
		},
		{
			name: "whole milliseconds only",
			to:   at(100, 0, 0), speed: 1000, startSpeed: 1000, steps: []time.Duration{2*time.Millisecond + 900*time.Microsecond},
			points: []location.Location{at(2, 0, 0)},
		},
		{
			name: "under a millisecond counts as one",
			to:   at(100, 0, 0), speed: 3000, startSpeed: 3000, steps: []time.Duration{time.Microsecond},
			points: []location.Location{at(3, 0, 0)},
		},
		{
			name: "no time moves nothing and uses up no start update",
			to:   at(500, 0, 0), speed: 100, startSpeed: 10,
			steps:  append([]time.Duration{0, -time.Second}, repeat(6, time.Second)...),
			points: []location.Location{at(0, 0, 0), at(0, 0, 0), at(10, 0, 0), at(20, 0, 0), at(30, 0, 0), at(40, 0, 0), at(50, 0, 0), at(150, 0, 0)},
		},
		{
			name: "the update reaching the destination lands on it and ends the chain",
			to:   at(50, 0, 0), speed: 200, startSpeed: 200, steps: repeat(5, 100*time.Millisecond),
			points: []location.Location{at(20, 0, 0), at(40, 0, 0), at(50, 0, 0)}, reached: true,
		},
		{
			name: "a refused update stops where the walker stands", terrain: wall,
			to: at(100, 0, 0), speed: 200, startSpeed: 100, steps: repeat(10, 100*time.Millisecond),
			points: []location.Location{at(10, 0, 0), at(20, 0, 0), at(30, 0, 0), at(30, 0, 0)}, blocked: true,
		},
		{
			name:    "the arrival reads the floor of the floor it stepped to",
			terrain: terrain{height: func(_, _, z int) int { return z - 8 }},
			to:      at(5, 0, 100), speed: 100, startSpeed: 100, steps: repeat(1, time.Second),
			points: []location.Location{at(5, 0, 84)}, reached: true,
		},
		{
			name:    "no higher than the world",
			terrain: terrain{height: func(int, int, int) int { return walk.MaxZ + 100 }},
			from:    at(0, 0, walk.MaxZ), to: at(100, 0, 0), speed: 100, startSpeed: 100, steps: repeat(1, 100*time.Millisecond),
			points: []location.Location{at(10, 0, walk.MaxZ)},
		},
		{
			name: "a move within the cell needs no speed",
			to:   at(0, 0, 50), steps: repeat(2, time.Second),
			points: []location.Location{at(0, 0, 0)}, reached: true,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := walk.Steps(tc.terrain, tc.from, tc.to, tc.speed, tc.startSpeed, tc.steps)
			if err != nil {
				t.Fatal(err)
			}
			if len(got.Points) != len(tc.points) {
				t.Fatalf("points = %v, want %v", got.Points, tc.points)
			}
			for i, p := range tc.points {
				if got.Points[i] != p {
					t.Fatalf("points = %v, want %v", got.Points, tc.points)
				}
			}
			if got.Stop != tc.points[len(tc.points)-1] || got.Reached != tc.reached || got.Blocked != tc.blocked {
				t.Fatalf("stop, reached, blocked = %v, %v, %v; want %v, %v, %v",
					got.Stop, got.Reached, got.Blocked, tc.points[len(tc.points)-1], tc.reached, tc.blocked)
			}
		})
	}
}

func TestStepsRejectsUnusableWalks(t *testing.T) {
	to := location.Location{X: 100}
	steps := repeat(1, time.Second)
	for name, tc := range map[string]struct {
		speed, startSpeed float64
		is                error
	}{
		"zero speed":      {speed: 0, is: walk.ErrZeroSpeed},
		"endless walk":    {speed: 1e-12, is: walk.ErrTooLong},
		"negative speed":  {speed: -1},
		"negative start":  {speed: 1, startSpeed: -1},
		"not a number":    {speed: math.NaN()},
		"unbounded speed": {speed: math.Inf(1)},
	} {
		_, err := walk.Steps(terrain{}, location.Location{}, to, tc.speed, tc.startSpeed, steps)
		if err == nil || tc.is != nil && !errors.Is(err, tc.is) {
			t.Errorf("%s: error = %v, want %v", name, err, tc.is)
		}
	}
}

// A walker on neither layer of its cell, here at 40 between floors at 0 and
// 64, reads the upper one two cell heights up, which its line cannot reach,
// and steps onto the layer nearest its own height instead. One standing on a
// layer keeps the refused step.
func TestStepOntoTheFloorStoodOver(t *testing.T) {
	layers := terrain{
		height: func(_, _, z int) int {
			if z >= 48 {
				return 64
			}
			return 0
		},
		canMove: func(_, _, _, _, _, tz int) bool { return tz == 0 },
	}
	leg := walk.Leg{
		Origin:      location.Location{Z: 40},
		Accurate:    walk.Point{Z: 40},
		Destination: location.Location{X: 100, Z: 64},
	}
	for _, player := range []bool{true, false} {
		l := leg
		next, accurate, _, open := walk.Step(layers, &l, 10, player, walk.MaxZ)
		if !open || next != (location.Location{X: 10, Z: 0}) {
			t.Fatalf("player %v: step = %v, open %v; want onto the lower floor", player, next, open)
		}
		// A player keeps the height its steps added up, still near the 40
		// it started at; any other mover takes the floor it landed on.
		if player && accurate.Z < 40 || !player && accurate.Z != 0 {
			t.Fatalf("player %v: accurate height = %v", player, accurate.Z)
		}
	}

	// A reaching step moves the destination onto that floor too.
	l := leg
	if next, _, reached, open := walk.Step(layers, &l, 200, true, walk.MaxZ); !open || !reached || l.Destination.Z != 0 || next.Z != 0 {
		t.Fatalf("reaching step = %v onto %v, open %v, reached %v; want both on the lower floor", next, l.Destination, open, reached)
	}

	leg.Origin.Z, leg.Accurate.Z = 64, 64
	if next, _, _, open := walk.Step(layers, &leg, 10, true, walk.MaxZ); open {
		t.Fatalf("step from the upper floor to %v is open, want refused", next)
	}
}

// Any mover but a player measures the step from its accurate position and
// truncates the cell it lands in.
func TestStepByNonPlayerTruncates(t *testing.T) {
	leg := walk.Leg{Accurate: walk.Point{X: 0.5, Y: 0.5}, Destination: location.Location{X: 100, Y: 100}}
	next, accurate, reached, open := walk.Step(terrain{}, &leg, 10, false, walk.MaxZ)
	if !open || reached || next != (location.Location{X: 7, Y: 7}) || accurate.X <= 7.5 || accurate.X >= 7.6 {
		t.Fatalf("step = %v at %+v, open %v, reached %v; want cell (7, 7) from the accurate position", next, accurate, open, reached)
	}
}
