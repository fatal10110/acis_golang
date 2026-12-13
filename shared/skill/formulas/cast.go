package formulas

import (
	"math"

	"github.com/fatal10110/acis_golang/shared/skill/statbonus"
)

// CastBreakRate returns the percent chance that incoming damage interrupts
// a magic cast before the final clamp and random roll. men must be a valid
// statbonus table index. attackCancel applies any already-resolved
// ATTACK_CANCEL stat modifiers; nil means no modifier.
func CastBreakRate(damage float64, men int, attackCancel func(float64) float64) float64 {
	base := 15 + math.Sqrt(13*damage) - (float64(statbonus.MENBonus[men]*100) - 100)
	if attackCancel != nil {
		return attackCancel(base)
	}
	return base
}

// CastBreaks reports whether rate interrupts a cast for roll, a uniform
// random draw in [0, 100). Rates are clamped to the inclusive [1, 99]
// percent range before the comparison.
func CastBreaks(rate float64, roll int) bool {
	if rate < 1 {
		rate = 1
	} else if rate > 99 {
		rate = 99
	}
	return rate > float64(roll)
}

const (
	// spiritshotCastRate scales a charged magic cast's hit and cool time.
	spiritshotCastRate = 0.70
	// minScaledHitTime floors the scaled hit time of a skill whose
	// template hit time is at least that long.
	minScaledHitTime = 500
)

// CastTime returns the hit time and cool time, in milliseconds, of a cast
// whose template times are hitTime and coolTime and whose timing scales with
// the caster; a skill with a static hit time keeps its template times
// instead. Both scale by the cast speed mAtkSpd when magic is true and by
// the attack speed pAtkSpd otherwise, and the selected one must be positive.
// charged says a spiritshot or blessed spiritshot charge is active, which
// shortens a magic cast. A template hit time of 500 ms or more never drops
// below 500ms; the cool time has no floor.
func CastTime(magic, charged bool, mAtkSpd, pAtkSpd, hitTime, coolTime int) (hit, cool int) {
	hit = AtkSpd(magic, mAtkSpd, pAtkSpd, float64(hitTime))
	cool = coolTime
	if cool > 0 {
		cool = AtkSpd(magic, mAtkSpd, pAtkSpd, float64(cool))
	}
	if magic && charged {
		hit = int(spiritshotCastRate * float64(hit))
		cool = int(spiritshotCastRate * float64(cool))
	}
	if hitTime >= minScaledHitTime && hit < minScaledHitTime {
		hit = minScaledHitTime
	}
	return hit, cool
}

// SkillReuse returns the reuse delay, in milliseconds, of a skill whose
// template reuse delay is reuseDelay; a skill with a static reuse keeps the
// template delay instead. reuseRate is the caster's resolved reuse-rate
// modifier (1 when nothing modifies it) and speed the already-computed
// attack-speed stat that times the skill: cast speed for a magic skill,
// attack speed otherwise. speed must be positive.
func SkillReuse(reuseDelay int, reuseRate float64, speed int) int {
	// Cut to whole milliseconds after each step, and divide the speed ratio
	// out before applying it: either order change shifts shipped delays.
	rated := int(float64(reuseDelay) * reuseRate)
	return int(float64(rated) * (AttackSpeedBase / float64(speed)))
}
