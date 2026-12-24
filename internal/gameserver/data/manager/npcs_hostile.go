package manager

import (
	"sync/atomic"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/ai"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/attack"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/attackable"
	actorcast "github.com/fatal10110/acis_golang/internal/gameserver/model/actor/cast"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/creature"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/event"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/move"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/zone"
	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
	"github.com/fatal10110/acis_golang/internal/gameserver/skill/effect"
	"github.com/fatal10110/acis_golang/internal/gameserver/task"
	"github.com/fatal10110/acis_golang/shared/model/location"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
	"github.com/rs/zerolog"
)

type locatedRef struct{ move.Actor }

type homePathRecoveryActor interface {
	GeoPathFailCount() int
	ResetGeoPathFailCount()
	AddGeoPathFailCount()
	TeleportTo(location.Location)
}

func (r *locatedRef) GeoPathFailCount() int {
	if a, ok := r.Actor.(homePathRecoveryActor); ok {
		return a.GeoPathFailCount()
	}
	return 0
}

func (r *locatedRef) ResetGeoPathFailCount() {
	if a, ok := r.Actor.(homePathRecoveryActor); ok {
		a.ResetGeoPathFailCount()
	}
}

func (r *locatedRef) AddGeoPathFailCount() {
	if a, ok := r.Actor.(homePathRecoveryActor); ok {
		a.AddGeoPathFailCount()
	}
}

func (r *locatedRef) TeleportTo(target location.Location) {
	if a, ok := r.Actor.(homePathRecoveryActor); ok {
		a.TeleportTo(target)
	}
}

func (r *locatedRef) OffensiveFollowLead() bool {
	actor, ok := r.Actor.(*npc.Hostile)
	return ok && actor.OffensiveFollowLead()
}

// IntentionMovesToTarget forwards the NPC's current intention's
// move-to-target flag; an unwired ref may always close in.
func (r *locatedRef) IntentionMovesToTarget() bool {
	actor, ok := r.Actor.(*npc.Hostile)
	return !ok || actor.IntentionMovesToTarget()
}

// CanSee forwards the NPC's line of sight; an unwired ref sees everything.
func (r *locatedRef) CanSee(target attackable.Combatant) bool {
	actor, ok := r.Actor.(*npc.Hostile)
	return !ok || actor.CanSee(target)
}

// Knows forwards the NPC's known list, which ends a chase walk whose target
// left it; an unwired ref knows everything.
func (r *locatedRef) Knows(target attackable.Combatant) bool {
	actor, ok := r.Actor.(*npc.Hostile)
	return !ok || actor.Knows(target)
}

// hostileActor is what creatureActorRef forwards. The ref is the attacker the
// creatures this NPC hits hold on to, so next to what the attack controller
// reads it carries the NPC's reactions to an offensive skill cast back at it.
type hostileActor interface {
	attack.CreatureActor
	RecordAttacker(attacker attackable.Combatant)
	NotifyAttacked(attacker attackable.Combatant)
	SkillAttacked(caster attackable.Combatant, skill modelskill.Definition)
}

type (
	creatureActorRef struct{ hostileActor }
	statOwnerRef     struct{ effect.StatOwner }
)

// walkerActorRef adapts a live Hostile plus its movement controller to
// task.WalkerActor. Hostile's own promoted Position() returns (x, y, z int)
// for its other controllers, not WalkerActor's location.Location shape, so
// this narrows/adapts the mismatched methods the same way locatedRef and
// creatureActorRef adapt Hostile for its move/attack controllers; every
// other WalkerActor method (ObjectID, GeoPathFailCount, SayNPCString, ...)
// promotes straight through from the embedded Hostile.
type walkerActorRef struct {
	*npc.Hostile
	moveCtl *move.Controller

	// routeMove records whether the move currently in flight (or the one
	// that just completed) was issued by the walker task itself, so the
	// shared arrived hook (see newLiveHostile) can tell an actual route
	// arrival from any other arrival on the same Hostile — offensive-follow
	// chase and MoveHome leash-return use the same underlying
	// move.Controller and fire the identical hook. Set true here, cleared
	// by routeAwareMoveController whenever AI starts a non-route move.
	// Arrival only continues route-node logic when the current AI intention
	// is MOVE_ROUTE.
	routeMove *atomic.Bool
}

