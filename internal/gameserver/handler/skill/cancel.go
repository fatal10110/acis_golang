package skill

import (
	"strings"

	"github.com/fatal10110/acis_golang/internal/gameserver/skill/effect"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
	"github.com/fatal10110/acis_golang/shared/skill/formulas"
)

type cancelHandler struct{}

func (cancelHandler) Types() []modelskill.SkillType {
	return []modelskill.SkillType{modelskill.SkillTypeCancel, modelskill.SkillTypeMageBane, modelskill.SkillTypeWarriorBane}
}

// Use rolls to strip a random subset of each target's active non-toggle,
// non-debuff effects, then optionally refreshes the caster's own
// self-targeted copy of this skill's effects.
func (cancelHandler) Use(cast Cast) {
	skillType := cast.Skill.SkillType.Normalized()
	minRate, maxRate := 25, 75
	if skillType != modelskill.SkillTypeCancel {
		minRate, maxRate = 40, 95
	}

	for _, obj := range cast.Targets {
		target, ok := asEffected(obj)
		if !ok || target.Dead() {
			continue
		}
		cancelOne(cast, target, skillType, minRate, maxRate)
	}

	applySelfEffects(cast, cast.Skill)
	dischargeSpiritshot(cast)
}

// cancelOne rolls each eligible effect of target against the cast's rate; the
// roll comes from the caster's combat random source (see landingRoll), so a
// pinned caster decides every strip. A bane only takes the buffs of its own
// stack types.
func cancelOne(cast Cast, target effect.Actor, skillType modelskill.SkillType, minRate, maxRate int) {
	vuln := target.CancelVulnerability(string(skillType))
	diffLevel := cast.Skill.MagicLevel - target.Level()

	eligible := func(e *effect.Effect) bool {
		if effect.NotCancellable(e.ClassTag()) {
			return false
		}
		switch skillType {
		case modelskill.SkillTypeMageBane:
			switch strings.ToLower(e.Template.StackType) {
			case "casting_time_down", "ma_up":
				return true
			}
			return false
		case modelskill.SkillTypeWarriorBane:
			switch strings.ToLower(e.Template.StackType) {
			case "attack_time_down", "speed_up":
				return true
			}
			return false
		}
		return true
	}
	effect.DispelBuffs(target.EffectList(), cast.Skill.Extra().MaxNegatedEffects, eligible, func(e *effect.Effect) bool {
		rate := formulas.CancelSuccessRate(e.Period(), diffLevel, float64(cast.Skill.Power), vuln, minRate, maxRate)
		return formulas.CancelSucceeds(rate, landingRoll(cast.Caster))
	})
}
