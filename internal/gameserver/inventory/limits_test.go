package inventory

import "math"

// slotLimitOf is an inventory owner with a fixed slot limit and no weight
// limit worth reaching.
type slotLimitOf int

func (l slotLimitOf) InventoryLimit() int { return int(l) }
func (slotLimitOf) WeightLimit() int      { return math.MaxInt32 }
