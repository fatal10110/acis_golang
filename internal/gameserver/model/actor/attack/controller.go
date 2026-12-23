// Package attack owns the physical auto-attack controller shared by live
// creatures.
package attack

import (
	"sync"
	"time"

	skilltarget "github.com/fatal10110/acis_golang/internal/gameserver/handler/target"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/attackable"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/creature"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/event"
	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
	"github.com/fatal10110/acis_golang/shared/model/item"
	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
	"github.com/fatal10110/acis_golang/shared/skill/formulas"
	"github.com/fatal10110/acis_golang/shared/skill/stat"
)

const (
	// HitSoulshot marks a hit using a soulshot charge.
	HitSoulshot = wireconst.AttackHitSoulshot
	// HitCritical marks a critical hit.
	HitCritical = wireconst.AttackHitCritical
	// HitShield marks a shield-blocked hit.
	HitShield = wireconst.AttackHitShield
	// HitMiss marks an evaded hit.
	HitMiss = wireconst.AttackHitMiss
)

// hitAnimationTail is how long the hit animation lasts after the first hit
// group lands.
const hitAnimationTail = 300 * time.Millisecond

// CreatureActor is the owner state a physical attack controller reads and
// updates while starting attacks.
type CreatureActor interface {
	attackable.Combatant
	skilltarget.Actor

	AttackDisabled() bool
	MovementDisabled() bool
	InAttackRange(attackable.Combatant) bool
	Knows(attackable.Combatant) bool
	CanSee(attackable.Combatant) bool

	AttackType() item.WeaponType
	AttackSpeed() int
	PhysicalAttackRange() int
	PoleAttackAngle() int
	PoleAttackCountMax() int
	// ForEachKnownHitTargetInRadius calls its func for every creature the
	// actor knows within the radius that a pole swing may splash onto, a
	// door among them through its hit surface.
	ForEachKnownHitTargetInRadius(int, func(attackable.Combatant))
	WeaponReuseDelay() time.Duration
	WeaponGrade() int
	SoulshotCharged() bool
	SetChargedShot(kind item.ShotKind, charged bool)

	Position() (int, int, int)
	Heading() int
	Dead() bool
	SetHeadingTo(attackable.Combatant)
	MakeAttackHit(target attackable.Combatant, split bool) Hit
	BroadcastAttack(event.Attack)
	ConsumeBowMP()

	// CalcStat reads the actor's stat s over base; a landed hit reads its
	// damage absorption from it.
	CalcStat(s stat.Stat, base float64) float64
	// AddHP restores HP, clamped to max HP, and returns the applied amount.
	AddHP(amount float64) float64
}

// PlayableActor is a creature controlled by a player or owned by one.
type PlayableActor interface {
	CreatureActor

	InPeaceZone() bool
	// TestCursesOnAttack applies the raid curse for attacking a raid-related
	// target and reports whether it blocked the attack.
	TestCursesOnAttack(attackable.Combatant) bool
	// NotePvPAttack records a physical hit about to land on target for PvP
	// flagging of the acting player: the actor itself or a summon's owner.
	NotePvPAttack(attackable.Combatant)
}

// PlayerActor is the player-only attack surface.
type PlayerActor interface {
	PlayableActor

	CheckAndEquipArrows() bool
	WeaponMPConsume() int
	MP() int
	ConsumeBowShot()
	NotifyBowDraw(gaugeMs int)
	ClearRecentFakeDeath()
	ClientActionFailed()
	// BroadcastStatus reports a change to the player's HP, MP or CP that its
	// own writer left unreported.
	BroadcastStatus()
	// CursedWeaponEquipped and IsHero decide whether the player's landed
	// hit empties a player target's CP.
	CursedWeaponEquipped() bool
	IsHero() bool
}

// Target is a creature, or a door's hit surface, as a physical hit lands
// on it: the state the hit reads and the reactions it calls. A kind with no
// such state or reaction gives the neutral answer at its implementation.
type Target interface {
	attackable.Combatant
	// Invul reports an invulnerable target: it takes no reflected or
	// cast-breaking hit, and the attacker reads its hit as blocked,
	// Paralyzed telling it the target is petrified.
	Invul() bool
	Paralyzed() bool
	// CalcStat and MaxHPValue size the damage the target reflects.
	CalcStat(s stat.Stat, base float64) float64
	MaxHPValue() float64
	// BreakCastOnDamage rolls whether damage breaks the target's cast.
	BreakCastOnDamage(damage float64)
	// NotifyAttacked reports a damaging physical hit, or an offensive
	// skill, from attacker reaching the target; NotifyEvaded a physical
	// hit from attacker that missed it.
	NotifyAttacked(attacker attackable.Combatant)
	NotifyEvaded(attacker attackable.Combatant)
}

