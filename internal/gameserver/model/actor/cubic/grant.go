package cubic

import (
	"time"

	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
)

const (
	// beginnerLifeCubicSkill is Life Cubic for Beginners, which always
	// grants its cubic at beginnerLifeCubicLevel.
	beginnerLifeCubicSkill = 4338
	beginnerLifeCubicLevel = 8
	// enchantedLevelBase is the last regular skill level; an enchanted
	// granting skill fires its cubic at enchantedCubicLevelBase plus one
	// level per enchantedLevelsPerCubicLevel enchant levels.
	enchantedLevelBase           = 100
	enchantedLevelsPerCubicLevel = 7
	enchantedCubicLevelBase      = 8
)

// Grant is what a cubic-summoning skill gives. All but Lifetime is fixed when
// the cubic is admitted: granting an active cubic again only restarts its
// lifetime.
type Grant struct {
	ID ID
	// Level is the level the cubic casts its skills at.
	Level int
	// ActivationChance is the percent chance that one tick of a cubic other
	// than the Life Cubic acts.
	ActivationChance int
	// MAtk is the cubic's own magic attack, the one its landing rolls use.
	MAtk int
	// Interval is the time between two ticks.
	Interval time.Duration
	// Lifetime is how long the cubic lasts from this grant on.
	Lifetime time.Duration
}

// GrantOf reads the cubic def summons. Its magic attack is def's power
// truncated to a whole number.
func GrantOf(def modelskill.Definition) Grant {
	extra := def.Extra()
	return Grant{
		ID:               ID(extra.NpcID),
		Level:            grantedLevel(def),
		ActivationChance: extra.CubicActivationChance,
		MAtk:             int(def.Power),
		Interval:         time.Duration(extra.CubicActivationTime) * time.Second,
		Lifetime:         time.Duration(extra.SummonTotalLifeTime) * time.Millisecond,
	}
}

// grantedLevel resolves the level a granted cubic casts its skills at: Life
// Cubic for Beginners always grants level 8, and a granting-skill level above
// 100 (enchanted skill levels) collapses through a truncating
// integer-division formula.
func grantedLevel(def modelskill.Definition) int {
	switch {
	case def.ID == beginnerLifeCubicSkill:
		return beginnerLifeCubicLevel
	case def.Level > enchantedLevelBase:
		// ((level - 100) / 7) + 8 in all-int arithmetic; Go's integer
		// division truncates toward zero.
		return (def.Level-enchantedLevelBase)/enchantedLevelsPerCubicLevel + enchantedCubicLevelBase
	default:
		return def.Level
	}
}
