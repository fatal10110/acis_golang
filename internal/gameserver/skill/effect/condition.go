package effect

import (
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
	"github.com/fatal10110/acis_golang/shared/skill/conditions"
	"github.com/fatal10110/acis_golang/shared/skill/modbuild"
)

// Attachable returns the mods of fns, attached to owner outside an effect
// list, whose attached <cond> holds: a skill's funcs are tested against no
// target, an item's against owner itself. An effect's funcs are tested by
// its list each time the effect activates. fns itself is returned when
// every mod attaches.
func Attachable(fns []Mod, owner conditions.Actor) []Mod {
	return modbuild.Attachable(fns, owner)
}

// attachableFuncs is e's funcs whose attached condition holds for e's
// effector applying it to its effected.
func (e *Effect) attachableFuncs() []Mod {
	return modbuild.Attaching(e.Funcs, conditions.ActorOf(e.Effector), conditions.ActorOf(e.Effected))
}

// Admits reports whether tmpl's attached <cond> (the <cond> sibling gating
// the whole <effect> block) holds for effector applying meta's effect to
// effected, tested with meta as the skill under test. An effect whose
// attached condition fails is never created. A template with no attached
// condition, or one that holds no condition, always admits. A condition
// that does not compile, a nil effector, or a test that aborts does not.
// effected may lack a condition view, failing every target-side test.
func Admits(effector, effected Actor, meta Skill, tmpl modelskill.EffectTemplate) bool {
	if tmpl.AttachCondition == nil {
		return true
	}
	cond, err := conditions.CompiledClause(tmpl.AttachCondition)
	if err != nil {
		return false
	}
	if cond == nil {
		return true
	}
	caster := conditions.ActorOf(effector)
	if caster == nil {
		return false
	}
	return cond.Test(caster, conditions.ActorOf(effected), conditions.SkillOf(meta.Stat))
}