// Hit is one precomputed physical attack result.
type Hit struct {
	Target   Target
	TargetID int32
	Damage   int
	Crit     bool
	Miss     bool
	Shield   formulas.ShieldDefense
}

// Controller coordinates attack validation, animation state and packet
// broadcast for one creature.
//
// mu guards every mutable field below. Timers run on the owner's queue, but
// another actor's effect aborts the attack synchronously from its own queue
// (AbortAll from a stun → ActionsStopRequested → Stop).
type Controller struct {
	actor    CreatureActor
	playable PlayableActor
	player   PlayerActor

	// attackable marks a hostile NPC's controller: it reports its attack's
	// end (AttackEnded) and never swings at a creature faking death.
	attackable bool
	// npc marks any NPC's controller: its AI re-runs desire selection as the
	// hit animation ends and as a bow shot lands (AttackRethink).
	npc bool

	mu             sync.RWMutex
	attacking      bool
	bowCooling     bool
	inHitAnimation bool
	timers         []*sim.Timer
	attackSeq      uint64
	queue          *sim.Queue
	sink           event.Sink
}

// SetQueue moves the controller's scheduled hit, finish and bow cooldown
// callbacks onto q, the queue its actor has just moved to, those of a swing
// in flight included: they keep their deadlines. Call it before the old
// queue closes. The end of the hit animation window (endHitAnimation) stays
// behind; the swing's finish closes the window too, and only an NPC, which
// never changes queue, acts on it sooner.
func (c *Controller) SetQueue(q *sim.Queue) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.queue = q
	c.timers = sim.MoveTimers(c.timers, q)
}

// Every constructor takes the sink that receives the controller's events,
// among them AttackStanceRequested, as each damaging hit lands, and
// AttackFinished, once the swing finishes (the swing lands and, for non-bow
// weapons, the actor is free to attack again). A nil sink drops them all.
// The queue, the owning actor's, runs the controller's scheduled hit and
// finish callbacks; an attack needs one.

// NewPlayable returns an attack controller with playable-specific rules.
func NewPlayable(actor PlayableActor, sink event.Sink, queue *sim.Queue) *Controller {
	return &Controller{actor: actor, playable: actor, sink: sink, queue: queue}
}

// NewPlayer returns an attack controller with player-specific rules.
func NewPlayer(actor PlayerActor, sink event.Sink, queue *sim.Queue) *Controller {
	return &Controller{actor: actor, playable: actor, player: actor, sink: sink, queue: queue}
}

// NewAttackable returns an attack controller with hostile NPC-specific
// rules.
func NewAttackable(actor CreatureActor, sink event.Sink, queue *sim.Queue) *Controller {
	return &Controller{actor: actor, attackable: true, npc: true, sink: sink, queue: queue}
}

// NewNPC returns the attack controller of an NPC that is not attackable, a
// civilian NPC: the base creature rules, with its AI re-running desire
// selection on the attack phases as any NPC's does.
func NewNPC(actor CreatureActor, sink event.Sink, queue *sim.Queue) *Controller {
	return &Controller{actor: actor, npc: true, sink: sink, queue: queue}
}

func (c *Controller) emit(e event.Event) {
	if c.sink != nil {
		c.sink.Emit(e)
	}
}

// AttackingNow reports whether an attack animation is still active.
func (c *Controller) AttackingNow() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.attacking
}

// BowCoolingDown reports whether a bow is waiting for its reuse delay.
func (c *Controller) BowCoolingDown() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.bowCooling
}

// InHitAnimation reports whether the actor is still in its local hit
// animation window.
func (c *Controller) InHitAnimation() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.inHitAnimation
}

// CanAttack reports whether target may be physically attacked now. It is a
// silent query; RefuseAttack is the think-time form that tells the player.
// A swing in flight or a bow reuse does not refuse it: a think checks
// AttackingNow and BowCoolingDown itself before the gate, and a script asks
// it mid-fight.
func (c *Controller) CanAttack(target attackable.Combatant) bool {
	ok, _ := c.check(target)
	return ok
}

