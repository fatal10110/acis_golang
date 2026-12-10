package serverpackets

import (
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeCharCreateOk is the wire opcode for CharCreateOk, acknowledging a
// successful character creation.
const OpcodeCharCreateOk = opcode.GameServerCharCreateOk

// FrameCharCreateOk builds the CharCreateOk packet as an owned frame.
func FrameCharCreateOk() wire.Frame {
	w := newWriter()
	layout.EncodeCharCreateOk(w)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
