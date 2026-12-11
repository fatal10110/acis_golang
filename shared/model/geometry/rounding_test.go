package geometry

import "testing"

// The distance rounds each product before the sum. A fused multiply-add gives
// the neighbouring value; only a GOAMD64=v3 or arm64 run of this test can
// tell.
func TestPointSegmentDistSqRoundsEachProduct(t *testing.T) {
	const want = 5157.758932374023
	if got := pointSegmentDistSq(4, 77, 0, 0, 997, 331); got != want {
		t.Fatalf("pointSegmentDistSq = %v, want %v", got, want)
	}
}
