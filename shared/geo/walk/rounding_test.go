package walk_test

import (
	"testing"

	"github.com/fatal10110/acis_golang/shared/geo/walk"
	"github.com/fatal10110/acis_golang/shared/model/location"
)

// A step rounds each product before adding it to the position. A fused
// multiply-add lands one bit lower on this leg; only a GOAMD64=v3 or arm64
// run of this test can tell.
func TestAdvanceRoundsEachProduct(t *testing.T) {
	at := location.Location{X: 100, Y: 100}
	leg := walk.Leg{Origin: at, Accurate: walk.PointAt(at), Destination: location.Location{X: 134, Y: 141}}

	to, _, reached := walk.Advance(&leg, 12.6, false, false)

	const want = 108.04303195689101
	if reached || to.X != want {
		t.Fatalf("Advance = %v (reached %v), want X %v", to, reached, want)
	}
}
