package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// SSQInfo is the seven-signs sky the client shows (see the wireconst SSQSky
// values).
type SSQInfo struct {
	Sky uint16
}

// EncodeSSQInfo writes an SSQInfo payload.
func EncodeSSQInfo(w *wire.Writer, p SSQInfo) {
	w.WriteUint8(opcode.GameServerSSQInfo)
	w.WriteUint16(p.Sky)
}

// DecodeSSQInfo parses an SSQInfo payload.
func DecodeSSQInfo(payload []byte) (SSQInfo, error) {
	r := newReader("SSQInfo", opcode.GameServerSSQInfo, payload)
	return decoded(&r, SSQInfo{Sky: r.ReadUint16()})
}
