package item

// PaperdollSlots is the number of equip-array positions the client's
// paperdoll model exposes (see Slot.PaperdollIndex).
const PaperdollSlots = 17

// Paperdoll equip-array positions, matching the items table's loc_data
// value for an equipped instance.
const (
	PaperdollUnder = iota
	PaperdollLEar
	PaperdollREar
	PaperdollNeck
	PaperdollLFinger
	PaperdollRFinger
	PaperdollHead
	PaperdollRHand
	PaperdollLHand
	PaperdollGloves
	PaperdollChest
	PaperdollLegs
	PaperdollFeet
	PaperdollCloak
	PaperdollFace
	PaperdollHair
	PaperdollHairAll
)

// PaperdollEntry is the contents of one equip-array position: which item
// occupies it, at what enchant level, and the augmentation id it carries
// (0 for none). The zero value means nothing is equipped there.
type PaperdollEntry struct {
	ObjectID, TemplateID int32
	EnchantLevel         int
	AugmentationID       int32
}

// Paperdoll builds the fixed-size equip array the client expects from a
// character's items, filling in whichever positions something is actually
// equipped and leaving the rest at the zero PaperdollEntry.
func Paperdoll(items []*Instance) [PaperdollSlots]PaperdollEntry {
	var out [PaperdollSlots]PaperdollEntry
	for _, inst := range items {
		st := inst.Snapshot()
		if st.Location != LocationPaperdoll {
			continue
		}
		if st.LocationData < 0 || st.LocationData >= PaperdollSlots {
			continue
		}
		out[st.LocationData] = PaperdollEntry{
			ObjectID:     st.ObjectID,
			TemplateID:   st.TemplateID,
			EnchantLevel: st.EnchantLevel,
		}
		if st.Augmentation != nil {
			out[st.LocationData].AugmentationID = st.Augmentation.Attributes
		}
	}
	return out
}
