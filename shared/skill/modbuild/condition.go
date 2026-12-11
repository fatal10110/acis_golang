// Package modbuild builds the stat modifiers (see shared/skill/modifier)
// that skill and item data describe, with the conditions that gate them.
//
// The builders are generic over the owner of a modifier: whoever holds the
// modifiers passes its own owner constructor, or uses Owner when it keeps no
// bookkeeping beyond what attached them.
//
// A data condition can only be asked of a holder that is a
// conditions.Actor. A calculation for any other holder leaves every gated
// modifier out, so such a holder asks Unevaluable first.
package modbuild

import (
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
	"github.com/fatal10110/acis_golang/shared/skill/conditions"
	"github.com/fatal10110/acis_golang/shared/skill/modifier"
	"github.com/fatal10110/acis_golang/shared/skill/stat"
)

// AttachOwner is an owner Attachable can place: it also says whether the
// modifiers are an item's.
type AttachOwner[O any] interface {
	modifier.Owner[O]
	// OfItem reports whether the owner is an item with a template, whose
	// attached <cond> is tested against the holder itself.
	OfItem() bool
}

// FuncCondition builds the gate for one stat func from its own direct
// predicate (a func element's child, e.g. <add ...><using .../></add>),
// tested on every calculation against the calculation's target and skill. A
// predicate that holds no condition (see conditions.Compile) gates nothing.
// Returns (nil, nil) when it does not gate.
func FuncCondition(direct *modelskill.Condition) (modifier.Condition, error) {
	return gateOf(conditions.CompiledNode(direct))
}

// gateOf wraps a compiled func predicate as a gate, nil when it holds no
// condition.
func gateOf(c conditions.Condition, err error) (modifier.Condition, error) {
	if err != nil || c == nil {
		return nil, err
	}
	return conditionGate{c}, nil
}

// conditionGate adapts a built condition into a modifier.Condition: it
// resolves effector, as passed to Calculator.Calc, to a conditions.Actor and
// does not hold for one that is none (see Unevaluable). A test that aborts
// (it reached a <not> around no condition, see conditions.Evaluate) does not
// hold either.
type conditionGate struct{ cond conditions.Condition }

func (g conditionGate) Test(effector stat.Actor, effected conditions.Actor, skill conditions.Skill) bool {
	actor, ok := effector.(conditions.Actor)
	if !ok {
		return false
	}
	return g.cond.Test(actor, effected, skill)
}

// Unevaluable returns the mods of fns carrying a data condition, a gate or
// an attached <cond>, that cannot be asked of effector because it is not a
// conditions.Actor. A calculation or an attach would treat each as not
// holding without ever testing it, so a result computed for effector is
// wrong whenever this is not empty. It is nil for any conditions.Actor.
func Unevaluable[O modifier.Owner[O]](fns []modifier.Mod[O], effector stat.Actor) []modifier.Mod[O] {
	if _, ok := effector.(conditions.Actor); ok {
		return nil
	}
	var out []modifier.Mod[O]
	for _, m := range fns {
		if _, gated := m.Cond.(conditionGate); gated || m.Attach != nil {
			out = append(out, m)
		}
	}
	return out
}

// Attachable returns the mods of fns, attached to holder outside an effect,
// whose attached <cond> holds: a skill's funcs are tested against no target,
// an item's against holder itself. fns itself is returned when every mod
// attaches.
func Attachable[O AttachOwner[O]](fns []modifier.Mod[O], holder conditions.Actor) []modifier.Mod[O] {
	return keep(fns, func(m modifier.Mod[O]) bool {
		var effected conditions.Actor
		if m.Owner.OfItem() {
			effected = holder
		}
		return m.Attaches(holder, effected)
	})
}

// Attaching returns the mods of fns whose attached <cond> holds for effector
// applying them to effected (nil for none). fns itself is returned when
// every mod attaches.
func Attaching[O modifier.Owner[O]](fns []modifier.Mod[O], effector, effected conditions.Actor) []modifier.Mod[O] {
	return keep(fns, func(m modifier.Mod[O]) bool { return m.Attaches(effector, effected) })
}

// keep returns the mods of fns accept accepts, fns itself when it accepts
// every one.
func keep[O modifier.Owner[O]](fns []modifier.Mod[O], accept func(modifier.Mod[O]) bool) []modifier.Mod[O] {
	for i, m := range fns {
		if accept(m) {
			continue
		}
		kept := append(make([]modifier.Mod[O], 0, len(fns)-1), fns[:i]...)
		for _, rest := range fns[i+1:] {
			if accept(rest) {
				kept = append(kept, rest)
			}
		}
		return kept
	}
	return fns
}
