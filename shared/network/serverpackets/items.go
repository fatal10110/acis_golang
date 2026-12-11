package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// ChooseInventoryItem opens the client's enchant item picker for a scroll.
type ChooseInventoryItem struct {
	ItemID int32
}

// EncodeChooseInventoryItem writes a ChooseInventoryItem payload.
func EncodeChooseInventoryItem(w *wire.Writer, p ChooseInventoryItem) {
	encodeObjectID(w, opcode.GameServerChooseInventoryItem, p.ItemID)
}

// DecodeChooseInventoryItem parses a ChooseInventoryItem payload.
func DecodeChooseInventoryItem(payload []byte) (ChooseInventoryItem, error) {
	id, err := decodeObjectID("ChooseInventoryItem", opcode.GameServerChooseInventoryItem, payload)
	return ChooseInventoryItem{ItemID: id}, err
}

// EnchantResult closes the enchant window with a result code.
type EnchantResult struct {
	Result wireconst.EnchantResult
}

// EncodeEnchantResult writes an EnchantResult payload.
func EncodeEnchantResult(w *wire.Writer, p EnchantResult) {
	encodeObjectID(w, opcode.GameServerEnchantResult, int32(p.Result))
}

// DecodeEnchantResult parses an EnchantResult payload.
func DecodeEnchantResult(payload []byte) (EnchantResult, error) {
	code, err := decodeObjectID("EnchantResult", opcode.GameServerEnchantResult, payload)
	return EnchantResult{Result: wireconst.EnchantResult(code)}, err
}

// SpawnItem shows a ground item that is already lying there.
type SpawnItem struct {
	ObjectID  int32
	ItemID    int32
	At        location.Location
	Stackable bool
	Count     int32
}

// EncodeSpawnItem writes a SpawnItem payload.
func EncodeSpawnItem(w *wire.Writer, p SpawnItem) {
	w.WriteUint8(opcode.GameServerSpawnItem)
	w.WriteInt32(p.ObjectID)
	w.WriteInt32(p.ItemID)
	writeLocation(w, p.At)
	w.WriteInt32(wire.BoolInt32(p.Stackable))
	w.WriteInt32(p.Count)
	w.WriteInt32(0)
}

// DecodeSpawnItem parses a SpawnItem payload.
func DecodeSpawnItem(payload []byte) (SpawnItem, error) {
	r := newReader("SpawnItem", opcode.GameServerSpawnItem, payload)
	p := SpawnItem{ObjectID: r.ReadInt32(), ItemID: r.ReadInt32(), At: r.location(), Stackable: r.flag(), Count: r.ReadInt32()}
	r.fixed(0)
	return decoded(&r, p)
}

// DropItem animates an item dropped by a creature.
type DropItem struct {
	DropperID int32
	ObjectID  int32
	ItemID    int32
	At        location.Location
	Stackable bool
	Count     int32
}

// EncodeDropItem writes a DropItem payload.
func EncodeDropItem(w *wire.Writer, p DropItem) {
	w.WriteUint8(opcode.GameServerDropItem)
	w.WriteInt32(p.DropperID)
	w.WriteInt32(p.ObjectID)
	w.WriteInt32(p.ItemID)
	writeLocation(w, p.At)
	w.WriteInt32(wire.BoolInt32(p.Stackable))
	w.WriteInt32(p.Count)
	w.WriteInt32(1)
}

// DecodeDropItem parses a DropItem payload.
func DecodeDropItem(payload []byte) (DropItem, error) {
	r := newReader("DropItem", opcode.GameServerDropItem, payload)
	p := DropItem{DropperID: r.ReadInt32(), ObjectID: r.ReadInt32(), ItemID: r.ReadInt32(), At: r.location(), Stackable: r.flag(), Count: r.ReadInt32()}
	r.fixed(1)
	return decoded(&r, p)
}

// GetItem animates a creature picking an item up.
type GetItem struct {
	PickerID int32
	ObjectID int32
	At       location.Location
}

// EncodeGetItem writes a GetItem payload.
func EncodeGetItem(w *wire.Writer, p GetItem) {
	w.WriteUint8(opcode.GameServerGetItem)
	w.WriteInt32(p.PickerID)
	w.WriteInt32(p.ObjectID)
	writeLocation(w, p.At)
}

// DecodeGetItem parses a GetItem payload.
func DecodeGetItem(payload []byte) (GetItem, error) {
	r := newReader("GetItem", opcode.GameServerGetItem, payload)
	return decoded(&r, GetItem{PickerID: r.ReadInt32(), ObjectID: r.ReadInt32(), At: r.location()})
}

// ExAutoSoulShot acknowledges the auto-shot toggle of an item.
type ExAutoSoulShot struct {
	ItemID  int32
	Enabled bool
}

// EncodeExAutoSoulShot writes an ExAutoSoulShot payload.
func EncodeExAutoSoulShot(w *wire.Writer, p ExAutoSoulShot) {
	writeExtended(w, opcode.GameServerExAutoSoulShot)
	w.WriteInt32(p.ItemID)
	w.WriteInt32(wire.BoolInt32(p.Enabled))
}

// DecodeExAutoSoulShot parses an ExAutoSoulShot payload.
func DecodeExAutoSoulShot(payload []byte) (ExAutoSoulShot, error) {
	r := newExtendedReader("ExAutoSoulShot", opcode.GameServerExAutoSoulShot, payload)
	return decoded(&r, ExAutoSoulShot{ItemID: r.ReadInt32(), Enabled: r.flag()})
}

// ExUseSharedGroupItem shows the reuse cooldown an item group shares.
type ExUseSharedGroupItem struct {
	ItemID           int32
	GroupID          int32
	RemainingSeconds int32
	TotalSeconds     int32
}

// EncodeExUseSharedGroupItem writes an ExUseSharedGroupItem payload.
func EncodeExUseSharedGroupItem(w *wire.Writer, p ExUseSharedGroupItem) {
	writeExtended(w, opcode.GameServerExUseSharedGroupItem)
	w.WriteInt32(p.ItemID)
	w.WriteInt32(p.GroupID)
	w.WriteInt32(p.RemainingSeconds)
	w.WriteInt32(p.TotalSeconds)
}

// DecodeExUseSharedGroupItem parses an ExUseSharedGroupItem payload.
func DecodeExUseSharedGroupItem(payload []byte) (ExUseSharedGroupItem, error) {
	r := newExtendedReader("ExUseSharedGroupItem", opcode.GameServerExUseSharedGroupItem, payload)
	return decoded(&r, ExUseSharedGroupItem{ItemID: r.ReadInt32(), GroupID: r.ReadInt32(), RemainingSeconds: r.ReadInt32(), TotalSeconds: r.ReadInt32()})
}
