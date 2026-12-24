package cast

import (
	skilltarget "github.com/fatal10110/acis_golang/internal/gameserver/handler/target"
	"github.com/fatal10110/acis_golang/shared/model/item"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
)

// ConditionError is a cast refused by one of the skill's <cond> clauses.
// Clause carries the feedback that clause configures.
type ConditionError struct {
	Clause modelskill.ConditionClause
}

func (*ConditionError) Error() string { return "cast: skill condition not met" }

// TargetError is a cast refused by its skill's target conditions.
type TargetError struct{ Rejection skilltarget.CastRejection }

func (*TargetError) Error() string { return "cast: target condition not met" }

// ServitorSummon reports whether def summons a servitor rather than a cubic.
func ServitorSummon(def *modelskill.Definition) bool {
	return def.SkillType == modelskill.SkillTypeSummon && !def.IsCubic
}

// olympiadRestricted reports whether def is barred from Olympiad matches.
func olympiadRestricted(def *modelskill.Definition) bool {
	return def.HeroSkill || def.SkillType == modelskill.SkillTypeResurrect
}

// WeaponAllowed reports whether a creature holding the item types in held
// (see Actor.HeldItemTypeMask) may use def: def names no weapon or shield
// type, or held shares a bit with one it names. A name that is no weapon
// or armor type restricts nothing.
func WeaponAllowed(def *modelskill.Definition, held int32) bool {
	if def.Extra().WeaponsAllowed == "" {
		return true
	}
	allowed := item.ParseWornKindMask(def.Extra().WeaponsAllowed)
	return allowed == 0 || held&allowed != 0
}
