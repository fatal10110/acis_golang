package boat

import "testing"

// The boarding point rounds ratio*run before adding the origin: 12 + 0.9*-15
// is then exactly -1.5, which rounds up to -1. A fused multiply-add keeps the
// product's excess and rounds to -2; only a GOAMD64=v3 or arm64 run of this
// test can tell.
func TestAdjustedBoardingPointRoundsProductFirst(t *testing.T) {
	// A dock with no entrance line, so the walk crosses nothing.
	var d Dock
	got := d.AdjustedBoardingPoint(Point{X: 12}, Point{X: -3}, false)
	if want := (Point{X: -1}); got != want {
		t.Fatalf("AdjustedBoardingPoint = %v, want %v", got, want)
	}
}
