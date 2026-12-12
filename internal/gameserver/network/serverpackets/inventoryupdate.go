package serverpackets

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/model/itemcontainer"
	"github.com/fatal10110/acis_golang/shared/model/item"
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeInventoryUpdate is the wire opcode for player inventory deltas.
const OpcodeInventoryUpdate = opcode.GameServerInventoryUpdate

// FrameInventoryUpdate builds the player InventoryUpdate packet for item
// changes already queued by the inventory. Each entry is written from the
// instance state its update carries, not from the instance as it is now. An
// entry whose template templates no longer holds (one a reload removed) is
// left out.
func FrameInventoryUpdate(updates []itemcontainer.Update, templates *item.Table) (wire.Frame, error) {
	w := newWriter()
	if err := writeInventoryUpdate(w, updates, templates); err != nil {
		releaseFrameWriter(w)
		return wire.Frame{}, err
	}
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter), nil
}

func writeInventoryUpdate(w *wire.Writer, updates []itemcontainer.Update, templates *item.Table) error {
	if _, err := wire.Uint16Count(len(updates)); err != nil {
		return err
	}
	countOffset := layout.EncodeInventoryUpdateHead(w)
	var written int
	var row layout.ItemChange
	for _, update := range updates {
		tmpl, ok := templates.Get(update.TemplateID)
		if !ok {
			continue
		}
		row.State = uint16(update.State)
		fillUpdatedItem(&row.ItemInfo, &update, tmpl)
		row.Augmentation = update.Augmentation
		// The displayed mana is the queued mana in minutes, also for a
		// regular item, whose -1 shows as 0.
		row.ManaLeft = int32(update.ManaLeft / 60)
		layout.EncodeItemChange(w, &row)
		written++
	}
	w.PatchUint16(countOffset, uint16(written))
	return nil
}

// writeUpdatedItem writes the item fields an inventory update entry shares
// between the player and the pet packet, from update and its template.
func writeUpdatedItem(w *wire.Writer, update itemcontainer.Update, tmpl *item.Template) {
	var info layout.ItemInfo
	fillUpdatedItem(&info, &update, tmpl)
	layout.EncodeItemInfo(w, &info)
}

// fillUpdatedItem sets every field of info to the item fields of update's
// entry.
func fillUpdatedItem(info *layout.ItemInfo, update *itemcontainer.Update, tmpl *item.Template) {
	category, subCategory := tmpl.Category()
	info.Category = uint16(category)
	info.ObjectID = update.ObjectID
	info.ItemID = update.TemplateID
	info.Count = int32(update.Count)
	info.SubCategory = uint16(subCategory)
	info.CustomType1 = uint16(update.CustomType1)
	info.Equipped = update.Equipped
	info.BodyPart = int32(tmpl.Slot)
	info.Enchant = uint16(update.EnchantLevel)
	info.CustomType2 = uint16(update.CustomType2)
}

// reserveUint16Count checks that n rows fit a 16-bit count and writes a
// placeholder for it, returning the offset to PatchUint16 with the rows a
// list builder actually wrote, which a skipped row makes fewer than n.
func reserveUint16Count(w *wire.Writer, n int) (int, error) {
	if _, err := wire.Uint16Count(n); err != nil {
		return 0, err
	}
	offset := w.Len()
	w.WriteUint16(0)
	return offset, nil
}
