package ai

import (
	"sync"
	"time"

	"github.com/rs/zerolog"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/attackable"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/move"
	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/fatal10110/acis_golang/shared/model/skill"
)

const summonFollowOffset = 70

// summonOffensiveFollowTick is the attack-follow interval: a summon's
// offensive follow re-evaluates on its
// own 500 ms schedule, independent of the shared 1 s AI think tick that
// otherwise drives Think.
const summonOffensiveFollowTick = 500 * time.Millisecond

// SummonActor is the live summon state needed by the summon AI loop.
type SummonActor interface {
	attackable.Combatant
	DenyAIAction() bool
	Knows(attackable.Combatant) bool
	// KnowsObject reports whether a world object that is no creature is
	// still in the summon's sight.
	KnowsObject(world.Tracked) bool
	PhysicalAttackRange() int
	SetHeadingTo(attackable.Combatant)
	BroadcastMoveToPawn(attackable.Combatant)
	// RefuseAttackTarget tells the owner an attack target was refused
	// (TARGET_IS_INCORRECT).
	RefuseAttackTarget()
	// GoneIdle records that the AI sent the summon idle and returns who an
	// idle summon follows: its owner while following is on, otherwise nil.
	GoneIdle() attackable.Combatant
	// SetFollowOwner turns following the owner on or off, leaving the
	// summon's intentions to the caller.
	SetFollowOwner(bool)
}

// SummonMoveController controls movement requests emitted by a summon AI.
type SummonMoveController interface {
	MoveController
	MaybeStartFriendlyFollow(target attackable.Combatant, offset int) (bool, error)
	// RecheckOffensiveFollow is one run of the offensive follow task: it
	// answers like MaybeStartOffensiveFollow, but measures whether target is
	// already in reach as the follow task does (3D while swimming or flying).
	RecheckOffensiveFollow(target attackable.Combatant, attackRange int) (bool, error)
	// HoldOffensiveFollow reports whether target is out of attackRange plus
	// both footprints, never walking toward it (a shift-held command).
	HoldOffensiveFollow(target attackable.Combatant, attackRange int) bool
	// MaybeStartEntranceFollow arms a friendly follow of target that never
	// walks after it, returning target's position and true when it is out
	// of reach, for the summon to head for a boat entrance instead.
	MaybeStartEntranceFollow(target attackable.Combatant, offset int) (location.Location, bool)
	// MoveStraightToLocation walks straight for a point with path-finding
	// off: a closed line ends the walk blocked instead of being routed
	// around.
	MoveStraightToLocation(location.Location) (bool, error)
}

// SummonCastController is the cast controller a summon AI drives: the shared
// AI cast gates plus the playable ones, each reporting its refusal to the
// owner.
type SummonCastController interface {
	CastController
	// AttemptCast is CanAttempt, reporting a refusal to the owner.
	AttemptCast(target attackable.Combatant, ref skill.Ref) bool
	// CanCastPlayable runs every gate checked as the cast commits (costs,
	// line of sight, skill conditions, then the target conditions judged
	// with ctrl), reporting the first failure to the owner.
	CanCastPlayable(target attackable.Combatant, ref skill.Ref, ctrl bool) bool
}

// intention is what a summon does, or does next, by its owner's command or on
// its own: a kind and the parameters that kind needs.
type intention struct {
	target attackable.Combatant
	// object is an interact's target, a world object that is no creature.
	object world.Tracked
	skill  skill.Ref
	// loc is a walk's destination.
	loc location.Location
	// itemObjectID is a pick-up's item.
	itemObjectID int32
	kind         Intention
	// ctrl is a cast's CTRL (forced-use) modifier.
	ctrl bool
	// shift is a command's SHIFT (hold) modifier: the summon does not walk
	// to the target.
	shift bool
	// walking marks a pick-up whose walk to its item is under way.
	walking bool
}

