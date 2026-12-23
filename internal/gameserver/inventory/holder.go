package inventory

import "github.com/fatal10110/acis_golang/shared/model/item"

// Holder is what the player holding an inventory is using its items for,
// which ties those items where they are. A request reads it once, outside any
// lock, and every check of what the player may offer or part with asks it: it
// is plain data, so it is safe to ask while inventories are locked. Which of
// its answers apply differs by request. The zero Holder ties nothing.
type Holder struct {
	// PetCollar is the control item of the holder's pet in the world, alive
	// or dead, or 0.
	PetCollar int32
	// MountCollar is the control item of the mount the holder rides, or 0.
	MountCollar int32
	// EnchantScroll is the enchant scroll the holder has selected, or 0.
	EnchantScroll int32
	// Casting reports a cast in flight. CastConsumeID is the item id the
	// most recently started cast consumes, in flight or ended, or 0.
	Casting       bool
	CastConsumeID int32
}

// Bound reports whether objectID is in use: the control item of the pet out
// or of the ridden mount, or the selected enchant scroll.
func (h Holder) Bound(objectID int32) bool {
	return objectID != 0 && (objectID == h.PetCollar || objectID == h.MountCollar || objectID == h.EnchantScroll)
}

// Releases reports whether count units of the item st may leave the holder's
// inventory: a positive count, at most one of an item that does not stack and
// at most the held count, and not a bound item. An augmented item stays put
// while a cast is in flight.
func (h Holder) Releases(st item.InstanceState, stackable bool, count int) bool {
	if count < 1 || (count > 1 && !stackable) || count > st.Count {
		return false
	}
	if h.Bound(st.ObjectID) {
		return false
	}
	return st.Augmentation == nil || !h.Casting
}

// Hidden reports whether the item objectID of item id templateID is one the
// holder's lists leave out: the pet's collar (a ridden mount's is listed),
// the selected enchant scroll or what the last cast consumes.
func (h Holder) Hidden(objectID, templateID int32) bool {
	return h.summonedCollar(objectID) ||
		(h.EnchantScroll != 0 && objectID == h.EnchantScroll) ||
		(h.CastConsumeID != 0 && templateID == h.CastConsumeID)
}

// summonedCollar reports whether objectID is the control item of the holder's
// pet in the world, a ridden mount's left out.
func (h Holder) summonedCollar(objectID int32) bool {
	return objectID != 0 && objectID == h.PetCollar && objectID != h.MountCollar
}

// available reports whether inst is free to be offered: not worn, not a
// quest item, not hidden, and tradable unless allowNonTradable.
func (h Holder) available(inst *item.Instance, tmpl *item.Template, allowNonTradable bool) bool {
	if inst.Equipped() || inst.QuestItem(tmpl) || h.Hidden(inst.ObjectID, inst.TemplateID) {
		return false
	}
	return allowNonTradable || inst.Tradable(tmpl)
}
