// Package cubic models a player's active cubics: which fixed skills each
// cubic type casts, the capped, ordered set of cubics a player can have
// active at once, and the tick each of them acts on.
package cubic

import "github.com/fatal10110/acis_golang/shared/network/wireconst"

// ID identifies which cubic type is active. Each type casts a fixed set of
// skills and is either offensive (fires at the owner's current target) or
// supportive (the life cubic heals the party).
type ID = wireconst.CubicID

// The nine cubic types, in their shipped display order.
const (
	Storm       = wireconst.CubicStorm
	Vampiric    = wireconst.CubicVampiric
	Life        = wireconst.CubicLife
	Viper       = wireconst.CubicViper
	Poltergeist = wireconst.CubicPoltergeist
	Binding     = wireconst.CubicBinding
	Aqua        = wireconst.CubicAqua
	Spark       = wireconst.CubicSpark
	Attract     = wireconst.CubicAttract
)

// SkillIDs returns the fixed skill ids a cubic of this type casts, in the
// order it rolls between them when more than one applies. Each skill's own
// level is resolved by the skill engine from the granting effect, not by
// this package.
func SkillIDs(id ID) []int {
	switch id {
	case Storm:
		return []int{4049}
	case Vampiric:
		return []int{4050}
	case Life:
		return []int{4051}
	case Viper:
		return []int{4052}
	case Poltergeist:
		return []int{4053, 4054, 4055}
	case Binding:
		return []int{4164}
	case Aqua:
		return []int{4165}
	case Spark:
		return []int{4166}
	case Attract:
		return []int{5115, 5116}
	default:
		return nil
	}
}
