package ai

import (
	"sync"

	"github.com/rs/zerolog"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/attackable"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/move"
)

// PlayerAttackActor is the actor state used by the player physical-attack
// intention loop.
type PlayerAttackActor interface {
	attackable.Combatant
	CastingNow() bool
	DenyAIAction() bool
	Knows(attackable.Combatant) bool
	PhysicalAttackRange() int
	Standing() bool
	// RefuseAttackTarget tells the player an attack target was refused
	// (TARGET_IS_INCORRECT).
	RefuseAttackTarget()
}

// PlayerMoveController is the movement a player's attack intention drives.
type PlayerMoveController interface {
	MoveController
	// HoldOffensiveFollow reports whether target is out of attackRange plus
	// both footprints, without walking toward it.
	HoldOffensiveFollow(target attackable.Combatant, attackRange int) bool
}

// PlayerAttack drives one player's physical-attack intention: closing
// distance on a target and re-attacking it until it dies, is lost, or the
// player cancels.
//
// mu serializes the whole decision in thinkLocked, not just the target
// field. Start, Think and the movement/attack hooks run on the player's
// queue, but an effect another actor lands (AbortAll from a stun) stops this
// intention from that actor's queue (ActionsStopRequested → tryToIdle →
// Stop). Locking only the target read would let two goroutines both observe
// AttackingNow()==false and both reach DoAttack — a logic race on the
// compound decision that -race can't see, since each individual field
// access would still be individually synchronized.
type PlayerAttack struct {
	actor  PlayerAttackActor
	move   PlayerMoveController
	attack AttackController
	log    zerolog.Logger

	mu sync.Mutex
	// target is the current attack intention, nil when the current
	// intention is not an attack.
	target attackable.Combatant
	// shift is the intention's shift modifier: an attack held with shift
	// never walks, and goes idle once target is out of reach.
	shift bool
	// deferred marks target as the next intention behind the cast in flight:
	// it was requested mid-cast, is not thought until the cast ends, and
	// ResumeAfterCast runs it then.
	deferred bool
	// next, held with nextShift, is an attack queued as the next intention
	// behind a swing, a bow reuse or a cast: requested mid-swing, or the
	// current attack re-queued by a think that found the actor busy. target
	// stays the current intention until the swing or reuse ends and runs
	// next; dropping only the next intention leaves target current.
	next      attackable.Combatant
	nextShift bool
}

// NewPlayerAttack builds an idle player attack intention loop.
func NewPlayerAttack(actor PlayerAttackActor, move PlayerMoveController, attack AttackController) *PlayerAttack {
	return &PlayerAttack{actor: actor, move: move, attack: attack}
}

// SetLogger sets the logger that traces a movement error (a zero speed, an
// overlong duration) surfaced from a hook with no caller left to return it
// to. The zero value discards it.
func (p *PlayerAttack) SetLogger(log zerolog.Logger) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.log = log
}

// Start sets target as the attack intention, held with shift or not, and
// evaluates it once. It reports false when the caller should report the action
// as failed (the actor is disabled, sitting, the target is lost, the actor is
// still mid-swing or mid-cast, or the attack was otherwise rejected) and true
// when the attack was accepted — either a swing just started, or the actor has
// begun closing distance and will attack once it arrives. A shift-held attack
// on a target out of reach goes idle instead of closing distance, and reports
// false.
//
// A target the playable attack gate refuses is reported to the player and
// leaves the current intention untouched. The gate runs only when the
// request is neither denied nor deferred behind a swing or cast, the order
// the deny and busy checks take ahead of it. A request made mid-cast or
// mid-swing is waited out without being thought: no gate, no approach, until
// the cast or swing ends.
func (p *PlayerAttack) Start(target attackable.Combatant, shift bool) bool {
	return p.start(target, shift, true)
}

// StartIntention runs an attack already accepted as the next intention.
// The playable target gate belongs to the original request, before queuing.
func (p *PlayerAttack) StartIntention(target attackable.Combatant, shift bool) bool {
	return p.start(target, shift, false)
}

func (p *PlayerAttack) start(target attackable.Combatant, shift, request bool) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if request && p.gateRefusesLocked(target) {
		p.actor.RefuseAttackTarget()
		return false
	}
	if p.actor.CastingNow() {
		p.target, p.shift = target, shift
		p.deferred = true
		p.dropNextLocked()
		return false
	}
	if p.attack.AttackingNow() {
		// The request is the next intention; the attack the swing is for
		// stays current until it ends. An attack waiting on a cast was a
		// next intention too, which this one replaces.
		if p.deferred {
			p.target, p.shift, p.deferred = nil, false, false
		}
		p.queueLocked(target, shift)
		return false
	}
	p.target, p.shift = target, shift
	p.deferred = false
	p.dropNextLocked()
	accepted, _, err := p.thinkLocked(false)
	move.TraceError(&p.log, p.actor.ObjectID(), "attack start", err)
	return accepted
}

