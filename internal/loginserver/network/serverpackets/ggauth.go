package serverpackets

import "github.com/fatal10110/acis_golang/shared/opcode"

// OpcodeGGAuth is the wire opcode for GGAuth, the (no-op) GameGuard
// challenge response.
const OpcodeGGAuth = opcode.LoginServerGGAuth

// EncodeGGAuth builds the GGAuth packet for response, carrying back the
// connection's Init session id.
func EncodeGGAuth(response int32) []byte {
	w := newWriter(OpcodeGGAuth)
	w.WriteInt32(response)
	w.WriteInt32(0)
	w.WriteInt32(0)
	w.WriteInt32(0)
	w.WriteInt32(0)
	return w.Bytes()
}
