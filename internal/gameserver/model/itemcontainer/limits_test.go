package itemcontainer

import "math"

// fixedLimits is an inventory owner whose limits never change.
type fixedLimits struct{ slots, weight int }

func (l fixedLimits) InventoryLimit() int { return l.slots }
func (l fixedLimits) WeightLimit() int    { return l.weight }

func slotLimitOf(n int) fixedLimits   { return fixedLimits{slots: n, weight: math.MaxInt32} }
func weightLimitOf(n int) fixedLimits { return fixedLimits{slots: math.MaxInt32, weight: n} }
