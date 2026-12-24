package cast

import (
	"time"

	handlerskill "github.com/fatal10110/acis_golang/internal/gameserver/handler/skill"
	skilltarget "github.com/fatal10110/acis_golang/internal/gameserver/handler/target"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/attackable"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/event"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
)

// AIController bridges an AI intention-queue cast request to the same
// Controller state machine and ApplyEffects plumbing a live player cast
// drives, so the "ai" package's Attackable loop never needs to know about
// skill definitions, target handlers or resource costs itself. It satisfies
// the ai package's CastController interface structurally, without either
// package importing the other.
//
// It reports what its casts come to through its cast controller's sink:
//   - CastStarted, right after the cast's MagicSkillUse broadcast;
//   - CastFailed, for a playable's cast AttemptCast or CanCastPlayable
//     refuses, and for a cast stopped at its launch, or at its hit for lack
//     of the final MP or HP cost, ahead of that stop's CastAborted;
//   - SkillMessage, for each message of the skill it lands, as the skill's
//     handler raises it;
//   - SkillLanded, once the skill is done with its targets.
type AIController struct {
	controller  *Controller
	definitions Definitions
	effects     EffectHandlers
	// caster is the actor casting the skill, used both to start the cast
	// and as ApplyEffects' caster.
	caster AICaster
	// hitNeedsPresence drops the hit when the caster has left the world
	// since launch (see RequireHitPresence).
	hitNeedsPresence bool
}

// NewAIController returns the AI cast controller of caster, which casts the
// skills of definitions through controller and lands them through effects.
// Their messages go to controller's sink, whatever effects' own Sink. A nil
// controller is a wiring mistake and panics: every cast needs one.
func NewAIController(controller *Controller, caster AICaster, definitions Definitions, effects EffectHandlers) *AIController {
	if controller == nil {
		panic("cast: an AI controller without a cast controller")
	}
	a := &AIController{controller: controller, definitions: definitions, effects: effects, caster: caster}
	a.effects.Sink = func(message handlerskill.Message) { controller.emit(event.SkillMessage{Message: message}) }
	return a
}

// RequireHitPresence drops each hit whose caster has left the world since
// launch. It is for a caster whose every removal aborts the cast first, so
// the drop never fires where a removed caster would still land its skill.
// Call it before the first cast.
func (a *AIController) RequireHitPresence() { a.hitNeedsPresence = true }

// CastControl returns the cast controller a's casts run on, for whoever
// stops or breaks them.
func (a *AIController) CastControl() npc.CastControl { return a.controller }

// Disabled reports whether the actor cannot attempt a new cast right now:
// already mid-cast, or every skill disabled.
func (a *AIController) Disabled() bool {
	if a.controller.CastingNow() {
		return true
	}
	return a.controller.actor.AllSkillsDisabled()
}

func (a *AIController) CastingNow() bool {
	return a.controller.CastingNow()
}

// Stop aborts an in-flight AI cast.
func (a *AIController) Stop() {
	a.controller.Stop()
}

// Range returns ref's cast range, used to decide whether the actor must
// close distance on the target before attempting the cast.
func (a *AIController) Range(ref modelskill.Ref) int {
	def, ok := a.definition(ref)
	if !ok {
		return 0
	}
	return def.CastRange
}

// StopsMovement reports whether ref's cast animation is long enough that the
// actor should stop moving and face its target before the final cast
// attempt, against the hit-time threshold.
func (a *AIController) StopsMovement(ref modelskill.Ref) bool {
	def, ok := a.definition(ref)
	return ok && def.HitTime > 50
}

// SkillType returns ref's raw skillType tag.
func (a *AIController) SkillType(ref modelskill.Ref) modelskill.SkillType {
	def, ok := a.definition(ref)
	if !ok {
		return ""
	}
	return def.SkillType
}

// CanAttempt validates the lightweight pre-movement cast gate (reuse
// cooldown) for ref, before the actor commits to closing distance on
// target.
func (a *AIController) CanAttempt(target attackable.Combatant, ref modelskill.Ref) bool {
	if target == nil {
		return false
	}
	def, ok := a.definition(ref)
	if !ok {
		return false
	}
	return !a.controller.SkillOnCooldown(def)
}

// CanDesire runs the gates an AI cast request for ref passes before it is
// queued: the skill's reuse, then the MP and the HP its hit takes.
func (a *AIController) CanDesire(target attackable.Combatant, ref modelskill.Ref) bool {
	if !a.CanAttempt(target, ref) {
		return false
	}
	def, ok := a.definition(ref)
	if !ok {
		// A reload dropped ref after CanAttempt found it: it has no MP or
		// HP left to charge.
		return true
	}
	actor := a.controller.actor
	if mp := actor.MPCost(def); mp > 0 && mp > actor.MP() {
		return false
	}
	return def.HPConsume <= 0 || def.HPConsume <= actor.HP()
}

