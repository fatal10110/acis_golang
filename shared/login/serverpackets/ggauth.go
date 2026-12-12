package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeGGAuth is the wire opcode for GGAuth, the (no-op) GameGuard
// challenge response.
const OpcodeGGAuth = opcode.LoginServerGGAuth

const ggAuthSize = 1 + 5*4

// GGAuth answers AuthGameGuard.
type GGAuth struct {
	// Response carries back the connection's Init session id.
	Response int32
}

// EncodeGGAuth appends the GGAuth payload to w.
func EncodeGGAuth(w *wire.Writer, v GGAuth) {
	w.WriteUint8(OpcodeGGAuth)
	w.WriteInt32(v.Response)
	w.WriteInt32(0)
	w.WriteInt32(0)
	w.WriteInt32(0)
	w.WriteInt32(0)
}

// DecodeGGAuth reads a GGAuth payload.
func DecodeGGAuth(payload []byte) (GGAuth, error) {
	r := newReader("GGAuth", OpcodeGGAuth, payload)
	p := GGAuth{Response: r.ReadInt32()}
	for range 4 {
		r.fixed(0)
	}
	return decoded(&r, p)
}
