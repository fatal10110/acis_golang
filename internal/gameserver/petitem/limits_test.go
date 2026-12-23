package petitem

import "math"

// slotLimitOf is an inventory owner with a fixed slot limit and no weight
// limit worth reaching.
type slotLimitOf int

func (l slotLimitOf) InventoryLimit() int { return int(l) }
func (slotLimitOf) WeightLimit() int      { return math.MaxInt32 }

// weightLimitOf is an inventory owner with a fixed weight limit and no slot
// limit worth reaching.
type weightLimitOf int

func (weightLimitOf) InventoryLimit() int { return math.MaxInt32 }
func (l weightLimitOf) WeightLimit() int  { return int(l) }
