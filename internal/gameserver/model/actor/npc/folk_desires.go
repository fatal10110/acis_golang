package npc

import (
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/ai"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/event"
	"github.com/fatal10110/acis_golang/shared/model/location"
)

// nothingDesireDecay is how much weight every do-nothing desire loses each
// third AI tick.
const nothingDesireDecay = 0.5

// AddMoveToDesire asks f to walk to loc with weight; an equal desire (one
// within 20 units on the ground and 30 in height) already queued gains the
// weight instead. It is refused, reporting false, when f cannot move or no
// straight geodata walk from where f stands reaches loc. Safe from any
// goroutine.
func (f *Folk) AddMoveToDesire(loc location.Location, weight float64) bool {
	return f.addMoveToDesire(ai.MoveToAction{Location: loc}, weight)
}

// AddMoveToPositionDesire is AddMoveToDesire to a creature's position or
// spawn point, facing heading: standing there, facing heading, f finishes
// the walk without moving. Safe from any goroutine.
func (f *Folk) AddMoveToPositionDesire(loc location.Location, heading int, weight float64) bool {
	return f.addMoveToDesire(ai.MoveToAction{Location: loc, Standing: true, Heading: heading}, weight)
}

func (f *Folk) addMoveToDesire(walk ai.MoveToAction, weight float64) bool {
	m := f.motion
	if m == nil || f.MovementDisabled() || !m.ctl.CanMoveTo(walk.Location) {
		return false
	}
	f.cast.desires.AddOrUpdate(ai.Desire{Action: walk, Weight: weight, QueuedAt: f.now()})
	return true
}

// AddWanderDesire asks f to wander with weight; an equal desire already
// queued gains the weight instead. A civilian NPC has no wander step: while
// the desire outweighs the rest, f stands, and desire selection does not
// take up a second wander over it. timer is carried with the desire but
// times nothing. Safe from any goroutine.
func (f *Folk) AddWanderDesire(timer int, weight float64) {
	f.cast.desires.AddOrUpdate(ai.Desire{Action: ai.WanderAction{PeriodSeconds: timer}, Weight: weight, QueuedAt: f.now()})
}

// AddDoNothingDesire asks f to keep still with weight; an equal desire
// already queued gains the weight instead. Its weight decays as f's AI
// runs; timer is carried with the desire but times nothing. Safe from any
// goroutine.
func (f *Folk) AddDoNothingDesire(timer int, weight float64) {
	f.cast.desires.AddOrUpdate(ai.Desire{Action: ai.NothingAction{Timer: timer}, Weight: weight, QueuedAt: f.now()})
}

// AddSocialDesire asks f to play social animation id with weight; an equal
// desire (same id) already queued gains the weight instead. Once played,
// desire selection holds for timer milliseconds. Refused while f's AI
// sleeps. Safe from any goroutine.
func (f *Folk) AddSocialDesire(id, timer int, weight float64) {
	if f.AISleeping() {
		return
	}
	f.cast.desires.AddOrUpdate(ai.Desire{
		Action: ai.SocialAction{ID: int32(id), HoldMillis: timer},
		Weight: weight, QueuedAt: f.now(),
	})
}

// AISleeping reports whether the AI task leaves f alone, as a hostile
// NPC's AISleeping does: its region going quiet, its death and its removal
// put it to sleep, and coming onto the grid, its region waking or a
// teleport landing it outside its territory wake it. An f with no world is
// awake.
func (f *Folk) AISleeping() bool {
	return f.world != nil && f.aiSleep.asleep()
}

func (f *Folk) noSleepMode() bool { return f.Instance.Template.NoSleepMode }

// CurrentIntention returns the kind of the action f's AI last took up, and
// IntentionIdle once it idles or a cast it took up ends. Safe from any
// goroutine.
func (f *Folk) CurrentIntention() ai.Intention {
	if cur := f.currentAction(); cur != nil {
		return cur.Kind()
	}
	return ai.IntentionIdle
}

