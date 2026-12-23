package cubic

import (
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/event"
	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
	"github.com/fatal10110/acis_golang/shared/model/location"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
)

// castDelay is the fixed delay between a cubic's visible cast and its effect
// landing.
const castDelay = 2 * time.Second

const (
	// lifeHealTopLevel is the Life Cubic's heal level clients show as
	// lifeHealShownLevel.
	lifeHealTopLevel   = 8
	lifeHealShownLevel = 20
)

// Target is an object a cubic casts on.
type Target interface {
	ObjectID() int32
	Position() (x, y, z int)
}

// Host is the owner a set of cubics acts for: its state, its events, and the
// targeting and skill rules a cast goes through. The tick calls it on the
// owner's queue with no lock held.
type Host interface {
	event.Sink
	Target
	Queue() *sim.Queue
	Dead() bool
	// Detached reports whether the owner has begun leaving the world.
	Detached() bool
	InAttackStance() bool
	// PickEnemy rolls the activation chance, picks one of skillIDs and the
	// enemy it is cast on. ok is false when the cubic does not act.
	PickEnemy(skillIDs []int, chance int) (skillID int, target Target, ok bool)
	// PickHealTarget picks whom the Life Cubic heals. ok is false when it
	// heals no one.
	PickHealTarget() (target Target, ok bool)
	Definition(modelskill.Ref) (*modelskill.Definition, bool)
	// Heal lands the Life Cubic's heal on target.
	Heal(def *modelskill.Definition, target Target)
	// ReadyStrike is called right after the cast of def on target was
	// announced, and returns what lands it.
	ReadyStrike(def *modelskill.Definition, mAtk int, target Target) (land func())
}

// ID returns the cubic's type.
func (c *Cubic) ID() int { return int(c.grant.ID) }

// Action starts the recurring tick. It does nothing while the tick runs, and
// nothing once the cubic is removed: a combat-stance entry may hold a cubic
// that was evicted after it listed the active ones.
func (c *Cubic) Action() {
	c.set.mu.Lock()
	defer c.set.mu.Unlock()
	c.startLocked()
}

func (c *Cubic) startLocked() {
	if c.removed || c.running {
		return
	}
	c.running = true
	c.run++
	c.armLocked()
}

// armLocked arms the current run's next tick.
func (c *Cubic) armLocked() {
	if c.queue == nil {
		return
	}
	run := c.run
	c.action = c.queue.After(c.grant.Interval, func() { c.tick(run) })
}

func (c *Cubic) stopLocked() {
	c.running = false
	c.run++
	stopTimer(c.action)
}

// extendLocked starts the lifetime g grants in place of the one under way.
func (c *Cubic) extendLocked(g Grant) {
	if c.queue == nil {
		return
	}
	stopTimer(c.expiry)
	c.life++
	life := c.life
	c.expiry = c.queue.After(g.Lifetime, func() {
		c.set.end(func(o *Cubic) bool { return o == c && c.life == life })
	})
}

// retireLocked stops c for good, as its set drops it.
func (c *Cubic) retireLocked() {
	c.removed = true
	c.stopLocked()
	stopTimer(c.expiry)
}

// stopTimer stops t, nil for a timer never armed.
func stopTimer(t *sim.Timer) {
	if t != nil {
		t.Stop()
	}
}

// ticking reports whether run is still c's current run of the tick.
func (c *Cubic) ticking(run int) bool {
	c.set.mu.Lock()
	defer c.set.mu.Unlock()
	return c.running && c.run == run
}

// tick acts once and arms the next tick, one interval after this one is done.
func (c *Cubic) tick(run int) {
	if !c.ticking(run) {
		return
	}
	// A panicking act must not leave running stuck true: that would make
	// startLocked's guard silently block every future stance entry, stalling
	// this cubic for the rest of its grant even though the owner's queue
	// contains and logs the panic. The panic goes on to that recovery.
	acted := false
	defer func() {
		c.set.mu.Lock()
		defer c.set.mu.Unlock()
		switch {
		case !c.running || c.run != run:
		case acted:
			c.armLocked()
		default:
			c.running = false
		}
	}()
	c.act(run)
	acted = true
}

// act is one action attempt. A dead owner ends the cubic. The Life Cubic
// tries its heal whether or not its owner fights; every other kind goes idle
// once its owner is out of combat stance.
func (c *Cubic) act(run int) {
	h := c.set.host
	if h.Dead() {
		c.set.end(func(o *Cubic) bool { return o == c })
		return
	}
	skillIDs := SkillIDs(c.grant.ID)
	if len(skillIDs) == 0 {
		return
	}

	var (
		skillID int
		target  Target
		ok      bool
	)
	if c.grant.ID == Life {
		skillID = skillIDs[0]
		target, ok = h.PickHealTarget()
	} else {
		if !h.InAttackStance() {
			c.idle(run)
			return
		}
		skillID, target, ok = h.PickEnemy(skillIDs, c.grant.ActivationChance)
	}
	if !ok {
		return
	}
	def, ok := h.Definition(modelskill.Ref{ID: modelskill.ID(skillID), Level: c.grant.Level})
	if !ok {
		return
	}
	// The cubic may have been removed on another queue while it chose.
	if !c.ticking(run) {
		return
	}

	h.Emit(castEvent(c.grant.ID, h, target, def))
	land := func() { h.Heal(def, target) }
	if c.grant.ID != Life {
		land = h.ReadyStrike(def, c.grant.MAtk, target)
	}
	c.queue.After(castDelay, func() {
		if h.Dead() || h.Detached() || c.gone() {
			return
		}
		land()
	})
}

// idle stops the tick until the owner next enters combat stance.
func (c *Cubic) idle(run int) {
	c.set.mu.Lock()
	defer c.set.mu.Unlock()
	if c.running && c.run == run {
		c.stopLocked()
	}
}

func (c *Cubic) gone() bool {
	c.set.mu.Lock()
	defer c.set.mu.Unlock()
	return c.removed
}

// castEvent is the cast clients see: a cubic of id casting def on target from
// where its owner stands.
func castEvent(id ID, owner, target Target, def *modelskill.Definition) event.MagicSkillUse {
	level := def.Level
	if id == Life && level == lifeHealTopLevel {
		level = lifeHealShownLevel
	}
	millis := int(castDelay / time.Millisecond)
	return event.MagicSkillUse{
		CasterID: owner.ObjectID(), CasterAt: placeOf(owner),
		TargetID: target.ObjectID(), TargetAt: placeOf(target),
		SkillID: int32(def.ID), Level: int32(level),
		HitTime: millis, ReuseDelay: millis,
	}
}

func placeOf(t Target) location.Location {
	x, y, z := t.Position()
	return location.Location{X: x, Y: y, Z: z}
}