// Summon drives one pet or servitor's owner-directed intentions.
type Summon struct {
	actor  SummonActor
	move   SummonMoveController
	attack AttackController
	cast   SummonCastController
	boats  BoatEntrance
	pickup SummonPickUp
	log    zerolog.Logger

	// mu guards current, next and previous. A Betray effect turns the
	// summon on its owner (TryToAttack) from the caster's queue.
	mu      sync.Mutex
	current intention
	next    intention
	// previous is the intention current last replaced; a finished cast
	// resumes it when it was an attack.
	previous intention
	// aborting counts the AbortAll calls stopping the cast right now. The
	// caller of AbortAll settles the summon's intention itself, so a cast
	// end it causes moves nothing on (see CastStopped).
	aborting int
	// effectAborting counts the AbortAllForEffect calls stopping the cast
	// right now; the cast end they cause only resumes a replaced attack
	// (see CastStopped).
	effectAborting int
}

// NewSummon builds an idle summon AI loop.
func NewSummon(actor SummonActor, move SummonMoveController, attack AttackController) *Summon {
	return &Summon{
		actor:   actor,
		move:    move,
		attack:  attack,
		current: intention{kind: IntentionIdle},
	}
}

// SetLogger sets the logger that traces a movement error surfaced from Think
// (with no caller left to return it to). The zero value discards it.
func (s *Summon) SetLogger(log zerolog.Logger) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.log = log
}

// SetCastController wires the AI loop's TryToCast handling to controller.
// Left unset (the default), TryToCast is a no-op, matching a summon with no
// commandable special skill.
func (s *Summon) SetCastController(controller SummonCastController) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cast = controller
}

// CurrentIntention returns the currently active intention kind.
func (s *Summon) CurrentIntention() Intention {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.current.kind
}

// NextIntention returns the queued intention, if one exists.
func (s *Summon) NextIntention() (Intention, attackable.Combatant, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.next.kind == IntentionIdle {
		return IntentionIdle, nil, false
	}
	return s.next.kind, s.next.target, true
}

// TryToAttack sets target as the attack intention and evaluates it once.
// Past the deny and busy checks, a target the playable attack gate refuses
// is reported to the owner and leaves the current intention untouched. shift
// is the command's hold modifier: a target out of reach is not walked to,
// and the summon goes idle instead.
func (s *Summon) TryToAttack(target attackable.Combatant, shift bool) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if target == nil || s.actor.DenyAIAction() {
		return false
	}
	if s.busyLocked() {
		s.next = intention{kind: IntentionAttack, target: target, shift: shift}
		return true
	}
	if refusesPlayableTarget(s.actor, target) {
		s.actor.RefuseAttackTarget()
		return false
	}
	s.setCurrentLocked(intention{kind: IntentionAttack, target: target, shift: shift})
	accepted, err := s.thinkAttackLocked()
	move.TraceError(&s.log, s.actor.ObjectID(), "attack", err)
	return accepted
}

// TryToFollow sets target as the follow intention and evaluates it once.
// With shift held the summon keeps the intention without following.
func (s *Summon) TryToFollow(target attackable.Combatant, shift bool) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if target == nil || sameCombatant(s.actor, target) || s.actor.DenyAIAction() {
		return false
	}
	if s.busyLocked() {
		s.next = intention{kind: IntentionFollow, target: target, shift: shift}
		return true
	}
	s.setCurrentLocked(intention{kind: IntentionFollow, target: target, shift: shift})
	accepted, err := s.thinkFollowLocked()
	move.TraceError(&s.log, s.actor.ObjectID(), "follow", err)
	return accepted
}

// TryToCast sets ref, aimed at its final target, as the cast intention and
// evaluates it once, mirroring TryToAttack's shape for an owner-commanded
// special-skill cast. target is the commanded one, nil when there is none;
// a skill with no final target for it is dropped. ctrl is the command's
// forced-use modifier, read by the target conditions; shift its hold
// modifier, as in TryToAttack.
//
// A skill still cooling down is reported to the owner here, on the command,
// and not again by the periodic think: the message belongs to the command
// alone, so re-reporting it each tick would repeat the message.
func (s *Summon) TryToCast(target attackable.Combatant, ref skill.Ref, ctrl, shift bool) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.actor.DenyAIAction() || s.cast == nil {
		return false
	}
	target = s.cast.FinalTarget(target, ref)
	if target == nil || !s.cast.AttemptCast(target, ref) {
		return false
	}
	if s.busyLocked() {
		s.next = intention{kind: IntentionCast, target: target, skill: ref, ctrl: ctrl, shift: shift}
		return true
	}
	s.setCurrentLocked(intention{kind: IntentionCast, target: target, skill: ref, ctrl: ctrl, shift: shift})
	accepted, err := s.thinkCastLocked()
	move.TraceError(&s.log, s.actor.ObjectID(), "cast", err)
	return accepted
}

