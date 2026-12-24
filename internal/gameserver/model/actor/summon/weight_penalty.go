package summon

import "github.com/fatal10110/acis_golang/shared/skill/creaturestat"

// Weight-penalty bands a pet enters as its carried weight nears its limit,
// from none to fully overloaded. The speed and regeneration finals of the
// creaturestat package apply the multipliers of each band.
const (
	weightPenaltyNone = iota
	weightPenaltyLevel1
	weightPenaltyLevel2
	weightPenaltyLevel3
	weightPenaltyLevel4
)

// InventoryLimit returns how many item stacks a pet may carry; a servitor
// carries none.
func (a *Actor) InventoryLimit() int {
	if a.pet == nil || a.pet.config == nil {
		return 0
	}
	return a.pet.config.InventorySlots
}

// WeightLimit returns how much weight a pet may carry right now: its CON-
// and config-derived base through its weightLimit stat, so a buff raising
// it takes effect at once. A servitor carries nothing and has no limit.
func (a *Actor) WeightLimit() int {
	if a.pet == nil || a.pet.config == nil {
		return 0
	}
	return creaturestat.SummonWeightLimit(summonChain{a}, summonStatActor{a}, a.pet.config.BaseWeightLimit(a.CON()), a.ConditionActor())
}

// WeightPenalty returns this summon's current weight-penalty band, 0 when
// it carries under half its weight limit. A servitor stays at 0.
func (a *Actor) WeightPenalty() int {
	if a.pet == nil {
		return 0
	}
	return int(a.pet.weightPenalty.Load())
}

// refreshWeightPenalty recomputes a pet's weight-penalty band from its
// carried weight and weight limit. A band change re-times the movement and
// republishes the pet's status once. A pet with no weight limit keeps its
// band, and a servitor carries nothing.
func (a *Actor) refreshWeightPenalty() {
	if a.storeWeightPenalty() {
		a.refreshMoveSpeed()
		a.BroadcastStatus()
	}
}

// settleWeightPenalty gives a pet just built around a restored inventory
// the band its load puts it in. Nothing has seen the pet yet, so nothing
// is republished: its first PetInfo carries the band's speed.
func (a *Actor) settleWeightPenalty() {
	a.storeWeightPenalty()
}

// storeWeightPenalty stores the band the pet's current load gives and
// reports whether it changed.
func (a *Actor) storeWeightPenalty() bool {
	inv := a.PetInventory()
	if inv == nil {
		return false
	}
	a.pet.weightPenaltyMu.Lock()
	defer a.pet.weightPenaltyMu.Unlock()
	limit := a.WeightLimit()
	if limit <= 0 {
		return false
	}
	ratio := (float64(inv.TotalWeight()) - creaturestat.SummonWeightPenalty(summonChain{a}, summonStatActor{a}, a.ConditionActor())) / float64(limit)
	band := int32(weightPenaltyLevel4)
	switch {
	case ratio < .5:
		band = weightPenaltyNone
	case ratio < .666:
		band = weightPenaltyLevel1
	case ratio < .8:
		band = weightPenaltyLevel2
	case ratio < 1:
		band = weightPenaltyLevel3
	}
	return a.pet.weightPenalty.Swap(band) != band
}
