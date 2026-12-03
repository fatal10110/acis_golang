package player

import (
	"math"

	"github.com/fatal10110/acis_golang/internal/commons"
)

// The stock kill falloff: past a 5-level gap, each further level keeps 5/6
// of the exp and sp.
const (
	DefaultKillLevelGap    = 5
	DefaultKillLevelFactor = 5.0 / 6.0
)

// KillLevelFalloff is how a kill's exp and sp fall off as the attacker
// outlevels the victim: once the attacker is more than LevelGap levels
// above it, both are multiplied by Factor for every further level. A
// Factor of 1 pays the full reward at any gap.
//
// The zero value is the stock falloff (DefaultKillLevelGap,
// DefaultKillLevelFactor): a Factor of zero, which no loaded setting
// carries, stands for it whatever LevelGap holds.
type KillLevelFalloff struct {
	LevelGap int
	Factor   float64
}

// multiplier is the falloff's scale at levelDiff, and whether it applies.
func (f KillLevelFalloff) multiplier(levelDiff int) (float64, bool) {
	gap, factor := f.LevelGap, f.Factor
	if factor == 0 {
		gap, factor = DefaultKillLevelGap, DefaultKillLevelFactor
	}
	if levelDiff <= gap {
		return 1, false
	}
	return math.Pow(factor, float64(levelDiff-gap)), true
}

// KillRewardExpAndSp returns one attacker's exp and sp share of a kill.
//
// expReward and spReward are the victim's full reward at the current server
// rate; damage is this attacker's share of totalDamage, the combined damage
// every rewarded attacker dealt. Both are split proportionally to that
// share: a totalDamage of zero or less yields no reward.
//
// levelDiff is the attacker's level minus the victim's. Once it exceeds
// the falloff's level gap, both exp and sp are scaled down by its factor
// raised to the number of levels past the gap — unlike the drop-rate level
// penalty, this falloff has no floor, so a large enough gap yields zero
// reward. A non-positive resulting exp also zeroes
// sp, matching the reward always granting sp alongside a nonzero exp only.
//
// The returned values are narrowed through the legacy signed 32-bit reward
// contract before being widened to this package's public return types.
func KillRewardExpAndSp(expReward, spReward float64, damage, totalDamage float64, levelDiff int, falloff KillLevelFalloff) (exp int64, sp int) {
	if totalDamage <= 0 {
		return 0, 0
	}

	xp := expReward * damage / totalDamage
	spF := spReward * damage / totalDamage

	if m, ok := falloff.multiplier(levelDiff); ok {
		xp *= m
		spF *= m
	}

	if xp <= 0 {
		return 0, 0
	}
	if spF <= 0 {
		spF = 0
	}
	return int64(commons.TruncInt32Sat(xp)), int(commons.TruncInt32Sat(spF))
}
