package commons

import "testing"

// 5*0.7 rounds to exactly 3.5, while the unrounded product is just below it.
// The caller's product must be rounded before the half-up test, also when the
// call is inlined; only a build that fuses multiply-add (arm64) can fail here.
func TestRoundHalfUpRoundsTheCallersProductFirst(t *testing.T) {
	for _, c := range []struct {
		x, y float64
		want int64
	}{{5, 0.7, 4}, {10, 0.15, 2}, {15, 0.7, 11}} {
		if got := RoundHalfUp(c.x * c.y); got != c.want {
			t.Errorf("RoundHalfUp(%v * %v) = %d, want %d", c.x, c.y, got, c.want)
		}
	}
}
