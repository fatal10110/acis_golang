package inventory

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/model/itemcontainer"
	"github.com/fatal10110/acis_golang/shared/model/item"
)

// ItemResult is the change set of one Take, Pay or Give, the mutations a
// server rule makes on a player's items: a price, a material, a ticket
// cashed in, a product handed over.
//
// Its Persist is always empty: the container schedules the write of every
// row these change, so a caller has nothing to store. The client is told
// through the inventory's own update queue; any chat line is the caller's.
type ItemResult struct {
	Result
	// Item is the instance taken from, added or joined, nil when nothing
	// changed.
	Item *item.Instance
}

// Take consumes count units of inst out of inv on a server rule's behalf. It
// reports false, taking nothing, when inst is not held in inv or holds fewer
// units. Unlike DestroyItem, the player's own destroy request, it takes an
// item the player may not destroy, such as a quest material.
//
// Take, TakeByTemplateID, Pay, Give and GiveMarked never use the service's
// id allocator, so they work on a service without one, a nil one included.
func (s *Service) Take(inv *itemcontainer.Inventory, inst *item.Instance, count int) (ItemResult, bool) {
	if inv == nil || inst == nil {
		return ItemResult{}, false
	}
	st := inst.Snapshot()
	wasEquipped := st.Equipped() && st.Count == count
	changed := unequipConsumed(inv, inst, wasEquipped)
	taken := inv.DestroyItem(inst, count)
	if taken == nil {
		return ItemResult{}, false
	}
	return ItemResult{Result: Result{EquipmentChanged: wasEquipped, Changed: changed}, Item: taken}, true
}

// TakeByTemplateID is Take on the first instance of templateID inv holds.
func (s *Service) TakeByTemplateID(inv *itemcontainer.Inventory, templateID int32, count int) (ItemResult, bool) {
	if inv == nil {
		return ItemResult{}, false
	}
	return s.Take(inv, inv.ItemByTemplateID(templateID), count)
}

// Pay takes count adena from inv. It reports false, taking nothing, when inv
// holds less; a count of 0 or less takes nothing and reports true, with no
// Item.
func (s *Service) Pay(inv *itemcontainer.Inventory, count int) (ItemResult, bool) {
	if inv == nil {
		return ItemResult{}, false
	}
	paid, ok := inv.PayAdena(count)
	return ItemResult{Item: paid}, ok
}

// Give adds count units of templateID to inv as one instance: they join the
// held stack of a stackable, else make a new instance under an id of nextID,
// which is asked only then. Item is nil, with nextID's error if that failed,
// when nothing could be added.
func (s *Service) Give(inv *itemcontainer.Inventory, templateID int32, count int, nextID func() (int32, error)) (ItemResult, error) {
	if inv == nil {
		return ItemResult{}, nil
	}
	inst, err := inv.AddCreated(templateID, count, nextID)
	return ItemResult{Item: inst}, err
}

// GiveMarked adds one instance of templateID carrying marks to inv, per
// Inventory.AddMarked.
func (s *Service) GiveMarked(inv *itemcontainer.Inventory, templateID int32, marks itemcontainer.Marks, nextID func() (int32, error)) (ItemResult, error) {
	if inv == nil {
		return ItemResult{}, nil
	}
	inst, err := inv.AddMarked(templateID, marks, nextID)
	return ItemResult{Item: inst}, err
}
