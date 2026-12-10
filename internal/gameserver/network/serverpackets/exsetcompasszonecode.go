package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
	"github.com/fatal10110/acis_golang/shared/wire"
)

const (
	CompassSiegeZone      = wireconst.CompassSiegeZone
	CompassPeaceZone      = wireconst.CompassPeaceZone
	CompassSevenSignsZone = wireconst.CompassSevenSignsZone
	CompassPvPZone        = wireconst.CompassPvPZone
	CompassGeneralZone    = wireconst.CompassGeneralZone
)

func FrameExSetCompassZoneCode(code int32) wire.Frame {
	w := newFrameWriter(OpcodeExtended)
	w.WriteUint16(OpcodeExSetCompassZoneCode)
	w.WriteInt32(code)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
