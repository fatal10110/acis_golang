package clientpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeEnterWorld is the wire opcode for EnterWorld, valid once a
// character has been selected and its world data is loading. It carries no
// payload beyond the opcode: it simply signals that the client has finished
// loading and is ready for the world-entry packet burst.
const OpcodeEnterWorld = opcode.GameClientEnterWorld

// EncodeEnterWorld writes an EnterWorld payload. The server reads nothing
// past the opcode, so the packet has no struct and no decoder.
func EncodeEnterWorld(w *wire.Writer) {
	w.WriteUint8(OpcodeEnterWorld)
}
