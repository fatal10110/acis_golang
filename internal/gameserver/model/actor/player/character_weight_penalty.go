package player

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/event"
	"github.com/fatal10110/acis_golang/shared/skill/creaturestat"
)

// WeightLimit returns the current stat-modified carrying limit.
func (c *Character) WeightLimit() int {
	return creaturestat.PlayerWeightLimit(c.statChain(), c.statFacts(), c.rules().WeightLimitMultiplier, c.ConditionActor())
}

// CurrentWeight returns the attached inventory's current carried weight.
func (c *Character) CurrentWeight() int {
	if c == nil || c.Inventory() == nil {
		return 0
	}
	return c.Inventory().TotalWeight()
}

// RefreshWeightPenalty updates the overload band and notifies the runtime only
// when it changes. It runs from several queues: penaltyMu holds from the
// weight read to the speed hand-off, so an older weight never lands after a
// newer one.
func (c *Character) RefreshWeightPenalty() {
	if c == nil || c.Inventory() == nil {
		return
	}
	if c.refreshWeightPenalty() {
		c.emit(event.WeightPenaltyChanged{})
	}
}

// refreshWeightPenalty is RefreshWeightPenalty without the change event,
// reporting whether the band changed.
func (c *Character) refreshWeightPenalty() bool {
	c.penaltyMu.Lock()
	defer c.penaltyMu.Unlock()
	limit := c.WeightLimit()
	if limit <= 0 {
		return false
	}
	penalty := weightPenaltyBand(c.CurrentWeight(), creaturestat.PlayerWeightAllowance(c.statChain(), c.statFacts(), c.ConditionActor()), limit)
	c.stateMu.Lock()
	changed := c.weightPenalty != penalty
	c.weightPenalty = penalty
	c.stateMu.Unlock()
	if changed {
		c.refreshMoveSpeed()
	}
	return changed
}

// WeightPenalty returns the current overload band ordinal.
func (c *Character) WeightPenalty() int {
	c.stateMu.RLock()
	defer c.stateMu.RUnlock()
	return c.weightPenalty
}

// weightPenaltySpeedMultiplier is what the character's weight penalty leaves
// of its move speed.
func (c *Character) weightPenaltySpeedMultiplier() float64 {
	return creaturestat.PlayerWeightSpeedMultiplier(c.WeightPenalty())
}

func (c *Character) weightPenaltyRegenMultiplier() float64 {
	switch c.WeightPenalty() {
	case 1, 2, 3:
		return .5
	case 4:
		return .1
	default:
		return 1
	}
}

// weightPenaltyBand is the overload band (0 to 4) of weight carried against
// limit once allowance, the untruncated weight the bands ignore, is taken off.
func weightPenaltyBand(weight int, allowance float64, limit int) int {
	switch ratio := (float64(weight) - allowance) / float64(limit); {
	case ratio < .5:
		return 0
	case ratio < .666:
		return 1
	case ratio < .8:
		return 2
	case ratio < 1:
		return 3
	}
	return 4
}
