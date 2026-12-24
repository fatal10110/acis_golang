package itemcontainer

import "github.com/fatal10110/acis_golang/shared/model/item"

// Marks are the attributes an item carries from the moment it is created,
// such as a ticket's numbers or the augmentation an exchange keeps.
type Marks struct {
	Enchant     int
	CustomType1 int
	CustomType2 int
	// Augmentation is copied onto the item; nil leaves it unaugmented.
	Augmentation *item.Augmentation
	// TellCustomType1 names CustomType1 to the client on the entry that
	// carries the enchant level.
	TellCustomType1 bool
}

// AddMarked creates one instance of templateID carrying marks and adds it to
// inv, so that no reader of inv, and no write of the item, sees it without
// them. The client is told of them in steps: the item is added bare, then
// modified to carry the augmentation when it has one, then modified to carry
// the enchant level when it has one. CustomType2 is never named, and
// CustomType1 only on the enchant entry, when TellCustomType1 is set. It takes
// the object id from nextID and returns nil, with nextID's error if that
// failed, when no id could be taken or templateID is not a loaded template
// that does not stack.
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
	if marks.Augmentation != nil {
		aug := *marks.Augmentation
		inst.Augmentation = &aug
	}
	defer inv.lockHeld()()
	inv.container.insertLocked(inst)

	st := inst.Snapshot()
	told := st
	told.CustomType1, told.CustomType2, told.EnchantLevel, told.Augmentation = 0, 0, 0, nil
	inv.queueStateLocked(told, UpdateAdded)
	if st.Augmentation != nil {
		told.Augmentation = st.Augmentation
		inv.queueStateLocked(told, UpdateModified)
	}
	if st.EnchantLevel != 0 {
		told.EnchantLevel = st.EnchantLevel
		if marks.TellCustomType1 {
			told.CustomType1 = st.CustomType1
		}
		inv.queueStateLocked(told, UpdateModified)
	}
	return inst, nil
}
