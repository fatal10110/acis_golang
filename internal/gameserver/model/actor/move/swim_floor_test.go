package move

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/geo/block"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/location"
)

// raisedGeo is open ground at 0 with the cells of x in [256, 384) raised to
// rise, and it tells whether a height stands over a cell's floor.
type raisedGeo struct {
	staticGeo
	rise int
}

func (g raisedGeo) floor(x int) int {
	if x >= 256 && x < 384 {
		return g.rise
	}
	return 0
}

func (g raisedGeo) Height(x, _, _ int) int16 { return int16(g.floor(x)) }

func (g raisedGeo) HasLayerAtOrBelow(x, _, z int) bool { return z >= g.floor(x) }

// A swimming player's straight line along the floor at 0 runs under the
// raised cells. A rise within block.CellIgnoreHeight is the slope a straight
// line cuts under over uneven ground: the steps over it are raised onto it.
// A higher rise is terrain the line passes through, never stepped onto.
func TestSwimStepRaiseStaysWithinReachOfTheFloor(t *testing.T) {
	for _, tt := range []struct {
		rise    int
		wantTop int
	}{
		{rise: block.CellIgnoreHeight, wantTop: block.CellIgnoreHeight},
		{rise: 400, wantTop: 0},
	} {
		mover, _ := newTestMover(t, raisedGeo{staticGeo: staticGeo{canMove: true}, rise: tt.rise}, WithWaterSurface(everywhereWater))
		mover.SetSpeeds(100, 100)
		target := location.Location{X: 600}
		if _, err := mover.MoveToLocation(target); err != nil {
			t.Fatal(err)
		}
		top := 0
		for range 500 {
			if _, moving := mover.UpdatePosition(PositionUpdateInterval); !moving {
				break
			}
			top = max(top, mover.Position().Z)
		}
		if top != tt.wantTop {
			t.Errorf("rise %d: highest swim step at %d, want %d", tt.rise, top, tt.wantTop)
		}
		if at := mover.Position(); at != target {
			t.Errorf("rise %d: swim ends at %+v, want %+v", tt.rise, at, target)
		}
	}
}