// RefuseTarget runs the playable attack gate Start runs for target, without
// changing any intention. When the gate refuses, it tells the player and
// reports true: the caller answers ActionFailed and keeps every intention it
// holds, the way a refused attack leaves the current one in place. Callers
// that drop other intentions for a new attack check this first.
func (p *PlayerAttack) RefuseTarget(target attackable.Combatant) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.gateRefusesLocked(target) {
		return false
	}
	p.actor.RefuseAttackTarget()
	return true
}

// gateRefusesLocked reports whether the playable attack gate refuses target.
// A denied request, or one deferred behind a cast or swing, is not gated
// yet: the deny and busy checks come first.
func (p *PlayerAttack) gateRefusesLocked(target attackable.Combatant) bool {
	return !p.actor.DenyAIAction() && !p.actor.CastingNow() && !p.attack.AttackingNow() && refusesPlayableTarget(p.actor, target)
}

// ResumeAfterCast runs an attack intention that was requested while casting.
// It reports whether such an intention was waiting, and whether running it
// is answered with ActionFailed. A cast that was stopped still counts as in
// flight while its end runs the attack: in reach, the attack waits as if
// for a cast and is answered with ActionFailed, swinging nothing; out of
// reach, the approach starts as usual.
func (p *PlayerAttack) ResumeAfterCast(stopped bool) (resumed, actionFailed bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.deferred {
		return false, false
	}
	p.deferred = false
	_, actionFailed, err := p.thinkLocked(stopped)
	move.TraceError(&p.log, p.actor.ObjectID(), "attack after stopped cast", err)
	return true, actionFailed
}

// ReplaceWithCast records a CAST intention taking the attack's place, current
// or queued behind a cast: a skill request that starts now, or one queued
// behind the cast in flight. The attack is dropped: a finished
// nextActionAttack skill attacks its own final target (AttackAfterCast), not
// the one it replaced. Movement is left alone: the cast owns it.
func (p *PlayerAttack) ReplaceWithCast() {
	p.Replace()
}

// QueueCastBehindSwing records a CAST intention queued as the next
// intention behind the swing in flight. It replaces the attack queued as
// the next intention, if any, and an attack waiting on a cast, which is a
// next intention too. The current attack, the one the swing is for, stays
// current until the swing ends, when the queued cast replaces it; dropping
// the queued cast before then (DropQueued) leaves it current, re-thought at
// the swing's end like any attack with nothing queued behind it.
func (p *PlayerAttack) QueueCastBehindSwing() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.deferred {
		p.target, p.shift, p.deferred = nil, false, false
	}
	p.dropNextLocked()
}

// AttackAfterCast makes target the attack intention once a nextActionAttack
// skill cast on it ends, or is refused at its cost and condition checks, held
// with the cast's own shift modifier, and thinks it once, reporting whether
// that is answered with ActionFailed. The caller has already checked that
// target may be attacked without force. Like any intention the AI sets itself,
// it skips the playable attack gate a player's own attack request runs. A
// stopped cast still counts as in flight for that think, as ResumeAfterCast
// describes.
func (p *PlayerAttack) AttackAfterCast(target attackable.Combatant, shift, stopped bool) (actionFailed bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.target, p.shift = target, shift
	p.deferred = false
	p.dropNextLocked()
	_, actionFailed, err := p.thinkLocked(stopped)
	move.TraceError(&p.log, p.actor.ObjectID(), "attack after cast", err)
	return actionFailed
}

// HasNext reports whether an attack is the next intention: one queued
// behind a swing, a bow reuse or a cast, or one requested mid-cast that
// waits for the cast to end.
func (p *PlayerAttack) HasNext() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.next != nil || p.deferred
}

// Stop clears the attack intention and stops any movement toward it.
func (p *PlayerAttack) Stop() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.stopLocked()
}

// Target returns the current attack target, or nil if idle. An attack
// queued behind a swing or bow reuse is not current until it ends.
func (p *PlayerAttack) Target() attackable.Combatant {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.target
}

// Think re-evaluates the current attack intention once. Safe to call from
// a movement-arrived, attack-finished or cast-finished hook as well as from
// Start. It reports whether the think is answered with ActionFailed: the
// intention went idle (the actor can't act, is sitting, lost the target, or
// can't attack it once in range), or the actor is still busy with a swing, a
// bow reuse or a cast and the attack waits for it. An attack waiting on a
// cast is not current and is not thought. Any movement error is traced
// through SetLogger — Think's own callers are void hooks with no return path
// of their own.
func (p *PlayerAttack) Think() (actionFailed bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.deferred {
		return false
	}
	_, actionFailed, err := p.thinkLocked(false)
	move.TraceError(&p.log, p.actor.ObjectID(), "attack think", err)
	return actionFailed
}

// FinishedAttack re-thinks the attack once a swing ends and reports whether
// that is answered with ActionFailed. An attack queued behind the swing (a
// request made mid-swing, or a think that found the swing in flight)
// becomes current and runs, whatever its target. With nothing queued, the
// current attack goes on only against a target the player can keep
// attacking; against any other it goes idle silently, without an
// ActionFailed. An attack waiting on a cast is not current and is not
// thought.
func (p *PlayerAttack) FinishedAttack() (actionFailed bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.deferred {
		return false
	}
	if !p.promoteNextLocked() {
		if p.target == nil {
			return false
		}
		if !canKeepAttacking(p.actor, p.target) {
			p.stopLocked()
			return false
		}
	}
	_, actionFailed, err := p.thinkLocked(false)
	move.TraceError(&p.log, p.actor.ObjectID(), "finished attack", err)
	return actionFailed
}

