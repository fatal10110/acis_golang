package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeCharDeleteOk is the wire opcode for CharDeleteOk, acknowledging a
// successful character deletion request.
const OpcodeCharDeleteOk = opcode.GameServerCharDeleteOk

// FrameCharDeleteOk builds the CharDeleteOk packet as an owned frame.
func FrameCharDeleteOk() wire.Frame {
	w := newFrameWriter(OpcodeCharDeleteOk)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