// TryToIdle clears active and queued intentions, then stops movement.
func (s *Summon) TryToIdle() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.idleLocked()
}

func (s *Summon) idleLocked() {
	s.setCurrentLocked(intention{kind: IntentionIdle})
	s.move.Stop()
}

// WaitOutIdle reports whether an idle request has to wait for the summon's
// swing or cast to end, and if so drops the queued intention: the idle
// takes its place, which leaves nothing queued, so the swing or cast ending
// carries on as it would with nothing queued.
func (s *Summon) WaitOutIdle() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.attack.AttackingNow() && (s.cast == nil || !s.cast.CastingNow()) {
		return false
	}
	s.next = intention{}
	return true
}

// FollowInstead makes following target the current intention, dropping any
// queued one, and acts on it once: the summon walks toward target only when
// it is able to move, and otherwise resumes on a later think.
func (s *Summon) FollowInstead(target attackable.Combatant) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.followInsteadLocked(target)
}

func (s *Summon) followInsteadLocked(target attackable.Combatant) {
	s.setCurrentLocked(intention{kind: IntentionFollow, target: target})
	_, err := s.thinkFollowLocked()
	move.TraceError(&s.log, s.actor.ObjectID(), "follow", err)
}

// TryToMoveTo makes walking to dest the current intention, dropping any
// queued one, and starts the walk; it reports whether the walk started. The
// caller checks the summon can act and move. The intention holds until
// Arrived, and Think leaves it alone meanwhile, so the walk is requested once.
func (s *Summon) TryToMoveTo(dest location.Location) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.setCurrentLocked(intention{kind: IntentionMoveTo, loc: dest})
	accepted, err := s.move.MoveToLocation(dest)
	move.TraceError(&s.log, s.actor.ObjectID(), "move to", err)
	return accepted
}

// StepAside makes walking to dest the current intention, as TryToMoveTo
// does, when the summon is idle or following and free to act; it reports
// whether the walk started. Any other intention keeps the summon where it
// is. A swing or cast only runs under an attack or cast intention, so an
// idle or following summon never has one to wait out.
func (s *Summon) StepAside(dest location.Location) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.current.kind != IntentionIdle && s.current.kind != IntentionFollow {
		return false
	}
	if s.actor.DenyAIAction() || s.attack.AttackingNow() || (s.cast != nil && s.cast.CastingNow()) {
		return false
	}
	s.setCurrentLocked(intention{kind: IntentionMoveTo, loc: dest})
	accepted, err := s.move.MoveToLocation(dest)
	move.TraceError(&s.log, s.actor.ObjectID(), "step aside", err)
	return accepted
}

// Arrived ends a walk-to intention whose walk just finished and reports
// whether there was one; the caller then sends the summon idle. Any other
// intention is left for Think.
func (s *Summon) Arrived() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.current.kind != IntentionMoveTo {
		return false
	}
	s.current = intention{kind: IntentionIdle}
	return true
}

// StopMove stops movement; intentions are left as they are.
func (s *Summon) StopMove() { s.move.Stop() }

// StopAttack stops the attack cycle; intentions are left as they are.
func (s *Summon) StopAttack() { s.attack.Stop() }

// AbortAll stops movement, the attack cycle and any in-flight cast, in that
// order. Intentions are left as they are, the stopped cast's end included:
// the caller decides where the summon goes next.
func (s *Summon) AbortAll() { s.abortAll(&s.aborting) }

// AbortAllForEffect is AbortAll for an effect taking hold of the summon
// (stun, sleep, fear, ...). The stopped cast's end drops any queued
// intention and, when the cast had replaced an attack, resumes that attack
// at once, judged by the caller as the summon stood before the effect: a
// summon still in reach starts one more swing, which FinishedAttack ends
// with the summon idle. Anything else is left to the caller, as AbortAll.
func (s *Summon) AbortAllForEffect() { s.abortAll(&s.effectAborting) }

