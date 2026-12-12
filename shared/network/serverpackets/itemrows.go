package serverpackets

import "github.com/fatal10110/acis_golang/shared/wire"

// Each row encoder below writes all of its fields itself instead of calling
// the encoder of the struct it embeds: an item list runs one per row, and a
// nested call per row is measurably slower.

// The wire sizes of one row of each item layout.
const (
	itemRowSize   = 36
	tradeItemSize = 28
)

// ItemInfo is the fields that open an item row of the inventory windows: the
// item's category and subcategory, its object and item ids, how many the row
// holds, its custom types, whether it is worn, the body part it fits and its
// enchant level.
type ItemInfo struct {
	Category    uint16
	ObjectID    int32
	ItemID      int32
	Count       int32
	SubCategory uint16
	CustomType1 uint16
	Equipped    bool
	BodyPart    int32
	Enchant     uint16
	CustomType2 uint16
}

// EncodeItemInfo writes the fields of an ItemInfo.
func EncodeItemInfo(w *wire.Writer, it *ItemInfo) {
	w.WriteUint16(it.Category)
	w.WriteInt32(it.ObjectID)
	w.WriteInt32(it.ItemID)
	w.WriteInt32(it.Count)
	w.WriteUint16(it.SubCategory)
	w.WriteUint16(it.CustomType1)
	w.WriteUint16(uint16(wire.BoolByte(it.Equipped)))
	w.WriteInt32(it.BodyPart)
	w.WriteUint16(it.Enchant)
	w.WriteUint16(it.CustomType2)
}

func (r *reader) itemInfo() ItemInfo {
	return ItemInfo{
		Category: r.ReadUint16(), ObjectID: r.ReadInt32(), ItemID: r.ReadInt32(), Count: r.ReadInt32(),
		SubCategory: r.ReadUint16(), CustomType1: r.ReadUint16(), Equipped: r.flag16(), BodyPart: r.ReadInt32(),
		Enchant: r.ReadUint16(), CustomType2: r.ReadUint16(),
	}
}

// ItemRow is one item of an inventory list: its ItemInfo, its augmentation
// attributes (0 for none) and the mana left shown for it, in minutes.
type ItemRow struct {
	ItemInfo
	Augmentation int32
	ManaLeft     int32
}

// EncodeItemRow writes one ItemRow.
func EncodeItemRow(w *wire.Writer, row *ItemRow) {
	w.WriteUint16(row.Category)
	w.WriteInt32(row.ObjectID)
	w.WriteInt32(row.ItemID)
	w.WriteInt32(row.Count)
	w.WriteUint16(row.SubCategory)
	w.WriteUint16(row.CustomType1)
	w.WriteUint16(uint16(wire.BoolByte(row.Equipped)))
	w.WriteInt32(row.BodyPart)
	w.WriteUint16(row.Enchant)
	w.WriteUint16(row.CustomType2)
	w.WriteInt32(row.Augmentation)
	w.WriteInt32(row.ManaLeft)
}

func (r *reader) itemRow() ItemRow {
	return ItemRow{ItemInfo: r.itemInfo(), Augmentation: r.ReadInt32(), ManaLeft: r.ReadInt32()}
}

// TradeItem is one item of the trade, shop and warehouse windows: what an
// ItemInfo holds, without the worn flag.
type TradeItem struct {
	Category    uint16
	ObjectID    int32
	ItemID      int32
	Count       int32
	SubCategory uint16
	CustomType1 uint16
	BodyPart    int32
	Enchant     uint16
	CustomType2 uint16
}

// EncodeTradeItem writes one TradeItem.
func EncodeTradeItem(w *wire.Writer, it *TradeItem) {
	w.WriteUint16(it.Category)
	w.WriteInt32(it.ObjectID)
	w.WriteInt32(it.ItemID)
	w.WriteInt32(it.Count)
	w.WriteUint16(it.SubCategory)
	w.WriteUint16(it.CustomType1)
	w.WriteInt32(it.BodyPart)
	w.WriteUint16(it.Enchant)
	w.WriteUint16(it.CustomType2)
	w.WriteUint16(0)
}

func (r *reader) tradeItem() TradeItem {
	it := TradeItem{
		Category: r.ReadUint16(), ObjectID: r.ReadInt32(), ItemID: r.ReadInt32(), Count: r.ReadInt32(),
		SubCategory: r.ReadUint16(), CustomType1: r.ReadUint16(), BodyPart: r.ReadInt32(),
		Enchant: r.ReadUint16(), CustomType2: r.ReadUint16(),
	}
	r.fixed16(0)
	return it
}

// EncodeRowCount writes the int32 count of a packet's further row list as 0
// and returns its offset, which the sender patches with PatchInt32 once it
// has written the rows.
func EncodeRowCount(w *wire.Writer) int {
	offset := w.Len()
	w.WriteInt32(0)
	return offset
}

// rowCount16 writes a uint16 row count as 0 and returns its offset.
func rowCount16(w *wire.Writer) int {
	offset := w.Len()
	w.WriteUint16(0)
	return offset
}

// encodeRows writes an int32 count and each row of rows.
func encodeRows[T any](w *wire.Writer, rows []T, row func(*wire.Writer, *T)) {
	w.WriteInt32(int32(len(rows)))
	for i := range rows {
		row(w, &rows[i])
	}
}