func (r *walkerActorRef) Position() location.Location {
	x, y, z := r.Hostile.Position()
	return location.Location{X: x, Y: y, Z: z}
}

func (r *walkerActorRef) Moving() bool {
	return r.Hostile.Move().Moving()
}

func (r *walkerActorRef) MoveToLocation(target location.Location) (event.Move, error) {
	r.routeMove.Store(true)
	return r.moveCtl.MoveToLocationEvent(target)
}

func (r *walkerActorRef) TeleportTo(target location.Location) {
	r.Hostile.TeleportTo(target)
}

// routeAwareMoveController wraps a Hostile's ai.AttackableMoveController so
// that any AI-initiated movement other than route walking (offensive-follow
// chase, leash return-home, random walk, escort and pick-up moves) clears routeMove before it starts — otherwise the
// arrived hook would treat that move's completion as a route arrival too,
// since it fires through the same move.Controller and task.Walker.Arrived
// has no intention of its own to check.
type routeAwareMoveController struct {
	ai.AttackableMoveController
	routeMove *atomic.Bool
}

func (r routeAwareMoveController) MaybeStartOffensiveFollow(target attackable.Combatant, attackRange int) (bool, error) {
	r.routeMove.Store(false)
	return r.AttackableMoveController.MaybeStartOffensiveFollow(target, attackRange)
}

func (r routeAwareMoveController) MoveHome(home location.Location) error {
	r.routeMove.Store(false)
	return r.AttackableMoveController.MoveHome(home)
}

func (r routeAwareMoveController) MoveToLocation(dest location.Location) (bool, error) {
	r.routeMove.Store(false)
	return r.AttackableMoveController.MoveToLocation(dest)
}

func (r routeAwareMoveController) MoveStraightToLocation(dest location.Location) (bool, error) {
	r.routeMove.Store(false)
	return r.AttackableMoveController.MoveStraightToLocation(dest)
}

func (r routeAwareMoveController) CanMoveTo(target location.Location) bool {
	g, ok := r.AttackableMoveController.(*move.Controller)
	return !ok || g.CanMoveTo(target)
}

// hostileWiring is every adapter newLiveHostile wires one live Hostile
// with, in a single allocation: each controller holds a pointer into it.
// It is also the NPC's ai.CombatParts: castDefs and castEffects, shared by
// every NPC, build its cast controller.
type hostileWiring struct {
	control     hostileControl
	stat        statOwnerRef
	located     locatedRef
	actor       creatureActorRef
	walker      walkerActorRef
	moveCtl     routeAwareMoveController
	route       hostileRoute
	routeMove   atomic.Bool
	castDefs    actorcast.Definitions
	castEffects *actorcast.EffectHandlers
}

// NewAttack builds the NPC's attack controller on its own queue.
func (w *hostileWiring) NewAttack() ai.AttackController {
	return attack.New(&w.actor, &w.control, w.control.hostile.Queue())
}

// NewCast builds the NPC's AI cast controller on its own queue, nil when
// no skill data is loaded (a harness that loads none): the AI loop then
// casts nothing, as for an actor with no skills.
func (w *hostileWiring) NewCast() ai.CastController {
	if w.castDefs == nil {
		return nil
	}
	hostile := w.control.hostile
	castController := actorcast.NewController(actorcast.HostileActor{Hostile: hostile}, &w.control, hostile.Queue())
	// A delete closes the NPC's queue without stopping its cast.
	castController.OutliveQueueClose()
	return &hostileCast{AIController: actorcast.AIController{
		Controller:  castController,
		Definitions: w.castDefs,
		Effects:     *w.castEffects,
		Caster:      hostile,
		// A packet sent to a non-Player, non-Summon-owner caster goes
		// nowhere, so caster-addressed messages (ATTACK_FAILED,
		// MISSED_TARGET, ...) still have no forward target here. But
		// target-addressed messages (MagicResist, ManaDrain) are delivered
		// by ID lookup against the real target independent of caster type,
		// so OnHitResult is wired to the boot-provided delivery hook (issue
		// #2350) rather than left unset.
		OnHitResult: w.castEffects.OnHitResult,
	}}
}

