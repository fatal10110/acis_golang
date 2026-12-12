package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// The wire sizes of a freight recipient with an empty name and of one row of
// the freight and warehouse lists.
const (
	packageRecipientMinSize = 6
	packageItemSize         = tradeItemSize + 4
	warehouseItemSize       = packageItemSize + 8
)

// PackageRecipient is one same-account character that can receive freight.
type PackageRecipient struct {
	ObjectID int32
	Name     string
}

// PackageToList is the freight recipient list.
type PackageToList struct {
	Recipients []PackageRecipient
}

// EncodePackageToList writes a PackageToList payload.
func EncodePackageToList(w *wire.Writer, p PackageToList) {
	w.WriteUint8(opcode.GameServerPackageToList)
	w.WriteInt32(int32(len(p.Recipients)))
	for _, to := range p.Recipients {
		w.WriteInt32(to.ObjectID)
		w.WriteString(to.Name)
	}
}

// DecodePackageToList parses a PackageToList payload.
func DecodePackageToList(payload []byte) (PackageToList, error) {
	r := newReader("PackageToList", opcode.GameServerPackageToList, payload)
	return decoded(&r, PackageToList{Recipients: rows(&r, packageRecipientMinSize, func() PackageRecipient {
		return PackageRecipient{ObjectID: r.ReadInt32(), Name: r.ReadString()}
	})})
}

// PackageSendableList is the inventory items a character can send as freight
// to the character ObjectID, and the sender's adena.
type PackageSendableList struct {
	ObjectID int32
	Adena    int32
	Items    []TradeItem
}

// EncodePackageSendableList writes a PackageSendableList payload.
func EncodePackageSendableList(w *wire.Writer, p PackageSendableList) {
	offset := EncodePackageSendableListHead(w, p.ObjectID, p.Adena)
	w.PatchInt32(offset, int32(len(p.Items)))
	for i := range p.Items {
		EncodePackageItem(w, &p.Items[i])
	}
}

// EncodePackageSendableListHead writes a PackageSendableList up to its rows
// and returns the offset of the row count, which the sender patches with
// PatchInt32 once it has written the rows with EncodePackageItem.
func EncodePackageSendableListHead(w *wire.Writer, objectID, adena int32) int {
	w.WriteUint8(opcode.GameServerPackageSendableList)
	w.WriteInt32(objectID)
	w.WriteInt32(adena)
	return EncodeRowCount(w)
}

// EncodePackageItem writes one freight list row: the item, then its object id
// again.
func EncodePackageItem(w *wire.Writer, it *TradeItem) {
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
	w.WriteInt32(it.ObjectID)
}

func (r *reader) packageItem() TradeItem {
	it := r.tradeItem()
	r.fixed(it.ObjectID)
	return it
}

// DecodePackageSendableList parses a PackageSendableList payload.
func DecodePackageSendableList(payload []byte) (PackageSendableList, error) {
	r := newReader("PackageSendableList", opcode.GameServerPackageSendableList, payload)
	p := PackageSendableList{ObjectID: r.ReadInt32(), Adena: r.ReadInt32()}
	p.Items = rows(&r, packageItemSize, r.packageItem)
	return decoded(&r, p)
}

// WarehouseItem is one item of a warehouse list: the item and its
// augmentation attributes, 0 for none, which the wire splits into the low
// and the high half.
type WarehouseItem struct {
	TradeItem
	Augmentation int32
}

// EncodeWarehouseItem writes one warehouse list row.
func EncodeWarehouseItem(w *wire.Writer, it *WarehouseItem) {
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
	w.WriteInt32(it.ObjectID)
	w.WriteInt32(it.Augmentation & 0x0000ffff)
	w.WriteInt32(it.Augmentation >> 16)
}

func (r *reader) warehouseItem() WarehouseItem {
	it := r.packageItem()
	return WarehouseItem{TradeItem: it, Augmentation: r.augmentation()}
}