// RefuseAttack reports whether CanAttack refuses target. When the refusal is
// one the player is told of (the geodata hides the target, a peace zone holds
// either side of a playable-on-playable attack, or the player's active weapon
// cannot attack), it also emits AttackRefused naming why; a summon's sink
// hands it to the owner. The player and summon attack thinks call it once per
// think that reaches the attack gate.
func (c *Controller) RefuseAttack(target attackable.Combatant) bool {
	ok, why := c.check(target)
	if !ok && why != 0 {
		c.emit(event.AttackRefused{Reason: why})
	}
	return !ok
}

// check runs the attack gate, naming the refusal its actor is told of (zero
// for a silent one). The sight check precedes the peace-zone checks, and the
// weapon gate runs last, only once every creature and playable rule allows
// the attack.
func (c *Controller) check(target attackable.Combatant) (bool, event.AttackRefusal) {
	if ok, why := c.gateAllows(target); !ok {
		return false, why
	}
	if c.player != nil {
		switch c.actor.AttackType() {
		case item.WeaponFishingRod:
			return false, event.AttackRefusedFishingRod
		case item.WeaponBow:
			if !c.player.CheckAndEquipArrows() {
				return false, event.AttackRefusedNoArrows
			}
			if mp := c.player.WeaponMPConsume(); mp > 0 && mp > c.player.MP() {
				return false, event.AttackRefusedNotEnoughMP
			}
		}
	}
	if c.attackable && target.FakeDeath() {
		return false, 0
	}
	return true, 0
}

// gateAllows runs the creature and playable rules of the attack gate, naming
// the sight or peace-zone refusal its actor is told of.
func (c *Controller) gateAllows(target attackable.Combatant) (bool, event.AttackRefusal) {
	if target == nil || c.actor == nil {
		return false, 0
	}
	if c.actor.AttackDisabled() {
		return false, 0
	}
	if c.actor.MovementDisabled() && !c.actor.InAttackRange(target) {
		return false, 0
	}
	if !c.actor.Knows(target) {
		return false, 0
	}
	if t, ok := target.(skilltarget.Actor); !ok || !t.AttackableBy(c.actor) {
		return false, 0
	}
	if !c.actor.CanSee(target) {
		return false, event.AttackRefusedCantSeeTarget
	}

	if c.playable != nil && target.Kind().Playable() {
		if c.playable.InPeaceZone() {
			return false, event.AttackRefusedInPeaceZone
		}
		if target.InPeaceZone() {
			return false, event.AttackRefusedTargetInPeaceZone
		}
	}
	return true, 0
}

