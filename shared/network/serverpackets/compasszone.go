package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// ExSetCompassZoneCode sets the zone the client's compass shows. Code is one
// of wireconst.Compass*.
type ExSetCompassZoneCode struct {
	Code int32
}

// EncodeExSetCompassZoneCode writes an ExSetCompassZoneCode payload.
func EncodeExSetCompassZoneCode(w *wire.Writer, p ExSetCompassZoneCode) {
	writeExtended(w, opcode.GameServerExSetCompassZoneCode)
	w.WriteInt32(p.Code)
}

// DecodeExSetCompassZoneCode parses an ExSetCompassZoneCode payload.
func DecodeExSetCompassZoneCode(payload []byte) (ExSetCompassZoneCode, error) {
	r := newExtendedReader("ExSetCompassZoneCode", opcode.GameServerExSetCompassZoneCode, payload)
	return decoded(&r, ExSetCompassZoneCode{Code: r.ReadInt32()})
}
