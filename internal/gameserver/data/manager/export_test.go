package manager

import "github.com/fatal10110/acis_golang/internal/gameserver/task"

// SlotID returns the id of the spawn slot named name (see Slots); ok is
// false when no slot has that name.
func (n *Npcs) SlotID(name string) (id task.SlotID, ok bool) {
	for id, got := range n.Slots() {
		if got == name {
			return id, true
		}
	}
	return 0, false
}