// hostileCast is a hostile NPC's AI cast controller, holding the live cast
// controller its damage and crowd control stop or break.
type hostileCast struct {
	actorcast.AIController
}

// CastControl returns the live cast controller.
func (c *hostileCast) CastControl() npc.CastControl { return c.Controller }

// newLiveHostile builds a live Hostile for inst, wiring a real movement
// controller (over the Hostile's lifetime movement state), resolving their
// mutual construction-order dependency on the finished Hostile via
// locatedRef/creatureActorRef/statOwnerRef. Its attack and cast
// controllers and its effect list (built with effectOpts) are built the
// first time it needs each. log, castDefs, castEffects and effectOpts are
// shared by every NPC.
func newLiveHostile(inst *npc.Instance, speed float64, geo move.Geo, positions *task.PositionUpdates, log *zerolog.Logger, castDefs actorcast.Definitions, castEffects *actorcast.EffectHandlers, walker *task.Walker, maxGeoPathFailCount int, zones *zone.Index, effectOpts []effect.Option, queue *sim.Queue) (*npc.Hostile, *walkerActorRef, error) {
	w := &hostileWiring{castDefs: castDefs, castEffects: castEffects}
	control := &w.control
	control.walker, control.log, control.chance = walker, log, castEffects.Chance
	statRef := &w.stat
	var moveOpts []move.Option
	if zones != nil {
		// The NPC swims while its water zones hold it, not wherever the
		// water query finds it.
		moveOpts = []move.Option{move.WithWaterSurface(waterSurface(zones)), move.WithCreatureZoneSwim()}
	}
	live, err := creature.NewLive(inst.Home, speed, geo, statRef, creature.WithEffects(effectOpts...), creature.WithMovement(moveOpts...))
	if err != nil {
		return nil, nil, err
	}
	live.SetQueue(queue)

	locRef := &w.located
	moveCtl, err := move.NewController(live.Move(), locRef, control, positions)
	if err != nil {
		return nil, nil, err
	}
	moveCtl.SetLogger(log)

	actorRef := &w.actor
	routeMove := &w.routeMove
	w.moveCtl = routeAwareMoveController{AttackableMoveController: moveCtl, routeMove: routeMove}
	hostile, err := npc.NewHostileWithParts(inst, live, &w.moveCtl, w, castDefs)
	if err != nil {
		return nil, nil, err
	}
	hostile.SetMaxGeoPathFailCount(maxGeoPathFailCount)
	if zones != nil {
		hostile.SetWaterZone(func(at location.Location) bool {
			_, ok := zone.FindAt[*zone.Water](zones, at.X, at.Y, at.Z)
			return ok
		})
	}
	hostile.SetZones(zones)

	locRef.Actor = hostile
	actorRef.hostileActor = hostile
	statRef.StatOwner = hostile

	walkerRef := &w.walker
	walkerRef.Hostile, walkerRef.moveCtl, walkerRef.routeMove = hostile, moveCtl, routeMove
	if walker != nil {
		w.route = hostileRoute{walker: walker, ref: walkerRef, log: log}
		hostile.AI().SetRoute(&w.route)
	}
	hostile.AI().SetLogger(log)

	control.hostile, control.move, control.walkerRef, control.routeMove = hostile, moveCtl, walkerRef, routeMove
	return hostile, walkerRef, nil
}

// hostileControl reacts to a live hostile NPC's controller events: it
// re-evaluates the AI loop as soon as a swing or its hit animation
// finishes, or a cast ends, rather than waiting for the next fixed AI tick,
// and closes an aborted AI cast with its cancel animation. An arrival,
// blocked or not, only settles the arrival state: the next intention step,
// such as the swing at the end of a chase leg, waits for the next RunAI or
// task.AITick.
// newLiveHostile fills it before the NPC is published.
type hostileControl struct {
	hostile   *npc.Hostile
	move      *move.Controller
	walker    *task.Walker
	walkerRef *walkerActorRef
	routeMove *atomic.Bool
	log       *zerolog.Logger
	// chance runs the chance procs of the NPC's landed hits.
	chance *actorcast.ChanceProcs
}

