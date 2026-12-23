package itemcontainer

// SlotsTaken is how many slots count units of the item templateID take on
// arrival at to: one per unit of an item that does not stack, one for a stack
// to does not hold yet, none for a stack it does. A nil to holds no stack.
func SlotsTaken(to Stacks, templateID int32, stackable bool, count int) int {
	switch {
	case !stackable:
		return count
	case to != nil && to.ItemByTemplateID(templateID) != nil:
		return 0
	default:
		return 1
	}
}
