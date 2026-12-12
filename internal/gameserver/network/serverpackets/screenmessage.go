package serverpackets

import (
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeExShowScreenMessage is the extended opcode of an on-screen
// message.
const OpcodeExShowScreenMessage = opcode.GameServerExShowScreenMessage

// FrameExShowScreenMessage shows text at the top center of the screen for
// durationMs milliseconds, as a custom text.
func FrameExShowScreenMessage(text string, durationMs int32) wire.Frame {
	w := newWriter()
	layout.EncodeExShowScreenMessage(w, layout.ExShowScreenMessage{DurationMs: durationMs, Text: text})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
