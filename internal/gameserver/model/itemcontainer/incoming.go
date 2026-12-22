package itemcontainer

import (
	"math"

	"github.com/fatal10110/acis_golang/shared/model/item"
)

// Stacks finds the stack of an item id that units arriving at a holder join:
// a container, or an inventory Exchange holds locked.
type Stacks interface {
	ItemByTemplateID(templateID int32) *item.Instance
}

// Incoming sums, per item id, the units one transfer adds to a receiver's
// stacks, so that rows landing on the same stack are judged together. Only
// items that stack belong in it. A negative count is units the transfer
// takes from the receiver's stack before adding any.
//
// A stack saturates at the largest int32 and loses what is past it, so a
// transfer checks Fits before its first move and refuses as a whole. The
// check holds against every other transfer only while the caller keeps the
// receiver's operation hold or lock through the moves. Units that reach the
// receiver outside one (rewards) can land in between: the stack ends at the
// same count as if they had landed after the transfer.
type Incoming map[int32]int64

// Add counts count more units of the stacking item templateID.
func (in Incoming) Add(templateID int32, count int) {
	in[templateID] += int64(count)
}

// Fits reports whether every stack of to still counts within the largest
// int32 once its units have joined it.
func (in Incoming) Fits(to Stacks) bool {
	for templateID, units := range in {
		if held := to.ItemByTemplateID(templateID); held != nil {
			units += int64(held.CountValue())
		}
		if units > math.MaxInt32 {
			return false
		}
	}
	return true
}