// DoAttack starts one physical attack animation against target. The hit
// landings are scheduled by c.start before the animation is broadcast, so
// there is nothing left that can fail once the swing is accepted.
func (c *Controller) DoAttack(target attackable.Combatant) {
	if target == nil || c.actor == nil {
		return
	}

	attackMillis := formulas.TimeBetweenAttacks(max(1, c.actor.AttackSpeed()))
	attackTime := time.Duration(attackMillis) * time.Millisecond
	c.actor.SetHeadingTo(target)
	attackType := c.actor.AttackType()
	dual := attackType == item.WeaponDual || attackType == item.WeaponDualFist
	stepMillis, finishMillis := formulas.SwingTiming(attackMillis, dual)
	step := time.Duration(stepMillis) * time.Millisecond
	finishAt := time.Duration(finishMillis) * time.Millisecond

	var hits []Hit
	var landings []scheduledHit
	var bowReuse time.Duration
	switch attackType {
	case item.WeaponDual, item.WeaponDualFist:
		hits = []Hit{c.makeHit(target, true), c.makeHit(target, true)}
		landings = []scheduledHit{
			{hits: hits[:1], delay: step},
			{hits: hits[1:], delay: 2 * step},
		}
	case item.WeaponBow:
		if c.player != nil {
			c.player.ConsumeBowShot()
		}
		c.actor.ConsumeBowMP()
		hits = []Hit{c.makeHit(target, false)}
		landings = []scheduledHit{{hits: hits, delay: attackTime}}
		finishAt = attackTime
		bowReuse = c.scaledBowReuse()
	case item.WeaponPole:
		hits = []Hit{c.makeHit(target, false)}
		maxTargets := c.actor.PoleAttackCountMax()
		if maxTargets > 1 {
			x, y, z := c.actor.Position()
			origin := location.OrientedLocation{
				Location: location.Location{X: x, Y: y, Z: z},
				Heading:  c.actor.Heading(),
			}
			angle := c.actor.PoleAttackAngle()
			primaryIsPlayable := target.Kind().Playable()
			c.actor.ForEachKnownHitTargetInRadius(c.actor.PhysicalAttackRange(), func(candidate attackable.Combatant) {
				if len(hits) >= maxTargets || candidate.ObjectID() == c.actor.ObjectID() || candidate.ObjectID() == target.ObjectID() {
					return
				}
				tx, ty, tz := candidate.Position()
				if !origin.IsFacing(location.Location{X: tx, Y: ty, Z: tz}, angle) {
					return
				}
				rules, ok := candidate.(skilltarget.Actor)
				if !ok || !rules.AttackableBy(c.actor) {
					return
				}
				if c.playable != nil && candidate.Kind().Playable() {
					if candidate.InPeaceZone() || !primaryIsPlayable || !rules.AttackableWithoutForceBy(c.playable) {
						return
					}
				}
				hits = append(hits, c.makeHit(candidate, false))
			})
		}
		landings = []scheduledHit{{hits: hits, delay: step}}
	default:
		hits = []Hit{c.makeHit(target, false)}
		landings = []scheduledHit{{hits: hits, delay: step}}
	}

	c.start(target, attackType, finishAt, landings, bowReuse)
	if attackType == item.WeaponBow && c.player != nil {
		c.player.NotifyBowDraw(int(attackTime/time.Millisecond) + int(bowReuse/time.Millisecond))
	}
	c.actor.BroadcastAttack(c.snapshot(hits))

	if c.player != nil {
		c.player.ClearRecentFakeDeath()
	}
}

// Stop aborts the current attack and clears any pending bow cooldown.
func (c *Controller) Stop() {
	c.mu.Lock()
	c.stopTimerLocked()
	c.attackSeq++
	c.attacking = false
	c.inHitAnimation = false
	c.bowCooling = false
	c.mu.Unlock()
}

// makeHit builds the hit on target. Every creature and door hit surface is
// a Target; a hit on anything else has no target and is never delivered.
func (c *Controller) makeHit(target attackable.Combatant, split bool) Hit {
	hit := c.actor.MakeAttackHit(target, split)
	hit.Target, _ = target.(Target)
	if hit.TargetID == 0 {
		hit.TargetID = target.ObjectID()
	}
	return hit
}

type scheduledHit struct {
	hits  []Hit
	delay time.Duration
}

// start arms the swing: its hit groups land at their delays and the swing
// finishes at finishAt, both counted from now.
func (c *Controller) start(target attackable.Combatant, weapon item.WeaponType, finishAt time.Duration, hits []scheduledHit, bowReuse time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.stopTimerLocked()
	c.attackSeq++
	seq := c.attackSeq
	c.attacking = true
	c.bowCooling = weapon == item.WeaponBow
	c.inHitAnimation = true

	finish := func() { c.finishAttack(seq, target) }
	if weapon == item.WeaponBow {
		finish = func() { c.finishBow(seq, target, bowReuse) }
	}
	if len(hits) == 0 {
		c.scheduleLocked(finishAt, finish)
		return
	}
	c.scheduleHitLocked(seq, hits, 0, finishAt, finish)
}

func (c *Controller) scheduleHitLocked(seq uint64, groups []scheduledHit, index int, finishAt time.Duration, finish func()) {
	group := groups[index]
	delay := group.delay
	if index > 0 {
		delay -= groups[index-1].delay
	}
	c.scheduleLocked(delay, func() {
		var landed bool
		if index == 0 {
			landed = c.deliverFirstHits(seq, group.hits, c.swingHitTimer(groups))
		} else {
			landed = c.deliverHits(seq, group.hits)
		}

		c.mu.Lock()
		defer c.mu.Unlock()
		if landed && index == 0 {
			// The hit animation ends on its own timer, which a later stop or
			// a new swing does not cancel.
			c.queue.After(hitAnimationTail, c.endHitAnimation)
		}
		if seq != c.attackSeq {
			return
		}
		if index+1 < len(groups) {
			c.scheduleHitLocked(seq, groups, index+1, finishAt, finish)
			return
		}
		// The finish runs as its own task, even a bow shot's, which finishes
		// at its landing: a task queued on the actor between the two still
		// sees the attack in flight and runs behind the shot instead of at
		// once. Accepted simplification: the gap is one queue hop, and the
		// finish takes c.mu, which this landing holds until it returns.
		c.scheduleLocked(max(time.Duration(0), finishAt-group.delay), finish)
	})
}

