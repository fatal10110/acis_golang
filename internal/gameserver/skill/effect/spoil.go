package effect

import (
	"github.com/fatal10110/acis_golang/shared/model/item"
	"github.com/fatal10110/acis_golang/shared/skill/formulas"
)

// SpoilRollBound is the upper bound of the uniform draw a spoil's magic-resist
// roll compares against.
const SpoilRollBound = 10000

// SpoilTarget is what a spoil marks.
type SpoilTarget interface {
	Level() int
	Dead() bool
	SpoilPool() *item.SpoilPool
	MarkSpoil(spoilerID int32) (alive, marked bool)
}

// SpoilOutcome is how one spoil attempt ended. What each outcome tells the
// spoiler is the caller's: a spoil skill reports a resist, a spoil effect says
// nothing about one.
type SpoilOutcome int

const (
	// SpoilRefused takes no roll or no mark: the target is dead or cannot be
	// spoiled.
	SpoilRefused SpoilOutcome = iota
	// SpoilAlready is a target spoiled before this attempt could mark it.
	SpoilAlready
	// SpoilResisted is a failed magic-resist roll.
	SpoilResisted
	// SpoilMarked is a target now spoiled by this spoiler.
	SpoilMarked
)

// Spoiler is the attempt's attacker side.
type Spoiler struct {
	ObjectID int32
	Level    int
	// GradePenalty is set while the spoiler's weapon grade is too low.
	GradePenalty bool
}

// Spoil rolls a magic-resist check for a skill of magicLevel and levelDepend
// against a live, unspoiled target and marks it spoiled by spoiler on success.
// roll is drawn only when the target can still be spoiled.
func Spoil(target SpoilTarget, spoiler Spoiler, magicLevel, levelDepend int, roll func(int) int) SpoilOutcome {
	if target.Dead() {
		return SpoilRefused
	}
	pool := target.SpoilPool()
	if pool == nil {
		return SpoilRefused
	}
	if pool.IsSpoiled() {
		return SpoilAlready
	}

	rate := formulas.MagicSuccessRate(target.Level(), spoiler.Level, magicLevel, levelDepend, spoiler.GradePenalty)
	if !formulas.MagicSucceeds(rate, roll(SpoilRollBound)) {
		return SpoilResisted
	}
	// The target can die, or another spoiler can mark it, after the checks
	// above. A corpse takes no mark and no message (#5086); losing the mark
	// race reads as already spoiled.
	switch alive, marked := target.MarkSpoil(spoiler.ObjectID); {
	case !alive:
		return SpoilRefused
	case !marked:
		return SpoilAlready
	}
	return SpoilMarked
}
