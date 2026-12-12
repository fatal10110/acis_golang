package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// PetStatusShow opens the action and status window of a pet or servitor.
type PetStatusShow struct {
	SummonType int32
}

// EncodePetStatusShow writes a PetStatusShow payload.
func EncodePetStatusShow(w *wire.Writer, p PetStatusShow) {
	w.WriteUint8(opcode.GameServerPetStatusShow)
	w.WriteInt32(p.SummonType)
}

// DecodePetStatusShow parses a PetStatusShow payload.
func DecodePetStatusShow(payload []byte) (PetStatusShow, error) {
	r := newReader("PetStatusShow", opcode.GameServerPetStatusShow, payload)
	return decoded(&r, PetStatusShow{SummonType: r.ReadInt32()})
}

// PetDelete removes a pet or servitor from its owner's client.
type PetDelete struct {
	SummonType int32
	ObjectID   int32
}

// EncodePetDelete writes a PetDelete payload.
func EncodePetDelete(w *wire.Writer, p PetDelete) {
	w.WriteUint8(opcode.GameServerPetDelete)
	w.WriteInt32(p.SummonType)
	w.WriteInt32(p.ObjectID)
}

// DecodePetDelete parses a PetDelete payload.
func DecodePetDelete(payload []byte) (PetDelete, error) {
	r := newReader("PetDelete", opcode.GameServerPetDelete, payload)
	return decoded(&r, PetDelete{SummonType: r.ReadInt32(), ObjectID: r.ReadInt32()})
}

// SetSummonRemainTime is a servitor's total and remaining lifetime, in ms.
type SetSummonRemainTime struct {
	Total     int32
	Remaining int32
}

// EncodeSetSummonRemainTime writes a SetSummonRemainTime payload.
func EncodeSetSummonRemainTime(w *wire.Writer, p SetSummonRemainTime) {
	w.WriteUint8(opcode.GameServerSetSummonRemainTime)
	w.WriteInt32(p.Total)
	w.WriteInt32(p.Remaining)
}

// DecodeSetSummonRemainTime parses a SetSummonRemainTime payload.
func DecodeSetSummonRemainTime(payload []byte) (SetSummonRemainTime, error) {
	r := newReader("SetSummonRemainTime", opcode.GameServerSetSummonRemainTime, payload)
	return decoded(&r, SetSummonRemainTime{Total: r.ReadInt32(), Remaining: r.ReadInt32()})
}

// The wire sizes of one row of a pet's inventory list and update.
const (
	petItemSize       = 28
	petItemChangeSize = 30
)

// PetItemList is everything a pet carries. Its rows have neither augmentation
// nor mana.
type PetItemList struct {
	Items []ItemInfo
}

// EncodePetItemList writes a PetItemList payload.
func EncodePetItemList(w *wire.Writer, p PetItemList) {
	offset := EncodePetItemListHead(w)
	w.PatchUint16(offset, uint16(len(p.Items)))
	for i := range p.Items {
		EncodeItemInfo(w, &p.Items[i])
	}
}

// EncodePetItemListHead writes a PetItemList up to its rows and returns the
// offset of the row count, which the sender patches with PatchUint16 once it
// has written the rows with EncodeItemInfo.
func EncodePetItemListHead(w *wire.Writer) int {
	w.WriteUint8(opcode.GameServerPetItemList)
	return rowCount16(w)
}

// DecodePetItemList parses a PetItemList payload.
func DecodePetItemList(payload []byte) (PetItemList, error) {
	r := newReader("PetItemList", opcode.GameServerPetItemList, payload)
	p := PetItemList{Items: rows16(&r, petItemSize, r.itemInfo)}
	return decoded(&r, p)
}

// PetItemChange is one change of a pet's inventory: what happened to the item
// (see the wireconst InventoryUpdate values) and the item after it.
type PetItemChange struct {
	State uint16
	ItemInfo
}

// EncodePetItemChange writes one PetInventoryUpdate row.
func EncodePetItemChange(w *wire.Writer, c *PetItemChange) {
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
}

// PetInventoryUpdate is the items of a pet's inventory that changed.
type PetInventoryUpdate struct {
	Changes []PetItemChange
}

// EncodePetInventoryUpdate writes a PetInventoryUpdate payload.
func EncodePetInventoryUpdate(w *wire.Writer, p PetInventoryUpdate) {
	offset := EncodePetInventoryUpdateHead(w)
	w.PatchUint16(offset, uint16(len(p.Changes)))
	for i := range p.Changes {
		EncodePetItemChange(w, &p.Changes[i])
	}
}

// EncodePetInventoryUpdateHead writes a PetInventoryUpdate up to its rows and
// returns the offset of the row count, which the sender patches with
// PatchUint16 once it has written the rows with EncodePetItemChange.
func EncodePetInventoryUpdateHead(w *wire.Writer) int {
	w.WriteUint8(opcode.GameServerPetInventoryUpdate)
	return rowCount16(w)
}

// DecodePetInventoryUpdate parses a PetInventoryUpdate payload.
func DecodePetInventoryUpdate(payload []byte) (PetInventoryUpdate, error) {
	r := newReader("PetInventoryUpdate", opcode.GameServerPetInventoryUpdate, payload)
	p := PetInventoryUpdate{Changes: rows16(&r, petItemChangeSize, func() PetItemChange {
		return PetItemChange{State: r.ReadUint16(), ItemInfo: r.itemInfo()}
	})}
	return decoded(&r, p)
}