func (s *Summon) abortAll(counter *int) {
	s.mu.Lock()
	cast := s.cast
	s.mu.Unlock()
	s.move.Stop()
	s.attack.Stop()
	if cast == nil {
		return
	}
	// counter is raised while the cast is stopped, so the cast end it
	// reports synchronously is handled by CastStopped as its caller asks.
	s.mu.Lock()
	*counter++
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		*counter--
		s.mu.Unlock()
	}()
	cast.Stop()
}

// StartOffensiveFollowTicker launches the 500 ms offensive-follow recheck
// loop on q, the owner's queue, and returns the func the caller stops it
// with on despawn.
func (s *Summon) StartOffensiveFollowTicker(q *sim.Queue) (stop func()) {
	return q.Every(summonOffensiveFollowTick, s.recheckOffensiveFollow).Stop
}

// recheckOffensiveFollow re-evaluates only the in-flight attack/cast
// offensive follow every 500 ms, the follow task's own cadence, which runs
// independently of the shared 1 s AI think tick. That follow task manages
// movement only and has no attack/cast
// execution path, so this deliberately calls RecheckOffensiveFollow
// directly rather than the full thinkAttackLocked/thinkCastLocked — reusing
// those would also re-run DoAttack/Cast on this 500 ms cadence once a
// summon is already in range, doubling its attack/cast rate for any weapon
// or cast fast enough to clear its cooldown inside 500 ms. Attack/cast
// execution, friendly follow, and idle all stay on the shared 1 s Think
// cadence.
func (s *Summon) recheckOffensiveFollow() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.actor.DenyAIAction() {
		return
	}

	target := s.current.target
	var attackRange int
	switch s.current.kind {
	case IntentionAttack:
		attackRange = s.actor.PhysicalAttackRange()
	case IntentionCast:
		if s.cast == nil {
			return
		}
		attackRange = s.cast.Range(s.current.skill)
	default:
		return
	}

	// A shift-held intention never armed a follow task to run.
	if s.current.shift {
		return
	}
	if s.targetLost(target) {
		// The follow task stops while the summon swings or casts: the
		// swing's or cast's end finds the loss instead.
		if !s.attack.AttackingNow() && (s.cast == nil || !s.cast.CastingNow()) {
			s.followTargetLostLocked(target)
		}
		return
	}

	_, err := s.move.RecheckOffensiveFollow(target, attackRange)
	move.TraceError(&s.log, s.actor.ObjectID(), "follow recheck", err)
}

// Think advances the current summon intention once. Any movement error is
// traced through SetLogger — Think's own callers (the periodic AI task) have
// no per-actor error path of their own.
func (s *Summon) Think() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.current.kind == IntentionIdle && !s.busyLocked() {
		s.runNextLocked()
	}
	// The periodic think stands in for the friendly follow task, which
	// drops follow mode once it loses its target. A shift-held follow never
	// armed one.
	if s.current.kind == IntentionFollow && !s.current.shift && !s.actor.DenyAIAction() &&
		s.followTargetLostLocked(s.current.target) {
		return
	}
	s.thinkLocked()
}

// FinishedAttack runs the queued intention once a swing ends, replacing the
// attack. With none queued, the current intention carries on, except an
// attack the summon can no longer act on, or on a target it cannot keep
// attacking: then the summon goes idle and reports true: following follow
// when it is non-nil (as FollowInstead), otherwise standing still (as
// TryToIdle). The idle is decided and applied under one hold of mu, as in
// FinishedCasting.
func (s *Summon) FinishedAttack(follow attackable.Combatant) (idled bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.runNextLocked() {
		s.thinkLocked()
		return false
	}
	if s.current.kind != IntentionAttack ||
		(!s.actor.DenyAIAction() && canKeepAttacking(s.actor, s.current.target)) {
		s.thinkLocked()
		return false
	}
	if follow != nil {
		s.followInsteadLocked(follow)
	} else {
		s.idleLocked()
	}
	return true
}