// SkillMP is the MP ref's data says its cast and its hit take together,
// before any consume-rate stat; 0 for an unknown skill.
func (a *AIController) SkillMP(ref modelskill.Ref) int {
	def, ok := a.definition(ref)
	if !ok {
		return 0
	}
	return def.MPConsume + def.MPInitialConsume
}

// CanCast validates the final HP/MP/mute/reuse/item gates immediately before
// the cast commits.
func (a *AIController) CanCast(target attackable.Combatant, ref modelskill.Ref) bool {
	if target == nil {
		return false
	}
	def, ok := a.definition(ref)
	if !ok {
		return false
	}
	castTarget, ok := any(target).(Target)
	if !ok {
		return false
	}
	return a.controller.CanCast(castTarget, def) == nil
}

// FinalTarget resolves the creature ref's target type aims at, given the
// commanded target (nil when there is none): the caster itself for its
// self-centered types, its owner for OWNER_PET, the commanded target for ONE.
// nil means the skill has no final target, and the request is dropped.
func (a *AIController) FinalTarget(target attackable.Combatant, ref modelskill.Ref) attackable.Combatant {
	def, ok := a.definition(ref)
	if !ok || a.caster == nil || a.effects.Targets == nil {
		return nil
	}
	handler, ok := a.effects.Targets.Handler(def.Target)
	if !ok {
		return nil
	}
	selected, _ := any(target).(skilltarget.Actor)
	final, _ := handler.FinalTarget(a.caster, selected, def).(attackable.Combatant)
	return final
}

// AttemptCast is CanAttempt for a playable caster's cast request: a skill
// still cooling down is reported as CastFailed.
func (a *AIController) AttemptCast(target attackable.Combatant, ref modelskill.Ref) bool {
	if a.CanAttempt(target, ref) {
		return true
	}
	if def, ok := a.definition(ref); ok && target != nil {
		a.fail(ErrSkillDisabled, def)
	}
	return false
}

// CanCastPlayable runs a playable caster's gates immediately before its cast
// commits, in the specified order: HP/MP and mute, line of sight to the
// target of a ranged skill, the skill's own conditions, the Olympiad skill
// ban and item cost (CanCastSighted), and last the target conditions judged
// with ctrl. The first failure is reported as CastFailed, with a *TargetError
// for a target condition.
func (a *AIController) CanCastPlayable(target attackable.Combatant, ref modelskill.Ref, ctrl bool) bool {
	if a.caster == nil || target == nil {
		return false
	}
	def, ok := a.definition(ref)
	if !ok {
		return false
	}
	castTarget, ok := any(target).(Target)
	if !ok {
		return false
	}
	if err := a.controller.CanCastSighted(a.caster, castTarget, def); err != nil {
		a.fail(err, def)
		return false
	}
	return a.meetsCastConditions(target, def, ctrl)
}

// fail reports a cast of def refused or stopped for err.
func (a *AIController) fail(err error, def *modelskill.Definition) {
	a.controller.emit(event.CastFailed{Skill: def, Reason: err})
}

// meetsCastConditions applies def's target-type conditions for a playable
// caster against target, the last check before a playable's cast commits.
// A failure is reported as CastFailed.
func (a *AIController) meetsCastConditions(target attackable.Combatant, def *modelskill.Definition, ctrl bool) bool {
	aimed, ok := any(target).(skilltarget.Actor)
	if !ok || a.caster == nil {
		return false
	}
	rejection := skilltarget.CastRejectionFor(def.Target, a.caster, aimed, def, ctrl)
	if rejection == skilltarget.CastRejectNone {
		return true
	}
	a.fail(&TargetError{Rejection: rejection}, def)
	return false
}

// MeetsHPMPDisabled reports whether the actor currently has the HP/MP and is
// not muted for ref against target.
func (a *AIController) MeetsHPMPDisabled(target attackable.Combatant, ref modelskill.Ref) bool {
	return a.meets(target, ref, a.controller.MeetsHPMPDisabled)
}

// MeetsHPMP reports whether the actor currently has the MP and HP ref's cast
// at target takes, whatever mutes it.
func (a *AIController) MeetsHPMP(target attackable.Combatant, ref modelskill.Ref) bool {
	return a.meets(target, ref, a.controller.MeetsHPMP)
}

// meets runs gate on ref's definition at target: false for no target, a
// skill the actor's table lacks, or a refusal.
func (a *AIController) meets(target attackable.Combatant, ref modelskill.Ref, gate func(Target, *modelskill.Definition) error) bool {
	if target == nil {
		return false
	}
	def, ok := a.definition(ref)
	if !ok {
		return false
	}
	castTarget, ok := any(target).(Target)
	if !ok {
		return false
	}
	return gate(castTarget, def) == nil
}

