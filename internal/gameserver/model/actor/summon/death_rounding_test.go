package summon

import "testing"

// The lost percent is -0.07*level+6.5 with the product rounded first; a build
// that fuses multiply-add (arm64, GOAMD64=v3) is off by one experience point
// on these level spans.
func TestPetDeathPenaltyRoundsTheProductFirst(t *testing.T) {
	for _, c := range []struct {
		level      int
		span, want int64
	}{{11, 5000, 287}, {21, 5000, 251}, {30, 1125, 50}} {
		if got := petDeathPenalty(c.level, 0, c.span); got != c.want {
			t.Errorf("petDeathPenalty(level %d, span %d) = %d, want %d", c.level, c.span, got, c.want)
		}
	}
}
