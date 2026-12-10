package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeServerClose is the wire opcode for ServerClose, the empty frame a
// game client receives immediately before its connection is closed.
const OpcodeServerClose = opcode.GameServerServerClose

// FrameServerClose builds the ServerClose packet as an owned frame.
func FrameServerClose() wire.Frame {
	w := newFrameWriter(OpcodeServerClose)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
