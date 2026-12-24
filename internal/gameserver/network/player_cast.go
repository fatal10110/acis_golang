package network

import (
	"errors"
	"time"

	skillhandler "github.com/fatal10110/acis_golang/internal/gameserver/handler/skill"
	skilltarget "github.com/fatal10110/acis_golang/internal/gameserver/handler/target"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/attackable"
	actorcast "github.com/fatal10110/acis_golang/internal/gameserver/model/actor/cast"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
	"github.com/fatal10110/acis_golang/shared/network/clientpackets"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// startMagicSkill starts a skill request that is past its request gates and
// its walk to the target, and answers a refusal.
func (l *GameClientLink) startMagicSkill(live *livePlayer, req clientpackets.RequestMagicSkillUse, def *modelskill.Definition, known bool, selected world.Tracked) {
	var afterCanCast func() error
	switch {
	case known && def.Target == modelskill.TargetGround:
		afterCanCast = l.groundCastAfterCanCast(live, def)
	case known && def.SkillType == modelskill.SkillTypeTakeCastle:
		afterCanCast = l.takeCastleAfterCanCast(live, *def, l.magicSkillFinalTarget(live, def, selected))
	case known && def.SkillType == modelskill.SkillTypeSiegeFlag:
		afterCanCast = l.siegeFlagAfterCanCast(live)
	case known:
		afterCanCast = l.siegeCastAfterCanCast(live, *def, func() skilltarget.Actor { return l.magicSkillFinalTarget(live, def, selected) })
	}
	controller := l.castController(live)
	started, err := actorcast.StartPlayerSkill(actorcast.PlayerSkillRequest{
		Controller:  controller,
		Caster:      live.Character,
		Selected:    selected,
		SkillID:     int(req.SkillID),
		Definitions: l.skills,
		Ctrl:        req.CtrlPressed,
		Shift:       req.ShiftPressed,
		Hooks: actorcast.StartHooks{
			ResolveTarget: l.resolveMagicSkillTarget,
			StopMovement:  l.stopMovementForCast(live),
			AfterCanCast:  afterCanCast,
		},
	})
	if err != nil {
		if errors.Is(err, errGroundCastRejected) || errors.Is(err, errTakeCastleRefused) || errors.Is(err, errSiegeFlagRefused) || errors.Is(err, errSiegeCastRefused) {
			return
		}
		refuseCastStart(live, started, err, req.ShiftPressed)
		return
	}

	landing := l.playerLanding(live, started, nil)
	switch started.Definition.SkillType {
	case modelskill.SkillTypeFusion:
		l.startFusionCast(live, controller, started)
	case modelskill.SkillTypeSignetCastTime:
		l.startSignetCast(live, controller, started, landing)
	default:
		l.broadcastCastUse(live, started)
		sendUseS1(live, started.Definition)
		sendCastGauge(live, started)
		controller.ScheduleLanding(started.Plan, landing)
	}
}

// refuseCastStart answers a player's cast, its own or an item's, that its
// start refused with err. shift is the request's modifier, which the attack
// a refused nextActionAttack skill hands on to keeps.
func refuseCastStart(live *livePlayer, started actorcast.StartedSkill, err error, shift bool) {
	// A nextActionAttack skill refused at its cost and condition checks
	// still hands on to the attack, after the refusal's own packets.
	if started.CanCastFailure {
		defer live.attackAfterCast(started.Definition, castCombatant(started.Target), shift, false)
	}
	// A player's cast that fails its cost or target conditions after the
	// hit-time stop answers with its reason alone: no ActionFailed, no
	// heading toward the target and no MoveToPawn (those belong to the pet
	// and NPC cast paths). A locked door is refused with no packet at all:
	// the target check returns silently.
	if started.CanCastFailure && magicCastFailureReasonOnly(err) {
		sendMagicCastFailureReason(live, started.Definition, err)
		return
	}
	if errors.Is(err, actorcast.ErrInvalidTarget) && started.Rejection != skilltarget.CastRejectNone {
		sendTargetCastRejection(live, started.Rejection, started.Definition)
		return
	}
	if errors.Is(err, actorcast.ErrInvalidTarget) && started.Target == nil {
		// No final target: the request is dropped with ActionFailed alone.
		sendMagicActionFailed(live)
		return
	}
	sendMagicCastFailure(live, started.Definition, err)
}

// castCombatant is a cast's final target as the creature a follow-up attack
// hits, nil when it is neither a creature nor a door.
func castCombatant(target actorcast.Target) attackable.Combatant {
	combatant, _ := hitTarget(target)
	return combatant
}

// broadcastCastUse sends a player's cast-start MagicSkillUse to everyone
// watching.
func (l *GameClientLink) broadcastCastUse(live *livePlayer, started actorcast.StartedSkill) {
	def, plan := started.Definition, started.Plan
	casterObject := skillCastObject(live)
	targetObject := skillCastObject(started.Target)
	l.broadcastLiveFrame(live, func() wire.Frame {
		return serverpackets.FrameMagicSkillUse(
			casterObject,
			targetObject,
			int32(def.ID),
			int32(def.Level),
			millis(plan.HitTime),
			millis(plan.ReuseDelay),
			false,
		)
	})
}

// sendUseS1 names the skill to its caster, right after its MagicSkillUse.
// A cast an item carries sends none.
func sendUseS1(live *livePlayer, def *modelskill.Definition) {
	live.SendFrame(serverpackets.FrameSystemMessageSkillName(serverpackets.SystemMessageUseS1, int32(def.ID), int32(def.Level)))
}

// sendCastGauge sends the caster an ordinary cast's gauge, when the cast is
// long enough to have one, then what its start took of the skill's own
// consume item.
func sendCastGauge(live *livePlayer, started actorcast.StartedSkill) {
	if gauge := started.Plan.GaugeDuration; gauge > 0 {
		live.SendFrame(serverpackets.FrameSetupGauge(serverpackets.GaugeBlue, millis(gauge), millis(gauge)))
	}
	sendSkillItemCharge(live, started.Definition, started.Plan.ItemCharge)
}

// sendFusionGauge sends the caster a fusion-timeline cast's gauge, whatever
// its hit time: such a cast has no short-cast cutoff.
func sendFusionGauge(live *livePlayer, plan actorcast.Plan) {
	live.SendFrame(serverpackets.FrameSetupGauge(serverpackets.GaugeBlue, millis(plan.HitTime), millis(plan.HitTime)))
}

// playerLanding is what live's cast lands and what the client hears of it.
// item is the item the cast was made with, nil for none. The final MP and HP
// costs send their own statuses, and every change the effects make to the
// caster's vitals reports its own status where it happens, so the hit sends
// none of its own. A PK kill the hit made, and the flag the skill raised
// after it, settle before anything else the hit sends.
func (l *GameClientLink) playerLanding(live *livePlayer, started actorcast.StartedSkill, item any) actorcast.Landing {
	effects := l.castEffects()
	effects.Sink = l.playerMessageSink(live, nil)
	return actorcast.Landing{
		Caster:  live,
		Target:  started.Target,
		Skill:   started.Definition,
		Effects: effects,
		Item:    item,
		Refused: func(reason actorcast.LaunchAbortReason) { sendLaunchAbort(live, reason) },
		Landed: func(result actorcast.EffectResult) {
			l.settlePvPChanges(live)
			l.showAddedCubics(live, result)
		},
		Failed: func(err error) {
			// Each cost the hit already paid sent its own status, so the
			// reason is all that is left before the abort frames.
			sendMagicCastFailureReason(live, started.Definition, err)
		},
	}
}

// startFusionCast lands a FUSION skill's force effect on its target when the
// channel opens, before the caster's MagicSkillUse, USE_S1 and gauge go out.
func (l *GameClientLink) startFusionCast(live *livePlayer, controller *actorcast.Controller, started actorcast.StartedSkill) {
	def, target := started.Definition, started.Target
	live.setFusionTarget(target.ObjectID())
	finishFusion := func() {
		// Only a creature carries the triggered fusion effect to decrease.
		if effected, ok := target.(attackable.Combatant); ok {
			skillhandler.DecreaseFusion(l.skills, live, effected, *def)
		}
		live.clearFusionTarget(target.ObjectID())
	}
	// The force lands on the target the cast committed to, its conditions
	// not judged again.
	if effected, ok := target.(attackable.Combatant); ok {
		skillhandler.StartFusion(l.skills, live, effected, *def)
	}

	l.broadcastCastUse(live, started)
	sendUseS1(live, def)
	sendFusionGauge(live, started.Plan)
	if !controller.ScheduleFusion(started.Plan, time.Second, func() bool {
		return actorcast.FusionChannelValid(live.Character, target, def.CastRange)
	}, finishFusion) {
		finishFusion()
	}
}

// startSignetCast runs a SIGNET_CASTTIME cast on the fusion-cast timeline:
// its effect lands on the target when the cast starts, ahead of the
// caster's MagicSkillUse, USE_S1 and gauge. The launch broadcasts
// MagicSkillLaunched with no mid-cast revalidation, then the controller
// charges shots and the final MP, and the cast ends with no cool phase
// (Controller.ScheduleSignetCast).
func (l *GameClientLink) startSignetCast(live *livePlayer, controller *actorcast.Controller, started actorcast.StartedSkill, landing actorcast.Landing) {
	if resolved, ok := started.Target.(skilltarget.Actor); ok {
		landing.Landed(actorcast.ApplyResolvedEffectsResult(landing.Effects, live, []skilltarget.Actor{resolved}, *started.Definition))
	}

	l.broadcastCastUse(live, started)
	sendUseS1(live, started.Definition)
	sendFusionGauge(live, started.Plan)
	controller.ScheduleSignetCast(started.Plan, landing)
}

// sendLaunchAbort sends the distinct system message for a launch-phase
// mid-cast revalidation failure. A lost target sends nothing.
func sendLaunchAbort(live *livePlayer, reason actorcast.LaunchAbortReason) {
	if live == nil {
		return
	}
	switch reason {
	case actorcast.LaunchAbortTooFar:
		live.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageDistTooFarCastingStopped))
	case actorcast.LaunchAbortNoLineOfSight:
		live.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageCantSeeTarget))
	case actorcast.LaunchAbortCasterPeaceZone:
		live.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageCantAtkPeacezone))
	case actorcast.LaunchAbortTargetPeaceZone:
		live.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageTargetInPeacezone))
	}
}
