package move

import (
	"math/rand/v2"
	"reflect"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/shared/geo/walk"
	"github.com/fatal10110/acis_golang/shared/model/location"
)

// moverWalk is the walk a player mover on a queue clock takes, one
// UpdatePosition per step: the position after each update, the chain ending
// with the update that stops the mover.
func moverWalk(t testing.TB, geo Geo, origin, target location.Location, speed, startSpeed float64, steps []time.Duration) (walk.Outcome, error) {
	t.Helper()
	mover, err := NewCreatureMove(origin, speed, geo, WithQueue(newMoveClock().q))
	if err != nil {
		t.Fatal(err)
	}
	mover.SetSpeeds(speed, startSpeed)
	if _, err := mover.MoveStraightToLocation(target); err != nil {
		return walk.Outcome{}, err
	}
	out := walk.Outcome{Points: make([]location.Location, 0, len(steps))}
	for _, step := range steps {
		_, moving := mover.UpdatePosition(step)
		out.Points = append(out.Points, mover.Position())
		if !moving {
			break
		}
	}
	out.Stop = mover.Position()
	if !mover.Moving() {
		mover.mu.Lock()
		out.Blocked = mover.routeBlocked
		mover.mu.Unlock()
		out.Reached = !out.Blocked
	}
	return out, nil
}

// The shared walk is the UpdatePosition chain of a player mover: every
// position it lists is the one the mover stands on after the same update, on
// open ground and against a wall.
func TestWalkStepsMatchesUpdatePositionChain(t *testing.T) {
	steps := []time.Duration{
		100 * time.Millisecond, 100 * time.Millisecond, 130 * time.Millisecond, 100 * time.Millisecond,
		100 * time.Millisecond, 100 * time.Millisecond, 250 * time.Millisecond, time.Millisecond, 100 * time.Millisecond,
	}
	target := location.Location{X: -1000, Y: 377}

	for name, geo := range map[string]Geo{
		"open": staticGeo{canMove: true},
		"wall": wallGeo(),
	} {
		t.Run(name, func(t *testing.T) {
			to, steps := target, steps
			if name == "wall" {
				to, steps = location.Location{X: 300, Y: 10}, []time.Duration{time.Second, time.Second, time.Second, time.Second, time.Second, time.Second, time.Second, time.Second}
			}
			want, err := moverWalk(t, geo, location.Location{}, to, 115, 60, steps)
			if err != nil {
				t.Fatal(err)
			}
			got, err := walk.Steps(geo, location.Location{}, to, 115, 60, steps)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("walk = %+v, want the mover's %+v", got, want)
			}
			if wantBlocked := name == "wall"; got.Blocked != wantBlocked || got.Reached || len(got.Points) == 0 {
				t.Fatalf("blocked, reached = %v, %v; want blocked %v and not reached", got.Blocked, got.Reached, wantBlocked)
			}
		})
	}
}

// roughGeo is terrain with something to meet on every few cells: two or three
// floors per cell, floors a read from higher up resolves differently, and
// lines refused by their ends. Its Height is not idempotent on every cell, so
// an arrival that reads the floor twice shows.
type roughGeo struct{ staticGeo }

func roughHash(values ...int) uint32 {
	h := uint32(2166136261)
	for _, v := range values {
		h = (h ^ uint32(v)) * 16777619
	}
	return h ^ h>>13
}

func (roughGeo) Height(x, y, z int) int16 {
	h := roughHash(x>>4, y>>4)
	upper := 24 + int(h%5)*16
	switch {
	case h%11 == 0:
		return int16(z - 8)
	case z >= upper:
		return int16(upper)
	case h%3 == 0 && z >= upper/2:
		return int16(upper / 2)
	default:
		return 0
	}
}

func (roughGeo) CanMove(ox, oy, oz, tx, ty, tz int) bool {
	if tz-oz > 48 || oz-tz > 96 {
		return false
	}
	return roughHash(ox>>4, oy>>4, tx>>4, ty>>4, tz>>5)%9 != 0
}

// Random walks over rough terrain, from on and off its floors: the shared
// walk answers what the mover does, rejections included.
func TestWalkStepsMatchesMoverOverRoughTerrain(t *testing.T) {
	geo := roughGeo{staticGeo{}}
	rng := rand.New(rand.NewPCG(1, 2))
	var reached, blocked, walking, rejected, offFloor int
	for i := range 4000 {
		origin := location.Location{X: rng.IntN(2000) - 1000, Y: rng.IntN(2000) - 1000, Z: rng.IntN(140) - 20}
		if i%2 == 0 {
			origin.Z = int(geo.Height(origin.X, origin.Y, origin.Z))
		}
		target := location.Location{X: origin.X + rng.IntN(401) - 200, Y: origin.Y + rng.IntN(401) - 200, Z: rng.IntN(140) - 20}
		if i%40 == 0 {
			target.X, target.Y = origin.X, origin.Y
		}
		speed, startSpeed := float64(rng.IntN(300))*1.07, float64(rng.IntN(150))*0.93
		if i%97 == 0 {
			speed = 1e-12
		}
		steps := make([]time.Duration, rng.IntN(20))
		for j := range steps {
			// Zero and sub-millisecond updates among the usual ones.
			steps[j] = time.Duration(rng.IntN(300)) * time.Millisecond
			if rng.IntN(15) == 0 {
				steps[j] = time.Duration(rng.IntN(1000)) * time.Microsecond
			}
		}

		want, wantErr := moverWalk(t, geo, origin, target, speed, startSpeed, steps)
		got, err := walk.Steps(geo, origin, target, speed, startSpeed, steps)
		if (err == nil) != (wantErr == nil) || err != nil && err.Error() != wantErr.Error() {
			t.Fatalf("walk %d %v -> %v at %v/%v: error = %v, want the mover's %v", i, origin, target, speed, startSpeed, err, wantErr)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("walk %d %v -> %v at %v/%v by %v: %+v, want the mover's %+v", i, origin, target, speed, startSpeed, steps, got, want)
		}
		switch {
		case err != nil:
			rejected++
		case got.Reached:
			reached++
		case got.Blocked:
			blocked++
		default:
			walking++
		}
		if err == nil && int(geo.Height(origin.X, origin.Y, origin.Z)) != origin.Z && got.Stop != origin {
			offFloor++
		}
	}
	if reached == 0 || blocked == 0 || walking == 0 || rejected == 0 || offFloor == 0 {
		t.Fatalf("reached %d, blocked %d, walking %d, rejected %d, moved from off the floor %d: want every case sampled", reached, blocked, walking, rejected, offFloor)
	}
}
