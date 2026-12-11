package player

import "testing"

// TestWeightPenaltyBandKeepsFractionalAllowance pins #5691: the allowance is
// subtracted untruncated, so a fractional weightPenalty modifier can move a
// load across a band edge that truncating it would miss.
func TestWeightPenaltyBandKeepsFractionalAllowance(t *testing.T) {
	for _, tc := range []struct {
		name      string
		weight    int
		allowance float64
		limit     int
		want      int
	}{
		{"no allowance at the edge", 500, 0, 1000, 1},
		{"fraction pulls just under 0.5", 500, 0.5, 1000, 0},
		{"fraction pulls just under 0.666", 666, 0.5, 1000, 1},
		{"fraction pulls just under 0.8", 800, 0.5, 1000, 2},
		{"fraction pulls just under full", 1000, 0.5, 1000, 3},
		{"whole allowance still counts", 1000, 1, 1000, 3},
		{"overloaded", 1500, 0.5, 1000, 4},
		{"light load", 100, 0, 1000, 0},
		{"between edges", 700, 0, 1000, 2},
	} {
		if got := weightPenaltyBand(tc.weight, tc.allowance, tc.limit); got != tc.want {
			t.Errorf("%s: band = %d, want %d", tc.name, got, tc.want)
		}
	}
}