// augmentation reads augmentation attributes split into their low and high
// halves.
func (r *reader) augmentation() int32 {
	low, high := r.ReadInt32(), r.ReadInt32()
	if low < 0 || low > 0xffff || high < -0x8000 || high > 0x7fff {
		r.fail("augmentation halves %d and %d do not form one value", low, high)
	}
	return high<<16 | low
}

// WarehouseDepositList is the inventory items a character can deposit into a
// warehouse, and its adena.
type WarehouseDepositList struct {
	Type  wireconst.WarehouseType
	Adena int32
	Items []WarehouseItem
}

// EncodeWarehouseDepositList writes a WarehouseDepositList payload.
func EncodeWarehouseDepositList(w *wire.Writer, p WarehouseDepositList) {
	encodeWarehouseList(w, EncodeWarehouseDepositListHead(w, p.Type, p.Adena), p.Items)
}

// EncodeWarehouseDepositListHead writes a WarehouseDepositList up to its rows
// and returns the offset of the row count, which the sender patches with
// PatchUint16 once it has written the rows with EncodeWarehouseItem.
func EncodeWarehouseDepositListHead(w *wire.Writer, whType wireconst.WarehouseType, adena int32) int {
	return warehouseListHead(w, opcode.GameServerWarehouseDepositList, whType, adena)
}

// DecodeWarehouseDepositList parses a WarehouseDepositList payload.
func DecodeWarehouseDepositList(payload []byte) (WarehouseDepositList, error) {
	r := newReader("WarehouseDepositList", opcode.GameServerWarehouseDepositList, payload)
	p := WarehouseDepositList{Type: wireconst.WarehouseType(r.ReadUint16()), Adena: r.ReadInt32()}
	p.Items = rows16(&r, warehouseItemSize, r.warehouseItem)
	return decoded(&r, p)
}

// WarehouseWithdrawList is the items a warehouse holds that can be withdrawn,
// and the character's adena.
type WarehouseWithdrawList struct {
	Type  wireconst.WarehouseType
	Adena int32
	Items []WarehouseItem
}

// EncodeWarehouseWithdrawList writes a WarehouseWithdrawList payload.
func EncodeWarehouseWithdrawList(w *wire.Writer, p WarehouseWithdrawList) {
	encodeWarehouseList(w, EncodeWarehouseWithdrawListHead(w, p.Type, p.Adena), p.Items)
}

// EncodeWarehouseWithdrawListHead writes a WarehouseWithdrawList up to its
// rows and returns the offset of the row count, which the sender patches with
// PatchUint16 once it has written the rows with EncodeWarehouseItem.
func EncodeWarehouseWithdrawListHead(w *wire.Writer, whType wireconst.WarehouseType, adena int32) int {
	return warehouseListHead(w, opcode.GameServerWarehouseWithdrawList, whType, adena)
}

// DecodeWarehouseWithdrawList parses a WarehouseWithdrawList payload.
func DecodeWarehouseWithdrawList(payload []byte) (WarehouseWithdrawList, error) {
	r := newReader("WarehouseWithdrawList", opcode.GameServerWarehouseWithdrawList, payload)
	p := WarehouseWithdrawList{Type: wireconst.WarehouseType(r.ReadUint16()), Adena: r.ReadInt32()}
	p.Items = rows16(&r, warehouseItemSize, r.warehouseItem)
	return decoded(&r, p)
}

func warehouseListHead(w *wire.Writer, op byte, whType wireconst.WarehouseType, adena int32) int {
	w.WriteUint8(op)
	w.WriteUint16(uint16(whType))
	w.WriteInt32(adena)
	return rowCount16(w)
}

func encodeWarehouseList(w *wire.Writer, countOffset int, items []WarehouseItem) {
	w.PatchUint16(countOffset, uint16(len(items)))
	for i := range items {
		EncodeWarehouseItem(w, &items[i])
	}
}