// AICaster is an AI-driven caster: the launch-revalidated creature plus the
// observer broadcasts of its cast, in the sequence player and AI casts
// share: MagicSkillUse broadcasts at cast start with the computed
// hitTime/reuseDelay, MagicSkillLaunched broadcasts at the launch timer —
// hitTime-400ms — with the full launch-resolved target list, and
// MagicSkillCanceled broadcasts whenever an in-flight cast aborts (only
// while a cast is in flight, for an NPC as for any creature). Casters without
// observers to notify report nil.
type AICaster interface {
	LaunchCaster
	BroadcastSkillUse(targetID int32, targetX, targetY, targetZ int, skillID, level int32, hitTime, reuseDelay int)
	BroadcastSkillLaunched(skillID, level int32, targetIDs []int32)
}

// Cast starts the cast against target and schedules its Launch, Hit and
// Finish phases, applying def's effects through Effects once the Hit phase
// consumes its final resource cost.
func (a *AIController) Cast(target attackable.Combatant, ref modelskill.Ref) {
	a.cast(target, ref, a.startChecked)
}

// CastUnchecked is Cast past every gate the cast's start runs (see
// Controller.StartUnchecked): a cast already in flight is replaced by it.
// A skill the actor's table lacks starts nothing.
func (a *AIController) CastUnchecked(target attackable.Combatant, ref modelskill.Ref) {
	a.cast(target, ref, a.startUnchecked)
}

func (a *AIController) startChecked(target Target, def *modelskill.Definition) (Plan, error) {
	return a.controller.Start(a.controller.Now(), target, def)
}

func (a *AIController) startUnchecked(target Target, def *modelskill.Definition) (Plan, error) {
	return a.controller.StartUnchecked(a.controller.Now(), target, def)
}

// cast starts ref's cast at target through start and schedules its phases.
func (a *AIController) cast(target attackable.Combatant, ref modelskill.Ref, start func(Target, *modelskill.Definition) (Plan, error)) {
	if target == nil {
		return
	}
	def, ok := a.definition(ref)
	if !ok {
		return
	}
	castTarget := Target(target)

	plan, err := start(castTarget, def)
	if err != nil {
		return
	}

	// MagicSkillUse broadcasts the instant the cast starts, before the
	// launch timer is even scheduled.
	tx, ty, tz := castTarget.Position()
	a.caster.BroadcastSkillUse(castTarget.ObjectID(), tx, ty, tz, int32(def.ID), int32(def.Level),
		int(plan.HitTime/time.Millisecond), int(plan.ReuseDelay/time.Millisecond))
	a.controller.emit(event.CastStarted{Skill: def})

	// launchTargets is resolved once, in the Launch hook, and reused
	// unchanged by Hit: the launch assigns the target list once and the
	// hit timer's skill call reads it again rather than re-deriving it.
	// That keeps the MagicSkillLaunched broadcast and the
	// effect-affected set as one snapshot instead of two independent
	// resolutions 400ms apart.
	var launchTargets []skilltarget.Actor
	// launchRan is true once the launch's target handler ran, even when it
	// found no target: such a cast still runs its skill handler, with no
	// targets.
	var launchRan bool

	a.controller.Schedule(plan, Hooks{
		Launch: func() bool {
			if reason := RevalidateLaunch(a.caster, castTarget, def); reason != LaunchAbortNone {
				if reason != LaunchAbortTargetLost {
					a.fail(&LaunchError{Reason: reason}, def)
				}
				return false
			}
			launchTargets, launchRan = resolveLaunchTargets(a.effects, a.caster, castTarget, *def)
			a.controller.SetLaunchTargets(len(launchTargets))
			var first attackable.Combatant
			if len(launchTargets) > 0 {
				first, _ = launchTargets[0].(attackable.Combatant)
			}
			a.controller.setLaunchFirst(first)
			// The target list is recomputed at the launch timer and that
			// full set is broadcast; when resolution finds no affected
			// targets, the empty list is broadcast as-is
			// (no skip, no synthesized fallback target) — the wire
			// builder already writes that form (0,0) unconditionally.
			targetIDs := make([]int32, len(launchTargets))
			for i, t := range launchTargets {
				targetIDs[i] = t.ObjectID()
			}
			a.caster.BroadcastSkillLaunched(int32(def.ID), int32(def.Level), targetIDs)
			return true
		},
		Hit: func() {
			// FUSION is dispatched to the fusion cast path only for player
			// casters; for any other creature that path is an empty stub —
			// non-player creatures cannot use FUSION or SIGNETS. AIController
			// drives every non-player-initiated cast, so it must skip
			// FUSION here rather than let it reach fusionHandler, which
			// has no caster-type gate of its own.
			if def.SkillType == modelskill.SkillTypeFusion || !launchRan {
				return
			}
			// Off the grid, an object knows nothing, itself included.
			if a.hitNeedsPresence && !a.caster.Knows(a.caster) {
				return
			}
			ApplyResolvedEffectsResult(a.effects, a.caster, launchTargets, *def)
			a.controller.emit(event.SkillLanded{})
		},
		Failed: func(err error) { a.fail(err, def) },
	})
}

func (a *AIController) definition(ref modelskill.Ref) (*modelskill.Definition, bool) {
	if a.definitions == nil {
		return nil, false
	}
	return a.definitions.Definition(ref)
}
