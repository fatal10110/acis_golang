package clientpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeLogout is the wire opcode sent when the client asks to leave the
// game world and close the game connection.
const OpcodeLogout = opcode.GameClientLogout

// EncodeLogout writes a Logout payload. The server reads nothing past the
// opcode, so the packet has no struct and no decoder.
func EncodeLogout(w *wire.Writer) {
	w.WriteUint8(OpcodeLogout)
}