// FinishedCasting runs the queued intention once a cast ends. With none
// queued, it resumes the attack the cast replaced, or else goes idle and
// reports true: following follow when it is non-nil (as FollowInstead),
// otherwise standing still (as TryToIdle). The idle is decided and applied
// under one hold of mu, so a Betray TryToAttack from the caster's queue lands
// either before it (and is resumed as the attack) or after it (and replaces
// the idle), never between the two.
func (s *Summon) FinishedCasting(follow attackable.Combatant) (idled bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.finishedCastingLocked(follow)
}

// CastStopped is FinishedCasting for a cast stopped before it completed. A
// cast AbortAll stopped moves nothing on and reports handled false. A cast
// AbortAllForEffect stopped drops the queued intention and resumes only an
// attack the cast replaced, then reports handled false as well: the stop of
// the attack cycle that precedes it already sent the summon idle while its
// cast was in flight, and the effect's caller sends it idle again.
//
// A queued cast is dropped rather than started: a stopped cast is reported
// to the AI before its casting flag clears, so the queued cast's think
// still sees a cast in flight and idles instead. Only a cast that completes
// clears the flag first, so FinishedCasting still starts the queued cast.
func (s *Summon) CastStopped(follow attackable.Combatant) (idled, handled bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.aborting > 0 {
		return false, false
	}
	if s.effectAborting > 0 {
		s.next = intention{}
		if s.current.kind == IntentionIdle && s.previous.kind == IntentionAttack {
			s.setCurrentLocked(s.previous)
			s.thinkLocked()
		}
		return false, false
	}
	if s.next.kind == IntentionCast {
		s.setCurrentLocked(s.next)
		s.idleOrFollowLocked(follow)
		return true, true
	}
	return s.finishedCastingLocked(follow), true
}

func (s *Summon) finishedCastingLocked(follow attackable.Combatant) (idled bool) {
	if s.runNextLocked() {
		s.thinkLocked()
		return false
	}
	if s.current.kind != IntentionIdle {
		return false
	}
	if s.previous.kind == IntentionAttack {
		s.setCurrentLocked(s.previous)
		s.thinkLocked()
		return false
	}
	s.idleOrFollowLocked(follow)
	return true
}

// idleOrFollowLocked follows follow when it is non-nil, otherwise stands
// the summon still.
func (s *Summon) idleOrFollowLocked(follow attackable.Combatant) {
	if follow != nil {
		s.followInsteadLocked(follow)
	} else {
		s.idleLocked()
	}
}

// goIdleLocked sends the summon idle: one that follows its owner goes back
// to following it, any other stops where it is.
func (s *Summon) goIdleLocked() {
	s.idleOrFollowLocked(s.actor.GoneIdle())
}

// runNextLocked makes the queued intention current, if there is one.
func (s *Summon) runNextLocked() bool {
	if s.next.kind == IntentionIdle {
		return false
	}
	s.setCurrentLocked(s.next)
	return true
}

// setCurrentLocked makes in the current intention, remembering the one it
// replaces and dropping the queued one.
func (s *Summon) setCurrentLocked(in intention) {
	s.previous = s.current
	s.current = in
	s.next = intention{}
}

func (s *Summon) thinkLocked() {
	var err error
	switch s.current.kind {
	case IntentionAttack:
		_, err = s.thinkAttackLocked()
	case IntentionFollow:
		_, err = s.thinkFollowLocked()
	case IntentionCast:
		_, err = s.thinkCastLocked()
	case IntentionPickUp:
		err = s.thinkPickUpLocked()
	case IntentionInteract:
		s.thinkInteractLocked()
	}
	move.TraceError(&s.log, s.actor.ObjectID(), "think", err)
}

func (s *Summon) thinkAttackLocked() (bool, error) {
	if s.actor.DenyAIAction() {
		s.goIdleLocked()
		return false, nil
	}

	target := s.current.target
	if s.thinkTargetLostLocked(target) {
		return false, nil
	}

	if following, held, err := s.offensiveFollowLocked(target, s.actor.PhysicalAttackRange()); following || held {
		return following, err
	}

	if s.busyLocked() {
		return false, nil
	}

	s.move.Stop()
	// The owner is told a sight or peace-zone refusal, once per think.
	if refusesAttack(s.attack, target) {
		s.goIdleLocked()
		return false, nil
	}

	s.attack.DoAttack(target)
	return true, nil
}