// Replace drops the attack intention for another one that takes its place,
// leaving any walk under way to the new intention.
func (p *PlayerAttack) Replace() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.target, p.shift = nil, false
	p.deferred = false
	p.dropNextLocked()
}

// DropQueued drops the attack queued as the next intention behind a swing,
// bow reuse or cast, keeping the current one: the end of the swing re-thinks
// it only against a target the player can keep attacking.
func (p *PlayerAttack) DropQueued() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.dropNextLocked()
}

// ThinkQueued runs the attack queued as the next intention behind the
// actor's swing, bow reuse or cast, as the end of a bow shot does: it
// becomes current and is thought. With none queued nothing happens. It
// reports whether the think is answered with ActionFailed.
func (p *PlayerAttack) ThinkQueued() (actionFailed bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.deferred || !p.promoteNextLocked() {
		return false
	}
	_, actionFailed, err := p.thinkLocked(false)
	move.TraceError(&p.log, p.actor.ObjectID(), "queued attack", err)
	return actionFailed
}

// thinkLocked runs the full attack-intention decision and reports whether a
// swing started or the approach began (accepted) and whether the think is
// answered with ActionFailed. Callers hold mu for its entire body so a
// concurrent Start/Think can't interleave with it and reach DoAttack twice
// for the same swing.
//
// The first gate is the AI-action one, not the attack one: a flying or
// fake-dead actor still closes distance first and only fails the attack
// once in range, through CanAttack. Only once in range and stopped does a
// swing, bow reuse or cast in flight hold the attack: it stays current,
// becomes the next intention too, replacing an attack queued there, and is
// answered with ActionFailed. A
// shift-held attack out of reach goes idle with ActionFailed, not walking.
// castStopping counts a cast whose stop is still being reported as in
// flight.
func (p *PlayerAttack) thinkLocked(castStopping bool) (accepted, actionFailed bool, err error) {
	if p.target == nil {
		return false, false, nil
	}
	p.dropNextLocked()

	if p.actor.DenyAIAction() || !p.actor.Standing() || p.targetLost(p.target) {
		p.stopLocked()
		return false, true, nil
	}

	if p.shift {
		// A shift-held attack never walks: out of reach, it goes idle.
		if p.move.HoldOffensiveFollow(p.target, p.actor.PhysicalAttackRange()) {
			p.stopLocked()
			return false, true, nil
		}
	} else {
		following, err := p.move.MaybeStartOffensiveFollow(p.target, p.actor.PhysicalAttackRange())
		if following {
			return true, false, err
		}
		move.TraceError(&p.log, p.actor.ObjectID(), "attack chase", err)
	}

	p.move.Stop()

	if p.attack.BowCoolingDown() || p.attack.AttackingNow() || p.actor.CastingNow() || castStopping {
		p.queueLocked(p.target, p.shift)
		return false, true, nil
	}

	if refusesAttack(p.attack, p.target) {
		p.stopLocked()
		return false, true, nil
	}

	p.attack.DoAttack(p.target)
	return true, false, nil
}

// attackRefuser is the optional AttackController capability that refuses an
// attack as CanAttack does and tells the player why when the reason is one
// the player is told of.
type attackRefuser interface {
	RefuseAttack(attackable.Combatant) bool
}

// refusesAttack runs ctrl's attack gate for a think about to swing at target,
// telling the player a told-of refusal once per think.
func refusesAttack(ctrl AttackController, target attackable.Combatant) bool {
	if r, ok := ctrl.(attackRefuser); ok {
		return r.RefuseAttack(target)
	}
	return !ctrl.CanAttack(target)
}

func (p *PlayerAttack) stopLocked() {
	p.target, p.shift = nil, false
	p.deferred = false
	p.dropNextLocked()
	p.move.Stop()
}

// queueLocked makes an attack on target, held with shift, the next
// intention, replacing any attack queued there.
func (p *PlayerAttack) queueLocked(target attackable.Combatant, shift bool) {
	p.next, p.nextShift = target, shift
}

// dropNextLocked drops the attack queued as the next intention, if any.
func (p *PlayerAttack) dropNextLocked() {
	p.next, p.nextShift = nil, false
}

// promoteNextLocked makes the attack queued as the next intention current,
// reporting whether one was queued.
func (p *PlayerAttack) promoteNextLocked() bool {
	if p.next == nil {
		return false
	}
	p.target, p.shift = p.next, p.nextShift
	p.dropNextLocked()
	return true
}

func (p *PlayerAttack) targetLost(target attackable.Combatant) bool {
	if target == nil {
		return true
	}
	// A fake-dead target is still there to attack; only a dead one is lost.
	if target.Dead() {
		return true
	}
	return !p.actor.Knows(target)
}
