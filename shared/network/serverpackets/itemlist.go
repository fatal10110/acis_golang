package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// ItemList is everything a character carries, sent on world entry and after
// any load that replaces the client's item state wholesale. ShowWindow opens
// the inventory window.
type ItemList struct {
	ShowWindow bool
	Items      []ItemRow
}

// EncodeItemList writes an ItemList payload.
func EncodeItemList(w *wire.Writer, p ItemList) {
	offset := EncodeItemListHead(w, p.ShowWindow)
	w.PatchUint16(offset, uint16(len(p.Items)))
	for i := range p.Items {
		EncodeItemRow(w, &p.Items[i])
	}
}

// EncodeItemListHead writes an ItemList up to its rows and returns the offset
// of the row count, which the sender patches with PatchUint16 once it has
// written the rows with EncodeItemRow.
func EncodeItemListHead(w *wire.Writer, showWindow bool) int {
	w.WriteUint8(opcode.GameServerItemList)
	w.WriteUint16(uint16(wire.BoolByte(showWindow)))
	return rowCount16(w)
}

// DecodeItemList parses an ItemList payload.
func DecodeItemList(payload []byte) (ItemList, error) {
	r := newReader("ItemList", opcode.GameServerItemList, payload)
	p := ItemList{ShowWindow: r.flag16()}
	p.Items = rows16(&r, itemRowSize, r.itemRow)
	return decoded(&r, p)
}

// ItemChange is one inventory change: what happened to the item (see the
// wireconst InventoryUpdate values) and the item's row after it.
type ItemChange struct {
	State uint16
	ItemRow
}

// EncodeItemChange writes one InventoryUpdate row.
func EncodeItemChange(w *wire.Writer, c *ItemChange) {
	w.WriteUint16(c.State)
	w.WriteUint16(c.Category)
	w.WriteInt32(c.ObjectID)
	w.WriteInt32(c.ItemID)
	w.WriteInt32(c.Count)
	w.WriteUint16(c.SubCategory)
	w.WriteUint16(c.CustomType1)
	w.WriteUint16(uint16(wire.BoolByte(c.Equipped)))
	w.WriteInt32(c.BodyPart)
	w.WriteUint16(c.Enchant)
	w.WriteUint16(c.CustomType2)
	w.WriteInt32(c.Augmentation)
	w.WriteInt32(c.ManaLeft)
}

// InventoryUpdate is the items of a character's inventory that changed.
type InventoryUpdate struct {
	Changes []ItemChange
}

// EncodeInventoryUpdate writes an InventoryUpdate payload.
func EncodeInventoryUpdate(w *wire.Writer, p InventoryUpdate) {
	offset := EncodeInventoryUpdateHead(w)
	w.PatchUint16(offset, uint16(len(p.Changes)))
	for i := range p.Changes {
		EncodeItemChange(w, &p.Changes[i])
	}
}

// EncodeInventoryUpdateHead writes an InventoryUpdate up to its rows and
// returns the offset of the row count, which the sender patches with
// PatchUint16 once it has written the rows with EncodeItemChange.
func EncodeInventoryUpdateHead(w *wire.Writer) int {
	w.WriteUint8(opcode.GameServerInventoryUpdate)
	return rowCount16(w)
}

// DecodeInventoryUpdate parses an InventoryUpdate payload.
func DecodeInventoryUpdate(payload []byte) (InventoryUpdate, error) {
	r := newReader("InventoryUpdate", opcode.GameServerInventoryUpdate, payload)
	return decoded(&r, InventoryUpdate{Changes: rows16(&r, 2+itemRowSize, func() ItemChange {
		return ItemChange{State: r.ReadUint16(), ItemRow: r.itemRow()}
	})})
}

// GMViewItemList is a game master's view of an inventory: its owner's name
// and slot limit, then every item.
type GMViewItemList struct {
	Owner string
	Limit int32
	Items []ItemRow
}

// EncodeGMViewItemList writes a GMViewItemList payload.
func EncodeGMViewItemList(w *wire.Writer, p GMViewItemList) {
	offset := EncodeGMViewItemListHead(w, p.Owner, p.Limit)
	w.PatchUint16(offset, uint16(len(p.Items)))
	for i := range p.Items {
		EncodeItemRow(w, &p.Items[i])
	}
}

// EncodeGMViewItemListHead writes a GMViewItemList up to its rows and returns
// the offset of the row count, which the sender patches with PatchUint16 once
// it has written the rows with EncodeItemRow.
func EncodeGMViewItemListHead(w *wire.Writer, owner string, limit int32) int {
	w.WriteUint8(opcode.GameServerGMViewItemList)
	w.WriteString(owner)
	w.WriteInt32(limit)
	w.WriteUint16(1) // show the window
	return rowCount16(w)
}

// DecodeGMViewItemList parses a GMViewItemList payload.
func DecodeGMViewItemList(payload []byte) (GMViewItemList, error) {
	r := newReader("GMViewItemList", opcode.GameServerGMViewItemList, payload)
	p := GMViewItemList{Owner: r.ReadString(), Limit: r.ReadInt32()}
	r.fixed16(1)
	p.Items = rows16(&r, itemRowSize, r.itemRow)
	return decoded(&r, p)
}
