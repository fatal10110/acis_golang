package serverpackets

import (
	"github.com/fatal10110/acis_golang/internal/commons/wire"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/playerinfo"
)

// FrameExStorageMaxCount builds the storage-limit packet: a player's
// inventory, warehouse, freight, private sell/buy store and dwarven/common
// recipe limits, each its configured base plus its limit stat.
func FrameExStorageMaxCount(l playerinfo.StorageLimits) wire.Frame {
	w := newFrameWriter(OpcodeExtended)
	w.WriteUint16(OpcodeExStorageMaxCount)
	w.WriteInt32(clampInt32(l.Inventory))
	w.WriteInt32(clampInt32(l.Warehouse))
	w.WriteInt32(clampInt32(l.Freight))
	w.WriteInt32(clampInt32(l.PrivateSell))
	w.WriteInt32(clampInt32(l.PrivateBuy))
	w.WriteInt32(clampInt32(l.DwarfRecipe))
	w.WriteInt32(clampInt32(l.CommonRecipe))
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
