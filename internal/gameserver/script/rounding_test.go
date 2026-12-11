package script

import "testing"

// A negative bearing rounds its degrees before the full turn is added. A fused
// multiply-add gives the neighbouring value; only a GOAMD64=v3 or arm64 run of
// this test can tell.
func TestAngleFromRoundsDegreesFirst(t *testing.T) {
	const want = 278.13010235415595
	if got := AngleFrom(Loc{}, Loc{X: 1, Y: -7}); got != want {
		t.Fatalf("AngleFrom = %v, want %v", got, want)
	}
}
