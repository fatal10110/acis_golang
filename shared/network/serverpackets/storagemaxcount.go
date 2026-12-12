package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// ExStorageMaxCount is a player's storage limits.
type ExStorageMaxCount struct {
	Inventory    int32
	Warehouse    int32
	Freight      int32
	PrivateSell  int32
	PrivateBuy   int32
	DwarfRecipe  int32
	CommonRecipe int32
}

// EncodeExStorageMaxCount writes an ExStorageMaxCount payload.
func EncodeExStorageMaxCount(w *wire.Writer, p ExStorageMaxCount) {
	writeExtended(w, opcode.GameServerExStorageMaxCount)
	w.WriteInt32(p.Inventory)
	w.WriteInt32(p.Warehouse)
	w.WriteInt32(p.Freight)
	w.WriteInt32(p.PrivateSell)
	w.WriteInt32(p.PrivateBuy)
	w.WriteInt32(p.DwarfRecipe)
	w.WriteInt32(p.CommonRecipe)
}

// DecodeExStorageMaxCount parses an ExStorageMaxCount payload.
func DecodeExStorageMaxCount(payload []byte) (ExStorageMaxCount, error) {
	r := newExtendedReader("ExStorageMaxCount", opcode.GameServerExStorageMaxCount, payload)
	return decoded(&r, ExStorageMaxCount{
		Inventory: r.ReadInt32(), Warehouse: r.ReadInt32(), Freight: r.ReadInt32(), PrivateSell: r.ReadInt32(),
		PrivateBuy: r.ReadInt32(), DwarfRecipe: r.ReadInt32(), CommonRecipe: r.ReadInt32(),
	})
}
