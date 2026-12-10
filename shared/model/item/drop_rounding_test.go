package item

import "testing"

// 1-0.18*diff with the product rounded first; a build that fuses multiply-add
// (arm64) gives 0.46 and 0.10000000000000003.
func TestLevelPenaltyMultiplierRoundsTheProductFirst(t *testing.T) {
	for _, c := range []struct {
		attackerLevel int32
		want          float64
	}{{18, 0.45999999999999996}, {20, 0.10000000000000009}} {
		if got := LevelPenaltyMultiplier(c.attackerLevel, 10, false, true); got != c.want {
			t.Errorf("LevelPenaltyMultiplier(%d, 10) = %v, want %v", c.attackerLevel, got, c.want)
		}
	}
}
