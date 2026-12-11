package effect

import (
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
	"github.com/fatal10110/acis_golang/shared/skill/conditions"
	"github.com/fatal10110/acis_golang/shared/skill/modbuild"
)

// ErrEnchantNeedsItem is the expected skip when a skill's func templates
// include an enchant op and the owner is not an item. NPC and summon
// template passives have no item owner.
var ErrEnchantNeedsItem = modbuild.ErrEnchantNeedsItem

// statFuncs builds templates as Mods attributed to owner. ownerSkill is the
// skill that owns them, which a template's attached <cond> is tested with
// when the Mod is attached.
func statFuncs(owner ModOwner, templates []modelskill.FuncTemplate, ownerSkill conditions.Skill) ([]Mod, error) {
	return modbuild.StatFuncs(owner, templates, ownerSkill)
}

// DamageOverTimeInput is the state a periodic HP damage tick needs.
