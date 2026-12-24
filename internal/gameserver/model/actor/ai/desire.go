package ai

import (
	"math"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/attackable"
)

// Desire is a weighted request for one Action an actor's AI might take
// next: the action, a weight used to rank it against every other pending
// Desire in a DesireQueue, and the time it was queued.
//
// A single actor typically holds several Desires at once (e.g. one attack
// per creature it is threatened by); DesireQueue.Peek resolves that set down
// to the one Desire with the highest weight.
type Desire struct {
	Action   Action
	Weight   float64
	QueuedAt time.Time
}

// Kind returns the kind of d's action, IntentionIdle for the zero Desire.
func (d Desire) Kind() Intention { return kindOf(d.Action) }

// FinalTarget returns the creature d's action is aimed at, nil for an action
// aimed at none.
func (d Desire) FinalTarget() attackable.Combatant { return finalTarget(d.Action) }

// addWeight raises d's weight by delta, capped at the largest representable
// float64 so repeated merges can never overflow to infinity.
func (d *Desire) addWeight(delta float64) {
	d.Weight = math.Min(d.Weight+delta, math.MaxFloat64)
}
