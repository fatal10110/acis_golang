package summon

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/attack"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/attackable"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/event"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/move"
	"github.com/fatal10110/acis_golang/shared/model/location"
)

// Runtime is what a summon needs to act in the live world beyond its
// construction config: the AI loop commands and effects drive, the move,
// attack and cast controllers that loop drives, and the sink its events
// reach. All are built from the actor, so they cannot be constructor config.
type Runtime struct {
	AI     AI
	Move   *move.Controller // nil without geodata
	Attack *attack.Controller
	Cast   CastControl
	Sink   event.Sink
}

// Attach installs rt. Call it once, before SpawnAt publishes the
// summon into the world; a nil Sink drops every event so domain tests need no
// packet layer, a nil AI leaves commands unexecuted, and a nil Cast leaves
// nothing for damage or effects to stop.
func (a *Actor) Attach(rt Runtime) {
	a.brain = rt.AI
	a.moveControl = rt.Move
	a.attack = rt.Attack
	a.cast = rt.Cast
	a.sink = rt.Sink
}

func (a *Actor) emit(e event.Event) {
	if a.sink != nil {
		a.sink.Emit(e)
	}
}

// RefuseAttackTarget tells the owner an attack target was refused.
func (a *Actor) RefuseAttackTarget() {
	a.emit(event.AttackTargetRefused{})
}

// BroadcastAutoAttackStop reports that the owner's combat stance expired from
// inactivity.
func (a *Actor) BroadcastAutoAttackStop() {
	a.emit(event.AutoAttackStopped{})
}

func (a *Actor) BroadcastMove(ev event.Move) {
	a.emit(ev)
}

// SyncPosition moves the summon's world presence to position, a movement
// step.
func (a *Actor) SyncPosition(position location.Location) {
	a.relocate(position, false)
}

// relocate moves the summon's world presence to position and reports the
// move to its zones: a movement step, or with placed a position set outside
// movement.
func (a *Actor) relocate(position location.Location, placed bool) {
	if a.world == nil {
		return
	}
	_ = a.world.Move(a, position.X, position.Y, position.Z)
	if placed {
		a.membership.place()
		return
	}
	a.membership.step()
}

// BroadcastStop shows observers a stop in place, once the stop has
// revalidated the zones.
func (a *Actor) BroadcastStop() {
	a.membership.settle()
	a.emit(event.Stopped{})
}

func (a *Actor) SetHeadingTo(target attackable.Combatant) {
	sx, sy, _ := a.Position()
	tx, ty, _ := target.Position()
	a.Presence.SetHeading(location.Location{X: sx, Y: sy}.HeadingTo(location.Location{X: tx, Y: ty}))
}

func (a *Actor) BroadcastMoveToPawn(target attackable.Combatant) {
	sx, sy, sz := a.Position()
	origin := location.Location{X: sx, Y: sy, Z: sz}
	tx, ty, tz := target.Position()
	distance := int(origin.Distance3D(location.Location{X: tx, Y: ty, Z: tz}))
	a.emit(event.MoveToPawn{TargetID: target.ObjectID(), Distance: distance, Origin: origin})
}

// BroadcastSelfSkillUse reports the cast-start animation of skillID at level
// with this summon as both caster and target (a self-cast MagicSkillUse
// broadcast).
func (a *Actor) BroadcastSelfSkillUse(skillID, level int32) {
	x, y, z := a.Position()
	at := location.Location{X: x, Y: y, Z: z}
	a.emit(event.MagicSkillUse{CasterID: a.ObjectID(), CasterAt: at, TargetID: a.ObjectID(), TargetAt: at, SkillID: skillID, Level: level})
}

// BroadcastSkillUse reports a cast-start animation from this summon to the
// target at (targetX, targetY, targetZ).
func (a *Actor) BroadcastSkillUse(targetID int32, targetX, targetY, targetZ int, skillID, level int32, hitTime, reuseDelay int) {
	x, y, z := a.Position()
	a.emit(event.MagicSkillUse{
		CasterID: a.ObjectID(), CasterAt: location.Location{X: x, Y: y, Z: z},
		TargetID: targetID, TargetAt: location.Location{X: targetX, Y: targetY, Z: targetZ},
		SkillID: skillID, Level: level, HitTime: hitTime, ReuseDelay: reuseDelay,
	})
}

// BroadcastSkillLaunched reports the cast launch of skillID at level onto
// targetIDs.
func (a *Actor) BroadcastSkillLaunched(skillID, level int32, targetIDs []int32) {
	a.emit(event.SkillLaunched{SkillID: skillID, Level: level, TargetIDs: targetIDs})
}

// MarkDiscoveredByOwner records that the owner's client now knows this
// summon; abnormal-effect changes are reported only from then on.
func (a *Actor) MarkDiscoveredByOwner() { a.ownerDiscovered.Store(true) }

// StartAbnormalEffect adds mask to this summon's visible abnormal state.
func (a *Actor) StartAbnormalEffect(mask int) { a.abnormalEffect.Or(int32(mask)) }

// StopAbnormalEffect removes mask from this summon's visible abnormal state.
func (a *Actor) StopAbnormalEffect(mask int) {
	for {
		current := a.abnormalEffect.Load()
		if a.abnormalEffect.CompareAndSwap(current, current&^int32(mask)) {
			return
		}
	}
}

// AbnormalEffect returns this summon's visible abnormal-effect bitmask: the
// stored visual bits plus the ones its live crowd-control state implies.
func (a *Actor) AbnormalEffect() int {
	return int(a.abnormalEffect.Load()) | a.EffectList().CrowdControlAbnormalEffect()
}

// UpdateAbnormalEffect reports the current state for re-announcement once the
// owner has discovered this summon.
func (a *Actor) UpdateAbnormalEffect() {
	if a.ownerDiscovered.Load() {
		a.emit(event.AbnormalEffectChanged{})
	}
}
