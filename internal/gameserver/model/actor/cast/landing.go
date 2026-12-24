package cast

import (
	skilltarget "github.com/fatal10110/acis_golang/internal/gameserver/handler/target"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/attackable"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
)

// LandingCaster is a caster whose skill launch the players around it see.
type LandingCaster interface {
	LaunchCaster
	BroadcastSkillLaunched(skillID, level int32, targetIDs []int32)
}

// Landing is the launch and the hit of one started cast, a player's skill, an
// item's or an AI's alike (ScheduleLanding).
type Landing struct {
	Caster  LandingCaster
	Target  Target
	Skill   *modelskill.Definition
	Effects EffectHandlers
	// Item is the item the cast was made with, handed to the skill's
	// handler; nil for none.
	Item any
	// NeedsPresence drops a hit whose caster has left the world since the
	// launch.
	NeedsPresence bool

	// Refused hears why the launch recheck stopped the cast, a lost target
	// included, ahead of that stop.
	Refused func(LaunchAbortReason)
	// Landed runs once the skill is done with its targets, with what its
	// handler left to report. A dropped hit does not reach it.
	Landed func(EffectResult)
	// Failed hears why the hit could not be paid, ahead of the cast's stop.
	Failed func(error)
}

// ScheduleLanding advances an already-started cast through plan's timers
// (Schedule), landing l:
//
//   - at the launch, the mid-cast recheck of the target, then the one
//     resolution of the skill's affected set, broadcast in
//     MagicSkillLaunched even when it is empty;
//   - at the hit, once Hit has taken the final costs, the skill's effects on
//     that same set, never resolved again: a creature that died or moved
//     since is left to each skill handler's own per-target checks. A
//     player's hit first republishes the status of every summon in the set.
//
// A target type with no registered handler launches at nobody and lands
// nothing. A FUSION skill lands nothing either unless its caster is a
// player: no other creature can channel one.
func (c *Controller) ScheduleLanding(plan Plan, l Landing) {
	var affected []skilltarget.Actor
	// resolved is true once the skill's target handler ran, even when it
	// found no target: such a cast still runs its skill handler, with no
	// targets.
	var resolved bool
	c.Schedule(plan, Hooks{
		Launch: func() bool {
			if reason := RevalidateLaunch(l.Caster, l.Target, l.Skill); reason != LaunchAbortNone {
				if l.Refused != nil {
					l.Refused(reason)
				}
				return false
			}
			affected, resolved = c.launch(l)
			return true
		},
		Hit: func() {
			if resolved {
				c.land(l, affected)
			}
		},
		Failed: l.Failed,
	})
}

// launch resolves l's affected set, records it for the end of the cast and
// broadcasts it. ok is false when l's target type has no handler to resolve
// it with.
func (c *Controller) launch(l Landing) (affected []skilltarget.Actor, ok bool) {
	affected, ok = resolveLaunchTargets(l.Effects, l.Caster, l.Target, l.Skill)
	c.SetLaunchTargets(len(affected))
	// CastFinished names the first creature of an AI's launch. A player's
	// cast names none: its follow-up attack goes to the cast's own target.
	if c.player == nil {
		var first attackable.Combatant
		if len(affected) > 0 {
			first, _ = affected[0].(attackable.Combatant)
		}
		c.setLaunchFirst(first)
	}
	targetIDs := make([]int32, len(affected))
	for i, t := range affected {
		targetIDs[i] = t.ObjectID()
	}
	l.Caster.BroadcastSkillLaunched(int32(l.Skill.ID), int32(l.Skill.Level), targetIDs)
	return affected, ok
}

// land applies l's skill to affected, the set its launch resolved.
func (c *Controller) land(l Landing, affected []skilltarget.Actor) {
	if c.player == nil && l.Skill.SkillType == modelskill.SkillTypeFusion {
		return
	}
	// Off the grid, an object knows nothing, itself included.
	if l.NeedsPresence && !l.Caster.Knows(l.Caster) {
		return
	}
	if c.player != nil {
		refreshSummonTargets(affected)
	}
	result := ApplyResolvedItemEffectsResult(l.Effects, l.Caster, affected, *l.Skill, l.Item)
	if l.Landed != nil {
		l.Landed(result)
	}
}