func (c *Controller) snapshot(hits []Hit) event.Attack {
	x, y, z := c.actor.Position()
	s := event.Attack{
		AttackerID: c.actor.ObjectID(),
		X:          x,
		Y:          y,
		Z:          z,
		Hits:       make([]event.AttackHit, 0, len(hits)),
	}
	for _, hit := range hits {
		s.Hits = append(s.Hits, event.AttackHit{
			TargetID: hit.TargetID,
			Damage:   hit.Damage,
			Flags:    c.hitFlags(hit),
		})
	}
	return s
}

func (c *Controller) hitFlags(hit Hit) uint8 {
	if hit.Miss {
		return HitMiss
	}

	var flags uint8
	if c.actor.SoulshotCharged() {
		flags |= HitSoulshot | uint8(c.actor.WeaponGrade())
	}
	if hit.Crit {
		flags |= HitCritical
	}
	if hit.Shield != formulas.ShieldFailed {
		flags |= HitShield
	}
	return flags
}

// swingHitTimer returns the shot step the first hit group of a swing runs
// once its main target is known to still be there: a swing with any hit
// that connects, in any group, spends the soulshot charge and may empty the
// main target's CP (breakCursedCP), and a player or summon then charges its
// shots again from its auto-use shots. It runs once per swing, ahead of the
// first hit's own feedback; a dual weapon's second hit spends and charges
// nothing.
func (c *Controller) swingHitTimer(groups []scheduledHit) func() {
	connects := false
	for _, group := range groups {
		for _, hit := range group.hits {
			connects = connects || !hit.Miss
		}
	}
	main := groups[0].hits[0].Target
	return func() {
		if connects {
			c.actor.SetChargedShot(item.ShotSoul, false)
			c.breakCursedCP(main)
		}
		if c.playable != nil {
			c.emit(event.ShotsRechargeRequested{Physical: true})
		}
	}
}

// cpBreakTarget is a player whose CP a cursed-weapon hit empties. Only a
// player holds CP, so the hit target is narrowed by kind here instead of
// every hit target carrying CP state (an accepted kind narrowing, #2362).
type cpBreakTarget interface {
	CursedWeaponEquipped() bool
	SetCP(value float64)
	BroadcastStatus()
}

// breakCursedCP empties the CP of target, a player the player attacking
// connected with, when the attacker holds a cursed weapon or is a hero
// striking a holder, and reports the CP. An invulnerable target keeps it.
func (c *Controller) breakCursedCP(target Target) {
	if c.player == nil || target == nil || target.Kind() != actor.KindPlayer || target.Invul() {
		return
	}
	victim, ok := target.(cpBreakTarget)
	if !ok {
		return
	}
	if c.player.CursedWeaponEquipped() || (c.player.IsHero() && victim.CursedWeaponEquipped()) {
		victim.SetCP(0)
		victim.BroadcastStatus()
	}
}

// deliverFirstHits lands the first hit group of the swing seq and reports
// whether it got past the main-target checks, whether or not the hits
// themselves connect. A main target no longer known or dead, or a
// raid-related one whose curse blocks a playable, aborts the swing instead.
// Past the checks the acting player's PvP flag notes the main target and
// onHitTimer runs, both once per swing, ahead of the first hit's feedback.
func (c *Controller) deliverFirstHits(seq uint64, hits []Hit, onHitTimer func()) bool {
	if !c.swingLive(seq) || len(hits) == 0 || hits[0].Target == nil {
		return false
	}
	main := hits[0].Target
	// A fake-dead target is not dead: the hit lands and the attack goes on.
	if !c.actor.Knows(main) || main.Dead() {
		c.abort()
		return false
	}
	if main.RaidRelated() {
		if c.playable != nil && c.playable.TestCursesOnAttack(main) {
			c.abort()
			return false
		}
	}
	if c.playable != nil {
		c.playable.NotePvPAttack(main)
	}
	onHitTimer()
	for _, hit := range hits {
		c.deliverHit(hit)
	}
	return true
}

