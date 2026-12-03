package player

import "testing"

// TestKillRewardExpAndSpConfiguredFalloff pins a configured falloff: a
// factor of 1 pays the full reward at any gap, and a custom gap and factor
// start the falloff after that gap, one factor per further level.
func TestKillRewardExpAndSpConfiguredFalloff(t *testing.T) {
	tests := []struct {
		name      string
		falloff   KillLevelFalloff
		levelDiff int
		wantExp   int64
		wantSp    int
	}{
		{"factor 1 at the stock gap", KillLevelFalloff{LevelGap: 5, Factor: 1}, 20, 1000, 100},
		{"factor 1 with no gap", KillLevelFalloff{LevelGap: 0, Factor: 1}, 80, 1000, 100},
		{"custom gap not yet passed", KillLevelFalloff{LevelGap: 2, Factor: 0.5}, 2, 1000, 100},
		{"one level past a custom gap", KillLevelFalloff{LevelGap: 2, Factor: 0.5}, 3, 500, 50},
		{"three levels past a custom gap", KillLevelFalloff{LevelGap: 2, Factor: 0.5}, 5, 125, 12},
		{"gap 0 falls off from the first level", KillLevelFalloff{LevelGap: 0, Factor: 0.9}, 1, 900, 90},
		{"a large gap keeps the stock falloff away", KillLevelFalloff{LevelGap: 30, Factor: 5.0 / 6.0}, 20, 1000, 100},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			exp, sp := KillRewardExpAndSp(1000, 100, 100, 100, tt.levelDiff, tt.falloff)
			if exp != tt.wantExp || sp != tt.wantSp {
				t.Errorf("KillRewardExpAndSp(diff %d, %+v) = (%d, %d), want (%d, %d)", tt.levelDiff, tt.falloff, exp, sp, tt.wantExp, tt.wantSp)
			}
			pexp, psp := PartyKillPool(1000, 100, 100, 100, tt.levelDiff, tt.falloff)
			if pexp != tt.wantExp || psp != tt.wantSp {
				t.Errorf("PartyKillPool(diff %d, %+v) = (%d, %d), want (%d, %d)", tt.levelDiff, tt.falloff, pexp, psp, tt.wantExp, tt.wantSp)
			}
		})
	}
}
