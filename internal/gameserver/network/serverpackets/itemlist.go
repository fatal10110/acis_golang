package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/model/item"
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeItemList is the wire opcode for ItemList, the full inventory sent on
// world entry and after any load that replaces the client's item state
// wholesale.
const OpcodeItemList = opcode.GameServerItemList

// FrameItemList builds the ItemList packet for everything a character is
// carrying: inventory items and, marked equipped, whatever sits on the
// paperdoll. Items in any other container (warehouse, freight, a pet's own
// hold) are a different list and don't belong here. An item whose template
// templates no longer holds (one a reload removed) is left out of the list.
// On error no frame is returned and nothing needs releasing.
func FrameItemList(items []*item.Instance, templates *item.Table, showWindow bool) (wire.Frame, error) {
	w := newWriter()
	if err := writeItemList(w, items, templates, showWindow); err != nil {
		releaseFrameWriter(w)
		return wire.Frame{}, err
	}
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter), nil
}

func writeItemList(w *wire.Writer, items []*item.Instance, templates *item.Table, showWindow bool) error {
	// The count is backfilled with the owned count once the loop finishes.
	countOffset := layout.EncodeItemListHead(w, showWindow)

	var owned int
	var row layout.ItemRow
	for _, raw := range items {
		it := raw.Snapshot()
		if it.Location != item.LocationInventory && it.Location != item.LocationPaperdoll {
			continue
		}

		tmpl, ok := templates.Get(it.TemplateID)
		if !ok {
			continue
		}
		fillItemRow(&row, raw, &it, tmpl, it.Location == item.LocationPaperdoll)
		layout.EncodeItemRow(w, &row)
		owned++
	}

	count, err := wire.Uint16Count(owned)
	if err != nil {
		return err
	}
	w.PatchUint16(countOffset, count)
	return nil
}

// fillItemRow sets row to inst's row of an item list, from the state st read
// off it.
func fillItemRow(row *layout.ItemRow, inst *item.Instance, st *item.InstanceState, tmpl *item.Template, worn bool) {
	// Field by field: a composite literal is built aside and copied into
	// row, which costs a list measurably. Every field is set, since callers
	// reuse row.
	category, subCategory := tmpl.Category()
	row.Category = uint16(category)
	row.ObjectID = st.ObjectID
	row.ItemID = st.TemplateID
	row.Count = int32(st.Count)
	row.SubCategory = uint16(subCategory)
	row.CustomType1 = uint16(st.CustomType1)
	row.Equipped = worn
	row.BodyPart = int32(tmpl.Slot)
	row.Enchant = uint16(st.EnchantLevel)
	row.CustomType2 = uint16(st.CustomType2)
	row.ManaLeft = int32(inst.DisplayedManaLeft(tmpl))
	row.Augmentation = 0
	if st.Augmentation != nil {
		row.Augmentation = st.Augmentation.Attributes
	}
}
