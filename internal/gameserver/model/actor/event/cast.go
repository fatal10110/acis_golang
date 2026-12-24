package event

import modelskill "github.com/fatal10110/acis_golang/shared/model/skill"

// The outcomes of a cast an AI drives, a summon's or an NPC's. A player's
// own cast reports none of them.

// CastStarted reports a cast of Skill just shown to its observers.
type CastStarted struct{ Skill *modelskill.Definition }

// CastFailed reports a cast of Skill refused before it started, or stopped
// at its launch or its hit. Reason is the cast package's error naming the
// gate that failed; a stopped cast reports it ahead of its CastAborted. A
// launch that merely lost its target reports nothing.
type CastFailed struct {
	Skill  *modelskill.Definition
	Reason error
}

// SkillMessage carries one message of the skill the actor is landing, the
// moment its handler raises it, so the message keeps its place among the
// events the hit itself raises. Message is a handler/skill Message, a
// package this one cannot name without a cycle.
type SkillMessage struct{ Message any }

// SkillLanded reports the actor's skill done with its targets, after its
// last SkillMessage, whether or not any handler took it.
type SkillLanded struct{}

func (CastStarted) event()  {}
func (CastFailed) event()   {}
func (SkillMessage) event() {}
func (SkillLanded) event()  {}
