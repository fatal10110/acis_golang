package modbuild

import (
	"errors"
	"fmt"

	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
	"github.com/fatal10110/acis_golang/shared/skill/conditions"
	"github.com/fatal10110/acis_golang/shared/skill/modifier"
	"github.com/fatal10110/acis_golang/shared/skill/stat"
)

// ErrEnchantNeedsItem is the expected skip when a skill's func templates
// include an enchant op and the owner is not an item. NPC and summon
// template passives have no item owner.
var ErrEnchantNeedsItem = errors.New("enchant stat funcs need an item owner")

// SkillLookup resolves a loaded skill definition by id and level.
type SkillLookup interface {
	Definition(modelskill.Ref) (*modelskill.Definition, bool)
}

// StatFuncs builds templates as Mods attributed to owner, in template order.
// ownerSkill is the skill that owns them, which a template's attached <cond>
// is tested with when the Mod is attached.
func StatFuncs[O modifier.Owner[O]](owner O, templates []modelskill.FuncTemplate, ownerSkill conditions.Skill) ([]modifier.Mod[O], error) {
	mods := make([]modifier.Mod[O], 0, len(templates))
	for _, tmpl := range templates {
		gate, err := FuncCondition(tmpl.Condition)
		if err != nil {
			return nil, err
		}
		attach, err := conditions.CompiledClause(tmpl.AttachCondition)
		if err != nil {
			return nil, err
		}
		s, err := stat.ByName(tmpl.Stat)
		if err != nil {
			return nil, err
		}
		op, err := statOp(tmpl.Op)
		if err != nil {
			return nil, err
		}
		mods = append(mods, modifier.Mod[O]{
			Stat: s, Op: op, Value: tmpl.Value, Cond: gate, Owner: owner,
			Attach: attach, AttachSkill: ownerSkill,
		})
	}
	return mods, nil
}

// SkillStatFuncs builds def's top-level func templates as Mods owned by the
// skill level (ownerOf), regardless of operate type. NPC XML type="PASSIVE"
// is a template skill kind, not an operate-type gate: Attackable and
// Playable actors attach those func templates even when the skill itself is
// not ActivationPassive.
func SkillStatFuncs[O modifier.Owner[O]](def modelskill.Definition, ownerOf func(modelskill.Ref) O) ([]modifier.Mod[O], error) {
	owner := ownerOf(modelskill.Ref{ID: def.ID, Level: def.Level})
	return StatFuncs(owner, def.Funcs, conditions.SkillOf(def.Extra().Stat))
}

// PassiveFuncs builds the stat functions a passive skill contributes for as
// long as its owner has it learned. Unlike a buff, a passive skill never
// becomes a running effect: its level's raw Funcs are its entire behavior,
// meant to be attached directly to the learner's stat calculator once (on
// learn, on restoring a saved character, or on equipping an item that grants
// it) and left there until the skill is unlearned or the granting item
// unequipped.
//
// The returned Mods share one owner identity — def's skill and level — so a
// caller can later remove every one of them together.
func PassiveFuncs[O modifier.Owner[O]](def modelskill.Definition, ownerOf func(modelskill.Ref) O) ([]modifier.Mod[O], error) {
	if def.Activation != modelskill.ActivationPassive {
		return nil, fmt.Errorf("skill %d level %d is not a passive skill", def.ID, def.Level)
	}
	return SkillStatFuncs(def, ownerOf)
}

// TemplatePassiveMods resolves passives through lookup and builds each
// skill's func templates. Missing id/level pairs and enchant funcs without
// an item owner are skipped. Any other SkillStatFuncs error is returned so
// a typo'd stat name or op cannot silently contribute zero stats.
func TemplatePassiveMods[O modifier.Owner[O]](lookup SkillLookup, passives []modelskill.Ref, ownerOf func(modelskill.Ref) O) ([]modifier.Mod[O], error) {
	if lookup == nil || len(passives) == 0 {
		return nil, nil
	}
	var mods []modifier.Mod[O]
	for _, ref := range passives {
		def, ok := lookup.Definition(ref)
		if !ok {
			continue
		}
		fns, err := SkillStatFuncs(*def, ownerOf)
		if err != nil {
			if errors.Is(err, ErrEnchantNeedsItem) {
				continue
			}
			return nil, fmt.Errorf("template passive skill %d level %d: %w", ref.ID, ref.Level, err)
		}
		mods = append(mods, fns...)
	}
	return mods, nil
}

func statOp(op modelskill.FuncOp) (modifier.Op, error) {
	switch op {
	case modelskill.FuncAdd:
		return modifier.OpAdd, nil
	case modelskill.FuncAddMul:
		return modifier.OpAddMul, nil
	case modelskill.FuncSub:
		return modifier.OpSub, nil
	case modelskill.FuncSubDiv:
		return modifier.OpSubDiv, nil
	case modelskill.FuncMul:
		return modifier.OpMul, nil
	case modelskill.FuncBaseMul:
		return modifier.OpBaseMul, nil
	case modelskill.FuncDiv:
		return modifier.OpDiv, nil
	case modelskill.FuncSet:
		return modifier.OpSet, nil
	case modelskill.FuncBaseAdd:
		return modifier.OpBaseAdd, nil
	case modelskill.FuncEnchant:
		return 0, ErrEnchantNeedsItem
	default:
		return 0, fmt.Errorf("unknown stat func op %s", op)
	}
}
