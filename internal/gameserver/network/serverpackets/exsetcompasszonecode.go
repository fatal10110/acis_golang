package serverpackets

import (
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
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
	w := newWriter()
	layout.EncodeExSetCompassZoneCode(w, layout.ExSetCompassZoneCode{Code: code})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