// deliverHits lands a later hit group of the swing seq, the second hit of a
// dual swing, and reports whether it landed. Only the swing still running
// gates it: whatever became of the target since the first group landed,
// the hit reports, refreshes the stance and reaches the target.
func (c *Controller) deliverHits(seq uint64, hits []Hit) bool {
	if !c.swingLive(seq) {
		return false
	}
	for _, hit := range hits {
		c.deliverHit(hit)
	}
	return true
}

// swingLive reports whether the swing seq is still the running one and the
// attacker is still standing to land it.
func (c *Controller) swingLive(seq uint64) bool {
	c.mu.RLock()
	active := seq == c.attackSeq
	c.mu.RUnlock()
	return active && !c.actor.AlikeDead()
}

// abort stops the swing at its hit for lack of a target to land it on.
// Unlike Stop, it is not silent for a playable: its AI hears of the abort.
func (c *Controller) abort() {
	c.Stop()
	if c.playable != nil {
		c.emit(event.AttackAborted{})
	}
}

// deliverHit lands one hit. A target that died or left since the swing
// started still has the hit reported, and a damaging hit still refreshes
// the stance and reaches it; a dead target takes no damage from it.
func (c *Controller) deliverHit(hit Hit) {
	if hit.Target == nil {
		return
	}
	// The target hears of a miss before the attacker's feedback goes out.
	if hit.Miss {
		hit.Target.NotifyEvaded(c.actor)
	}
	// The attacker's feedback goes out before the target takes the damage.
	c.reportHit(hit)
	if hit.Miss || hit.Damage <= 0 {
		return
	}
	c.emit(event.AttackStanceRequested{})
	hit.Target.NotifyAttacked(c.actor)
	reflected := c.reflectedDamage(hit)
	hit.Target.TakeDamage(hit.Damage, c.actor)
	if c.playable != nil {
		c.emit(event.HitDamageApplied{})
	}
	if reflected > 0 {
		c.actor.TakeDamage(reflected, hit.Target)
	}
	c.absorbDamage(hit)
	breakTargetCast(hit)
	c.emit(event.HitLanded{Target: hit.Target, Crit: hit.Crit, Reflected: reflected > 0})
}

// reflectedDamage returns the share of hit's damage its target reflects
// back on the attacker, capped at the target's max HP, read before the
// target takes the hit. A bow hit and a hit on an invulnerable target
// reflect nothing, and neither does a raid-related target hit on behalf of
// a player more than 8 levels above it.
func (c *Controller) reflectedDamage(hit Hit) int {
	if c.actor.AttackType() == item.WeaponBow {
		return 0
	}
	target := hit.Target
	if target.Invul() {
		return 0
	}
	if hit.Target.RaidRelated() {
		if level, ok := c.actingPlayerLevel(); ok && level > hit.Target.Level()+creature.RaidCurseLevelGap {
			return 0
		}
	}
	percent := target.CalcStat(stat.ReflectDamagePercent, 0)
	if percent <= 0 {
		return 0
	}
	return min(int(percent/100*float64(hit.Damage)), int(target.MaxHPValue()))
}

// actingPlayerLevel returns the level of the player the actor attacks for:
// the player itself, or a summon's owner. An NPC attacks for no player.
func (c *Controller) actingPlayerLevel() (int, bool) {
	if c.player != nil {
		return c.actor.Level(), true
	}
	if c.playable == nil {
		return 0, false
	}
	owner, ok := c.actor.Owner()
	if !ok || owner == nil {
		return 0, false
	}
	return owner.Level(), true
}

// absorbDamage heals the actor by its absorbed share of hit's damage; a bow
// hit absorbs nothing. A player reports its own HP change here; NPCs and
// summons report theirs from AddHP.
func (c *Controller) absorbDamage(hit Hit) {
	if c.actor.AttackType() == item.WeaponBow {
		return
	}
	percent := c.actor.CalcStat(stat.AbsorbDamagePercent, 0)
	if percent <= 0 {
		return
	}
	if c.actor.AddHP(percent/100*float64(hit.Damage)) > 0 && c.player != nil {
		c.player.BroadcastStatus()
	}
}