// Emit maps one controller event to the NPC's AI and broadcasts.
func (c *hostileControl) Emit(ev event.Event) {
	switch e := ev.(type) {
	case event.HitLanded:
		c.chance.AttackHit(c.hostile, e)
	case event.AttackStanceRequested:
		c.hostile.EnterAttackStance()
	case event.Arrived:
		// CreatureMove tracks position for its own timing only; push the
		// arrived position into the world-grid presence range checks
		// actually read, or the next AI pass runs against a stale position.
		c.hostile.SyncPosition(c.move.Position())
		// A move's end revalidates the zones at once.
		c.hostile.SettleZones()
		// The AI settles the arrival before any route step: it drops the
		// arrival desire, faces the spawn heading on the spawn point and
		// raises the out-of-territory point.
		c.hostile.AI().Arrived()
		// Only an arrival the walker task itself just moved toward counts as
		// a route arrival — offensive-follow chase and MoveHome arrive the
		// same way and must not advance/reissue the patrol route. It is read
		// after the AI's arrival, whose hook may have started another move.
		if c.walker != nil && c.routeMove.Load() {
			if err := c.walker.Arrived(c.walkerRef); err != nil && !task.TraceRefusedWalk(c.log, c.hostile.ObjectID(), "route arrived", err) {
				c.log.Warn().Err(err).Msg("task: walker arrived")
			}
		}
	case event.MoveBlocked:
		c.move.BroadcastBlockedCorrection()
		c.hostile.AI().ArrivedBlocked()
	case event.MoveDebugStart, event.MoveDebugStep, event.PathDebug:
		c.hostile.BroadcastMoveDebug(ev)
	case event.AttackEnded:
		c.hostile.AttackEnded(e.Target)
	case event.AttackFinished:
		// A swing finishing re-runs desire selection, then continues an
		// out-of-control NPC's current intention; a bow's reuse ending only
		// continues the current intention.
		if e.BowReuse {
			c.think()
			return
		}
		if err := c.hostile.AttackFinished(); err != nil {
			move.TraceError(c.log, c.hostile.ObjectID(), "attack finished", err)
		}
	case event.AttackRethink:
		c.runAI()
	case event.CastFinished:
		if err := c.hostile.CastFinished(e); err != nil {
			move.TraceError(c.log, c.hostile.ObjectID(), "cast finished", err)
		}
	case event.CastAborted:
		// Every AI cast abort path (Launch revalidation failure,
		// insufficient MP/HP at Hit, a damage-break interrupt) routes
		// through Controller.Stop/Interrupt, which reports an abort only when
		// a cast was actually in flight — MagicSkillCanceled is broadcast
		// only behind that same casting-now guard, for an NPC as for any
		// other creature.
		c.hostile.BroadcastSkillCanceled(c.hostile.ObjectID())
	}
}

func (c *hostileControl) think() {
	if err := c.hostile.Think(); err != nil {
		move.TraceError(c.log, c.hostile.ObjectID(), "think", err)
	}
}

func (c *hostileControl) runAI() {
	if err := c.hostile.RunAI(); err != nil {
		move.TraceError(c.log, c.hostile.ObjectID(), "run ai", err)
	}
}

// hostileRoute walks a hostile NPC's route desires on the walker task: the
// route the desire names, keyed under the NPC's template alias.
type hostileRoute struct {
	walker *task.Walker
	ref    *walkerActorRef
	log    *zerolog.Logger
}

// Walk puts the NPC on route name; a route with no node for the NPC moves
// it nowhere.
func (r *hostileRoute) Walk(name string) {
	if err := r.walker.Walk(r.ref, name, r.ref.Instance.Template.Alias); err != nil {
		move.TraceError(r.log, r.ref.ObjectID(), "route walk", err)
	}
}

// Leave takes the NPC off its route.
func (r *hostileRoute) Leave() { r.walker.LeaveRoute(r.ref) }