func (s *Summon) thinkCastLocked() (bool, error) {
	if s.actor.DenyAIAction() || s.cast == nil || s.cast.Disabled() {
		s.goIdleLocked()
		return false, nil
	}

	target := s.current.target
	ref := s.current.skill
	if s.thinkTargetLostLocked(target) {
		return false, nil
	}

	if !s.cast.CanAttempt(target, ref) {
		return false, nil
	}

	if following, held, err := s.offensiveFollowLocked(target, s.cast.Range(ref)); following || held {
		return following, err
	}

	if s.cast.StopsMovement(ref) {
		s.move.Stop()
		if target.ObjectID() != s.actor.ObjectID() {
			s.actor.SetHeadingTo(target)
		}
	}

	if !s.cast.CanCastPlayable(target, ref, s.current.ctrl) {
		if target.ObjectID() != s.actor.ObjectID() {
			s.actor.BroadcastMoveToPawn(target)
		}
		s.goIdleLocked()
		return false, nil
	}

	s.cast.Cast(target, ref)
	s.current = intention{kind: IntentionIdle}
	return true, nil
}

func (s *Summon) thinkFollowLocked() (bool, error) {
	if s.actor.DenyAIAction() {
		return false, nil
	}
	// A shift-held follow keeps the intention without following.
	if s.current.shift {
		s.move.CancelFollow()
		return false, nil
	}

	// A target already lost waits for the next periodic think to drop the
	// follow (see Think): the follow task first runs after the follow
	// starts, once a teleport has refreshed what the summon knows.
	target := s.current.target
	if s.targetLost(target) {
		return false, nil
	}

	if handled, err := s.followThroughBoatEntranceLocked(target); handled {
		return true, err
	}
	_, err := s.move.MaybeStartFriendlyFollow(target, summonFollowOffset)
	return true, err
}

func (s *Summon) busyLocked() bool {
	return s.attack.BowCoolingDown() || s.attack.AttackingNow() || (s.cast != nil && s.cast.CastingNow())
}

// AttackingNow reports whether this summon's own attack cycle is currently
// in flight.
func (s *Summon) AttackingNow() bool {
	return s.attack != nil && s.attack.AttackingNow()
}

// offensiveFollowLocked closes in on target for an attack or cast in reach
// at attackRange. following reports a chase under way, which the intention
// waits out. A shift-held intention never walks: held reports target out of
// reach, and the summon has gone idle instead.
func (s *Summon) offensiveFollowLocked(target attackable.Combatant, attackRange int) (following, held bool, err error) {
	if s.current.shift {
		if !s.move.HoldOffensiveFollow(target, attackRange) {
			return false, false, nil
		}
		s.goIdleLocked()
		return false, true, nil
	}
	following, err = s.move.MaybeStartOffensiveFollow(target, attackRange)
	return following, false, err
}

// targetLost applies the generic target-lost rule, which a summon keeps:
// only a nil or no-longer-known target counts as lost. Death (true or fake)
// is not a loss condition here: a dead target keeps the attack/follow
// intention until it despawns.
func (s *Summon) targetLost(target attackable.Combatant) bool {
	return target == nil || !s.actor.Knows(target)
}

// thinkTargetLostLocked reports whether an attack or cast think lost its
// target. A lost target turns following the owner back on and sends the
// summon idle, so it heads back to its owner.
func (s *Summon) thinkTargetLostLocked(target attackable.Combatant) bool {
	if !s.targetLost(target) {
		return false
	}
	s.actor.SetFollowOwner(true)
	s.goIdleLocked()
	return true
}

// followTargetLostLocked reports whether a follow task lost its target. A
// lost target turns following the owner off and sends the summon idle where
// it stands.
func (s *Summon) followTargetLostLocked(target attackable.Combatant) bool {
	if !s.targetLost(target) {
		return false
	}
	s.actor.SetFollowOwner(false)
	s.goIdleLocked()
	return true
}
