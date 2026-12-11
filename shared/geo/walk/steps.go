package walk

import (
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/fatal10110/acis_golang/shared/model/location"
)

const (
	// UpdateInterval is the cadence of position updates.
	UpdateInterval = 100 * time.Millisecond
	// StartUpdates is how many position updates at the start of a player's
	// move advance at its start speed before the run speed takes over.
	StartUpdates = 5
	// MaxTravelTicks is the most position updates a move may take: the most
	// a duration can hold.
	MaxTravelTicks = float64(time.Duration(1<<63-1) / UpdateInterval)
)

// Why a move cannot start.
var (
	ErrZeroSpeed = errors.New("move: actor cannot move at zero speed")
	ErrTooLong   = errors.New("move: duration exceeds limit")
)

// ValidSpeed reports that speed is one a mover can have: finite and not
// negative.
func ValidSpeed(speed float64) bool {
	return speed >= 0 && !math.IsNaN(speed) && !math.IsInf(speed, 0)
}

// TravelTicks is how many position updates cover distance when the next
// startLeft of them advance at startSpeed and the rest at speed; startLeft
// of zero or less leaves every update at speed. It is NaN or +Inf when the
// speeds cannot cover the distance.
func TravelTicks(distance float64, startLeft int, startSpeed, speed float64) float64 {
	var ticks float64
	if startLeft > 0 {
		startTicks := float64(startLeft)
		startStep := startSpeed / 10
		if startStep > 0 && distance <= startTicks*startStep {
			return math.Ceil(distance / startStep)
		}
		ticks = startTicks
		distance -= float64(startTicks * startStep)
	}
	return ticks + math.Ceil(distance/(speed/10))
}

// Outcome is where a chain of position updates leaves a straight walk.
type Outcome struct {
	// Stop is where the walker stands once the chain ends.
	Stop location.Location
	// Reached reports that the walk arrived on its destination.
	Reached bool
	// Blocked reports that the walk ended on a step the geodata refuses.
	Blocked bool
	// Points is the position after each update that ran: the chain stops
	// at the update that ends the walk, so any later step is not listed.
	Points []location.Location
}

// Steps runs a player's straight walk on the ground from origin toward target
// over t, with no path-finding: one position update for each duration of
// walking in steps, the first StartUpdates at startSpeed and the rest at
// speed. A duration of zero or less moves nothing and is not counted. It
// reads only t and changes nothing.
//
// It fails when a speed is not valid, when speed is zero and target is in
// another cell (ErrZeroSpeed), and when the walk would take more than
// MaxTravelTicks updates (ErrTooLong): the server starts no such move.
func Steps(t Terrain, origin, target location.Location, speed, startSpeed float64, steps []time.Duration) (Outcome, error) {
	if !ValidSpeed(speed) || !ValidSpeed(startSpeed) {
		return Outcome{}, fmt.Errorf("move: walk speeds %v and %v must be finite and non-negative", speed, startSpeed)
	}
	// A move within the walker's cell starts at any speed and ends on its
	// first update.
	if target.X != origin.X || target.Y != origin.Y {
		if speed == 0 {
			return Outcome{}, ErrZeroSpeed
		}
		distance := Span(false, float64(target.X)-float64(origin.X), float64(target.Y)-float64(origin.Y), 0)
		if ticks := TravelTicks(distance, StartUpdates, startSpeed, speed); math.IsNaN(ticks) || ticks > MaxTravelTicks {
			return Outcome{}, ErrTooLong
		}
	}

	leg := Leg{
		Origin:      origin,
		Accurate:    PointAt(origin),
		Destination: target,
	}
	out := Outcome{Points: make([]location.Location, 0, len(steps))}
	updates := 0
	for _, elapsed := range steps {
		if elapsed > 0 {
			updates++
			current := speed
			if updates <= StartUpdates {
				current = startSpeed
			}
			next, accurate, reached, open := Step(t, &leg, PlayerPassed(current, elapsed), true, MaxZ)
			switch {
			case !open:
				out.Blocked = true
			case reached:
				leg.Origin = Land(t, leg.Destination, MaxZ)
				out.Reached = true
			default:
				leg.Origin, leg.Accurate = next, accurate
			}
		}
		out.Points = append(out.Points, leg.Origin)
		if out.Reached || out.Blocked {
			break
		}
	}
	out.Stop = leg.Origin
	return out, nil
}
