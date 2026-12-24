package ai

import (
	"slices"
	"sync"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/attackable"
	"github.com/fatal10110/acis_golang/shared/model/skill"
)

// maxDesires bounds how many concurrent candidate Desires a DesireQueue can
// hold, so a long-lived or very busy actor can't accumulate an unbounded
// number of queued requests.
const maxDesires = 50

// DesireQueue is a concurrency-safe, weight-ranked collection of an actor's
// pending Desires.
//
// mu guards desires. An attacker's hit queues an attack desire from the
// attacker's queue (AddAttackDesire) while the owner's AI ranks them.
//
// A nil queue is an empty one: it holds no desire and every method but
// AddOrUpdate reads nothing from it and changes nothing.
type DesireQueue struct {
	mu      sync.RWMutex
	desires []Desire
}

// NewDesireQueue returns an empty DesireQueue.
func NewDesireQueue() *DesireQueue {
	return &DesireQueue{}
}

// AddOrUpdate adds desire, whose Action must be set, to the queue. If a
// queued Desire already requests the same action, desire's weight is folded
// into that entry in place and desire itself is discarded, so a repeated
// request accumulates weight instead of growing the queue. Otherwise desire
// is appended, unless the queue is already at its capacity, in which case it
// is silently dropped.
func (q *DesireQueue) AddOrUpdate(desire Desire) {
	q.mu.Lock()
	defer q.mu.Unlock()

	merged := false
	for i := range q.desires {
		if d := &q.desires[i]; d.Action.requests(desire.Action) {
			d.addWeight(desire.Weight)
			merged = true
		}
	}
	if merged || len(q.desires) >= maxDesires {
		return
	}
	q.desires = append(q.desires, desire)
}

// mergeCast folds weight into every queued cast of ref on final, as
// AddOrUpdate folds a repeated cast desire, and reports whether one was
// queued. Nothing is added when none was, and nothing is allocated.
func (q *DesireQueue) mergeCast(final attackable.Combatant, ref skill.Ref, weight float64) bool {
	q.mu.Lock()
	defer q.mu.Unlock()

	merged := false
	for i := range q.desires {
		d := &q.desires[i]
		if cast, ok := d.Action.(CastAction); ok && cast.sameCast(final, ref) {
			d.addWeight(weight)
			merged = true
		}
	}
	return merged
}

// Peek returns a copy of the queued Desire with the highest weight. ok is
// false if the queue is empty. Ties resolve to whichever entry the scan
// reaches first.
func (q *DesireQueue) Peek() (desire Desire, ok bool) {
	if q == nil {
		return Desire{}, false
	}
	q.mu.RLock()
	defer q.mu.RUnlock()

	if len(q.desires) == 0 {
		return Desire{}, false
	}

	best := &q.desires[0]
	for i := range q.desires[1:] {
		if d := &q.desires[i+1]; d.Weight > best.Weight {
			best = d
		}
	}
	return *best, true
}

// DecreaseWeightByType subtracts amount from the weight of every queued
// Desire of the given kind. A Desire whose weight would drop below zero is
// removed from the queue instead of going negative.
func (q *DesireQueue) DecreaseWeightByType(kind Intention, amount float64) {
	if q == nil {
		return
	}
	q.mu.Lock()
	defer q.mu.Unlock()

	q.removeLocked(func(d Desire) bool { return d.Kind() == kind && d.Weight-amount < 0 })
	for i := range q.desires {
		if d := &q.desires[i]; d.Kind() == kind {
			d.Weight -= amount
		}
	}
}

// Remove drops queued Desires of kind aimed at target.
func (q *DesireQueue) Remove(kind Intention, target attackable.Combatant) {
	if q == nil {
		return
	}
	q.mu.Lock()
	defer q.mu.Unlock()

	q.removeLocked(func(d Desire) bool {
		return d.Kind() == kind && sameCombatant(d.FinalTarget(), target)
	})
}

// RemoveKind drops every queued Desire of kind.
func (q *DesireQueue) RemoveKind(kind Intention) {
	if q == nil {
		return
	}
	q.mu.Lock()
	defer q.mu.Unlock()

	q.removeLocked(func(d Desire) bool {
		return d.Kind() == kind
	})
}

// removeLocked drops every queued Desire for which drop returns true.
// Callers hold mu.
func (q *DesireQueue) removeLocked(drop func(Desire) bool) {
	q.desires = slices.DeleteFunc(q.desires, drop)
}

// RemoveRequest drops every queued Desire that requests the same action as
// action, as AddOrUpdate matches them. A nil action drops nothing.
func (q *DesireQueue) RemoveRequest(action Action) {
	if action == nil {
		return
	}
	q.RemoveIf(func(d Desire) bool { return d.Action.requests(action) })
}

// RemoveIf drops every queued Desire for which drop returns true.
func (q *DesireQueue) RemoveIf(drop func(Desire) bool) {
	if q == nil {
		return
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	q.removeLocked(drop)
}

// HasKind reports whether any queued Desire has the given kind.
func (q *DesireQueue) HasKind(kind Intention) bool {
	return q.anyMatch(func(d Desire) bool { return d.Kind() == kind })
}

// Has reports whether a queued Desire requests the same action as action, as
// AddOrUpdate matches them. None matches a nil action.
func (q *DesireQueue) Has(action Action) bool {
	return action != nil && q.anyMatch(func(d Desire) bool { return d.Action.requests(action) })
}

// HoldsFlee reports whether the very desire flee was taken up from is still
// queued: same target, start and distance. A later flee from the same
// target, queued once that desire is gone, starts elsewhere and is another
// one.
func (q *DesireQueue) HoldsFlee(flee FleeAction) bool {
	return q.anyMatch(func(d Desire) bool {
		queued, ok := d.Action.(FleeAction)
		return ok && continues(flee, queued) && queued.Distance == flee.Distance
	})
}

// NonMovingAttack reports whether an attack on target that does not move to
// it is queued.
func (q *DesireQueue) NonMovingAttack(target attackable.Combatant) bool {
	return q.anyMatch(func(d Desire) bool {
		attack, ok := d.Action.(AttackAction)
		return ok && !attack.MoveToTarget && sameCombatant(attack.Target, target)
	})
}

// anyMatch reports whether a queued Desire matches. match runs under the
// queue's read lock and must not call back into the queue.
func (q *DesireQueue) anyMatch(match func(Desire) bool) bool {
	if q == nil {
		return false
	}
	q.mu.RLock()
	defer q.mu.RUnlock()
	return slices.ContainsFunc(q.desires, match)
}

// Len returns the number of Desires currently queued.
func (q *DesireQueue) Len() int {
	if q == nil {
		return 0
	}
	q.mu.RLock()
	defer q.mu.RUnlock()

	return len(q.desires)
}

// Clear drops every queued Desire.
func (q *DesireQueue) Clear() {
	if q == nil {
		return
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	q.desires = nil
}
