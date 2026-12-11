package effect

import (
	"fmt"

	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
	"github.com/fatal10110/acis_golang/shared/skill/modbuild"
)

// The builders live in shared/skill/modbuild; these are them over this
// server's owners.

// PassiveFuncs builds the stat functions a passive skill contributes for as
// long as its owner has it learned, all owned by def's skill and level (see
// modbuild.PassiveFuncs).
func PassiveFuncs(def modelskill.Definition) ([]Mod, error) {
	mods, err := modbuild.PassiveFuncs(def, ModOwnerSkill)
	if err != nil && def.Activation != modelskill.ActivationPassive {
		return nil, fmt.Errorf("effect: %w", err)
	}
	return mods, err
}

// SkillStatFuncs builds def's top-level func templates as Mods owned by the
// skill level, regardless of operate type (see modbuild.SkillStatFuncs).
func SkillStatFuncs(def modelskill.Definition) ([]Mod, error) {
	return modbuild.SkillStatFuncs(def, ModOwnerSkill)
}

// TemplatePassiveMods builds the func templates of the passives lookup
// resolves (see modbuild.TemplatePassiveMods).
func TemplatePassiveMods(lookup modbuild.SkillLookup, passives []modelskill.Ref) ([]Mod, error) {
	return modbuild.TemplatePassiveMods(lookup, passives, ModOwnerSkill)
}