// breakTargetCast rolls whether hit breaks its target's cast, once the
// damage, the reflected damage and the absorbed HP have all applied. A
// target the hit killed, a raid-related target and an invulnerable one
// roll nothing.
func breakTargetCast(hit Hit) {
	if hit.Target.AlikeDead() || hit.Target.RaidRelated() || hit.Target.Invul() {
		return
	}
	hit.Target.BreakCastOnDamage(float64(hit.Damage))
}

// reportHit emits the attacker's damage feedback for hit. NPCs report
// nothing. A summon stays silent on a miss and against its own owner, who
// would otherwise read the hit twice.
func (c *Controller) reportHit(hit Hit) {
	if c.playable == nil {
		return
	}
	if c.player == nil {
		owner, ok := c.actor.Owner()
		if hit.Miss || !ok || owner == nil || owner.ObjectID() == hit.Target.ObjectID() {
			return
		}
	}
	e := event.HitDealt{TargetID: hit.Target.ObjectID(), Damage: hit.Damage, Crit: hit.Crit, Miss: hit.Miss}
	if hit.Target.Invul() {
		e.Blocked = true
		e.Petrified = hit.Target.Paralyzed()
	}
	c.emit(e)
}

func (c *Controller) finishBow(seq uint64, target attackable.Combatant, reuse time.Duration) {
	c.mu.Lock()
	if seq != c.attackSeq {
		c.mu.Unlock()
		return
	}

	// A finished shot closes the hit animation before the AI re-runs.
	c.attacking = false
	c.inHitAnimation = false

	if reuse > 0 {
		c.scheduleLocked(reuse, func() { c.clearBowCooldown(seq) })
		c.mu.Unlock()
		c.emitEnded(target)
		c.emitRethink()
		if c.player != nil {
			c.emit(event.BowShotFinished{})
		}
		return
	}

	c.bowCooling = false
	c.mu.Unlock()

	c.emitEnded(target)
	c.emitRethink()
	c.emit(event.AttackFinished{BowReuse: true})
}

func (c *Controller) finishAttack(seq uint64, target attackable.Combatant) {
	c.mu.Lock()
	if seq != c.attackSeq {
		c.mu.Unlock()
		return
	}
	// A finished swing closes the hit animation before the AI re-runs.
	c.attacking = false
	c.inHitAnimation = false
	c.mu.Unlock()

	c.emitEnded(target)
	c.emit(event.AttackFinished{})
}

// emitEnded tells an NPC's AI that its attack on target ended, ahead of
// the re-run that end causes. Other actors' attacks report no such end.
func (c *Controller) emitEnded(target attackable.Combatant) {
	if c.attackable {
		c.emit(event.AttackEnded{Target: target})
	}
}

// endHitAnimation closes the hit animation window 300ms after the first hit
// group lands, unless the swing finished or stopped first. It is not tied to
// one swing: a swing started inside the window has its flag cleared with it.
func (c *Controller) endHitAnimation() {
	c.mu.Lock()
	c.inHitAnimation = false
	c.mu.Unlock()
	c.emitRethink()
}

// emitRethink asks an NPC's AI to re-run desire selection. Other actors'
// AI does not re-run on attack phases.
func (c *Controller) emitRethink() {
	if c.npc {
		c.emit(event.AttackRethink{})
	}
}

func (c *Controller) clearBowCooldown(seq uint64) {
	c.mu.Lock()
	if seq != c.attackSeq {
		c.mu.Unlock()
		return
	}
	c.bowCooling = false
	c.mu.Unlock()

	c.emit(event.AttackFinished{BowReuse: true})
}

func (c *Controller) scaledBowReuse() time.Duration {
	reuse := int(c.actor.WeaponReuseDelay() / time.Millisecond)
	return time.Duration(formulas.BowReuse(reuse, max(1, c.actor.AttackSpeed()))) * time.Millisecond
}

func (c *Controller) scheduleLocked(delay time.Duration, f func()) {
	c.timers = append(c.timers, c.queue.After(delay, f))
}

func (c *Controller) stopTimerLocked() {
	for _, timer := range c.timers {
		timer.Stop()
	}
	c.timers = nil
}
