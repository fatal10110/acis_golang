// Package creaturestat finalizes a creature's stats: the builtin step each
// kind of creature runs for a stat, and the floor the result of the stat's
// chain is held to. The caller supplies the creature's facts and a Resolver
// that runs its chain.
package creaturestat

import (
	"github.com/fatal10110/acis_golang/shared/skill/conditions"
	"github.com/fatal10110/acis_golang/shared/skill/stat"
)

// Resolver runs the chain a creature holds for a stat: the creature's
// modifiers of it around the builtin step of its kind (see Builtin). How the
// chain is found, and whether it is stored, is the Resolver's business.
type Resolver interface {
	// Calc runs s's chain for actor from base, against target (nil for none)
	// for skill (nil for none).
	Calc(s stat.Stat, actor stat.Actor, base float64, target conditions.Actor, skill conditions.Skill) float64
}

// Calc finalizes base for s: the chain r resolves, run for actor against
// target (nil for none) for skill (nil for none). A non-positive result of a
// stat that can't be negative is floored at one, even when no modifier or
// builtin applies to s and the base passed through unchanged.
//
// Calc allocates nothing of its own when r and actor box without a copy, as
// a struct holding one pointer does.
func Calc(r Resolver, s stat.Stat, actor stat.Actor, base float64, target conditions.Actor, skill conditions.Skill) float64 {
	value := r.Calc(s, actor, base, target, skill)
	// Nothing reads such a stat at zero: shield defence is read only after a
	// successful block, and every shield carries its own defence.
	if s.CantBeNegative() && value <= 0 {
		return 1
	}
	return value
}
