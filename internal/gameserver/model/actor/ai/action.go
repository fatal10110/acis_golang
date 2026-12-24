package ai

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/attackable"
	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/fatal10110/acis_golang/shared/model/skill"
)

// Action is what an NPC's AI does or is asked to do: one of the *Action
// types below, each holding only what its kind needs. A nil Action is an
// idle AI's. An Action is a value that never changes once made, so holding
// one shares nothing with the queue it came from.
type Action interface {
	// Kind returns the intention the action carries out.
	Kind() Intention
	// requests reports whether other asks for the same thing for queueing
	// purposes, so that a DesireQueue keeps one entry for both. Each type
	// says what it compares; two kinds never match.
	requests(other Action) bool
}

// AttackAction attacks Target. Two are the same request on one target.
type AttackAction struct {
	Target attackable.Combatant
	// MoveToTarget lets the actor close in on Target; without it the actor
	// holds its ground.
	MoveToTarget bool
}

// CastAction casts Skill on Target, the creature the skill's target type
// resolved. Two are the same request for one skill and level on one target.
type CastAction struct {
	Target attackable.Combatant
	Skill  skill.Ref
	// MoveToTarget lets the actor close in on Target; without it the actor
	// holds its ground.
	MoveToTarget bool
}

// FleeAction runs Distance away from Target, measured from Start, where the
// actor stood when the flee was queued. Two are the same request from one
// target.
type FleeAction struct {
	Target   attackable.Combatant
	Start    location.Location
	Distance int
}

// FollowAction follows Target. Two are the same request on one target.
type FollowAction struct {
	Target attackable.Combatant
}

// MoveRouteAction walks the route named Route. Two are the same request for
// one route.
type MoveRouteAction struct {
	Route string
}

// MoveToAction walks to Location. Two are the same request when their
// Locations lie within 20 units of each other on the ground and 30 in
// height.
type MoveToAction struct {
	Location location.Location
	// Standing marks Location as the place a creature stands, its position
	// or spawn point, facing Heading, rather than a bare point. An actor
	// already standing there, facing Heading, finishes without a walk; a
	// bare point is walked to even from on it.
	Standing bool
	Heading  int
}

// NothingAction keeps the actor still. Any two are the same request.
type NothingAction struct {
	// Timer is the time a script asked for, in the unit it asked in. It
	// times nothing.
	Timer int
}

// PickUpAction picks up the ground item ItemObjectID. Two are the same
// request for one item.
type PickUpAction struct {
	ItemObjectID int32
}

// SocialAction plays social animation ID. Two are the same request for one
// animation.
type SocialAction struct {
	ID int32
	// HoldMillis is how long the animation holds off desire selection, in
	// milliseconds.
	HoldMillis int
}

// WanderAction walks around the spawn territory. Any two are the same
// request.
type WanderAction struct {
	// PeriodSeconds is the wander chain's period, in seconds.
	PeriodSeconds int
}

// Kind returns IntentionAttack.
func (AttackAction) Kind() Intention { return IntentionAttack }

// Kind returns IntentionCast.
func (CastAction) Kind() Intention { return IntentionCast }

// Kind returns IntentionFlee.
func (FleeAction) Kind() Intention { return IntentionFlee }

// Kind returns IntentionFollow.
func (FollowAction) Kind() Intention { return IntentionFollow }

// Kind returns IntentionMoveRoute.
func (MoveRouteAction) Kind() Intention { return IntentionMoveRoute }

// Kind returns IntentionMoveTo.
func (MoveToAction) Kind() Intention { return IntentionMoveTo }

// Kind returns IntentionNothing.
func (NothingAction) Kind() Intention { return IntentionNothing }

// Kind returns IntentionPickUp.
func (PickUpAction) Kind() Intention { return IntentionPickUp }

// Kind returns IntentionSocial.
func (SocialAction) Kind() Intention { return IntentionSocial }

// Kind returns IntentionWander.
func (WanderAction) Kind() Intention { return IntentionWander }

func (a AttackAction) requests(other Action) bool {
	o, ok := other.(AttackAction)
	return ok && sameCombatant(a.Target, o.Target)
}

func (a CastAction) requests(other Action) bool {
	o, ok := other.(CastAction)
	return ok && a.sameCast(o.Target, o.Skill)
}

// sameCast reports whether a casts ref on target.
func (a CastAction) sameCast(target attackable.Combatant, ref skill.Ref) bool {
	return a.Skill == ref && sameCombatant(a.Target, target)
}

func (a FleeAction) requests(other Action) bool {
	o, ok := other.(FleeAction)
	return ok && sameCombatant(a.Target, o.Target)
}

func (a FollowAction) requests(other Action) bool {
	o, ok := other.(FollowAction)
	return ok && sameCombatant(a.Target, o.Target)
}

func (a MoveRouteAction) requests(other Action) bool {
	o, ok := other.(MoveRouteAction)
	return ok && a.Route == o.Route
}

func (a MoveToAction) requests(other Action) bool {
	o, ok := other.(MoveToAction)
	return ok && a.Location.Distance2D(o.Location) <= 20 && absInt(a.Location.Z-o.Location.Z) <= 30
}

func (NothingAction) requests(other Action) bool {
	_, ok := other.(NothingAction)
	return ok
}

func (a PickUpAction) requests(other Action) bool {
	o, ok := other.(PickUpAction)
	return ok && a.ItemObjectID == o.ItemObjectID
}

func (a SocialAction) requests(other Action) bool {
	o, ok := other.(SocialAction)
	return ok && a.ID == o.ID
}

func (WanderAction) requests(other Action) bool {
	_, ok := other.(WanderAction)
	return ok
}

// kindOf returns a's kind, IntentionIdle for a nil a.
func kindOf(a Action) Intention {
	if a == nil {
		return IntentionIdle
	}
	return a.Kind()
}

// finalTarget returns the creature a is aimed at, nil for an action aimed at
// none.
func finalTarget(a Action) attackable.Combatant {
	switch a := a.(type) {
	case AttackAction:
		return a.Target
	case CastAction:
		return a.Target
	case FleeAction:
		return a.Target
	case FollowAction:
		return a.Target
	default:
		return nil
	}
}

// MovesToTarget reports whether a is an attack or cast that lets the actor
// close in on its target; no other action ever does.
func MovesToTarget(a Action) bool {
	switch a := a.(type) {
	case AttackAction:
		return a.MoveToTarget
	case CastAction:
		return a.MoveToTarget
	default:
		return false
	}
}

// continues reports whether next goes on with what current does: the same
// request, except that a walk must head for the very same location and a
// flee must have started from it.
func continues(current, next Action) bool {
	switch c := current.(type) {
	case nil:
		return next == nil
	case MoveToAction:
		n, ok := next.(MoveToAction)
		return ok && c.Location == n.Location
	case FleeAction:
		n, ok := next.(FleeAction)
		return ok && c.Start == n.Start && sameCombatant(c.Target, n.Target)
	default:
		return current.requests(next)
	}
}

func sameCombatant(a, b attackable.Combatant) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return a.ObjectID() == b.ObjectID()
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
