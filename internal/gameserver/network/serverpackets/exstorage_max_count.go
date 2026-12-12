package serverpackets

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/playerinfo"
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// FrameExStorageMaxCount builds the storage-limit packet: a player's
// inventory, warehouse, freight, private sell/buy store and dwarven/common
// recipe limits, each its configured base plus its limit stat.
func FrameExStorageMaxCount(l playerinfo.StorageLimits) wire.Frame {
	w := newWriter()
	layout.EncodeExStorageMaxCount(w, layout.ExStorageMaxCount{
		Inventory:    clampInt32(l.Inventory),
		Warehouse:    clampInt32(l.Warehouse),
		Freight:      clampInt32(l.Freight),
		PrivateSell:  clampInt32(l.PrivateSell),
		PrivateBuy:   clampInt32(l.PrivateBuy),
		DwarfRecipe:  clampInt32(l.DwarfRecipe),
		CommonRecipe: clampInt32(l.CommonRecipe),
	})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