// socialHeld reports whether the hold a social animation put on desire
// selection is still running.
func (f *Folk) socialHeld() bool {
	return f.now().UnixMilli() < f.lastSocial.Load()
}

// act takes the step of action, the one f's AI just took up. Wander and
// do-nothing have no step on a civilian NPC.
func (f *Folk) act(action ai.Action) {
	switch action := action.(type) {
	case ai.FleeAction:
		f.thinkFlee(action)
	case ai.SocialAction:
		f.thinkSocial(action)
	default:
		f.step(action)
	}
}

// step takes the step of action when its kind can take more than one.
func (f *Folk) step(action ai.Action) {
	switch action := action.(type) {
	case ai.AttackAction:
		f.thinkAttack(action)
	case ai.CastAction:
		f.thinkCast(action)
	case ai.FollowAction:
		f.thinkFollow(action)
	case ai.MoveToAction:
		f.thinkMoveTo(action)
	case ai.PickUpAction:
		f.thinkPickUp(action)
	}
}

// thinkMoveTo is the walk step. Standing on a creature's position or spawn
// point, facing its heading, f opens the move-finished point and drops the
// desire of its current intention, whether or not it can act or move.
// Otherwise f, when it can act and move, walks to the point. Standing on a
// bare point already, f still walks there: a zero-length move that arrives,
// and opens the move-finished point, on the next move tick.
func (f *Folk) thinkMoveTo(walk ai.MoveToAction) {
	if walk.Standing && f.location() == walk.Location && f.Heading() == walk.Heading {
		f.atHookPoint(ai.HookMoveFinished)
		f.clearCurrentDesire()
		return
	}
	if f.denyAIAction() || f.motion == nil || f.MovementDisabled() {
		return
	}
	_, _ = f.motion.ctl.MoveToLocation(walk.Location)
}

// thinkSocial is the social step: the desire leaves the queue, and an f
// that can act holds desire selection for the social's timer, stops and
// plays the animation. The hold shares its stamp with the talk animation,
// which waits it out.
func (f *Folk) thinkSocial(social ai.SocialAction) {
	f.cast.desires.RemoveRequest(social)
	if f.denyAIAction() {
		return
	}
	f.lastSocial.Store(f.now().Add(time.Duration(social.HoldMillis) * time.Millisecond).UnixMilli())
	f.stopMoving()
	f.emit(event.SocialAction{ID: social.ID})
}

// arrived is f's AI on a walk reaching its destination, on f's queue: a
// walk to a point or a flee opens the move-finished point, then drops the
// desire of f's current intention; a wander drops its desire. A follow
// stops there. Otherwise f faces its spawn heading when it stands on its
// spawn point, then settles its out-of-territory state (syncOutOfTerritory).
func (f *Folk) arrived() {
	f.cast.brain.Lock()
	defer f.cast.brain.Unlock()
	switch cur := f.currentAction().(type) {
	case ai.FollowAction:
		return
	case ai.MoveToAction, ai.FleeAction:
		f.atHookPoint(ai.HookMoveFinished)
		f.clearCurrentDesire()
	case ai.WanderAction:
		f.cast.desires.RemoveRequest(cur)
	}
	if f.location() == f.Instance.Home {
		f.SetHeading(f.Instance.SpawnHeading)
	}
	f.syncOutOfTerritory()
}

// clearCurrentDesire drops the desire equal to f's current intention, as it
// stands now: a hook just run may have changed it.
func (f *Folk) clearCurrentDesire() {
	f.cast.desires.RemoveRequest(f.currentAction())
}

// arrivedBlocked is f's AI on a walk stopped short by a blocked path: a
// walk to a point, a flee or a wander drops its desire, with no
// move-finished point.
func (f *Folk) arrivedBlocked() {
	f.cast.brain.Lock()
	defer f.cast.brain.Unlock()
	switch cur := f.currentAction().(type) {
	case ai.MoveToAction, ai.FleeAction, ai.WanderAction:
		f.cast.desires.RemoveRequest(cur)
	}
}
