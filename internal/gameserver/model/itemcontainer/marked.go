package itemcontainer

import "github.com/fatal10110/acis_golang/shared/model/item"

// Marks are the enchant level and custom types an item carries from the
// moment it is created, such as a race ticket's race, lane and price.
type Marks struct {
	Enchant     int
	CustomType1 int
	CustomType2 int
}

// AddMarked creates one instance of templateID carrying marks and adds it to
// inv, so that no reader of inv, and no write of the item, sees it without
// them. It queues what the client is told of such an item: added with no
// enchant level, then, when it has one, modified to carry it, neither naming
// the custom types. It takes the object id from nextID and returns nil, with
// nextID's error if that failed, when no id could be taken or templateID is
// not a loaded template that does not stack.
func (inv *Inventory) AddMarked(templateID int32, marks Marks, nextID func() (int32, error)) (*item.Instance, error) {
	tmpl, ok := inv.Templates().Get(templateID)
	if !ok || tmpl.Stackable || nextID == nil {
		return nil, nil
	}
	id, err := nextID()
	if err != nil {
		return nil, err
	}
	if id == 0 {
		return nil, errNoObjectID
	}
	inst := buildInstance(tmpl, 1, id)
	inst.EnchantLevel = marks.Enchant
	inst.CustomType1 = marks.CustomType1
	inst.CustomType2 = marks.CustomType2
	defer inv.lockHeld()()
	inv.Container.insertLocked(inst)

	st := inst.Snapshot()
	st.CustomType1, st.CustomType2 = 0, 0
	added := st
	added.EnchantLevel = 0
	inv.queueStateLocked(added, UpdateAdded)
	if st.EnchantLevel != 0 {
		inv.queueStateLocked(st, UpdateModified)
	}
	return inst, nil
}
