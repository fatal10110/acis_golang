package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// ExShowScreenMessage shows a custom text at the top center of the screen,
// at the normal size, with no upper effect and no fading.
type ExShowScreenMessage struct {
	DurationMs int32
	Text       string
}

// The fixed values of a custom text: its type, and no system message.
const (
	screenMessageCustomText      = 1
	screenMessageNoSystemMessage = -1
)

// EncodeExShowScreenMessage writes an ExShowScreenMessage payload.
func EncodeExShowScreenMessage(w *wire.Writer, p ExShowScreenMessage) {
	writeExtended(w, opcode.GameServerExShowScreenMessage)
	w.WriteInt32(screenMessageCustomText)
	w.WriteInt32(screenMessageNoSystemMessage)
	w.WriteInt32(wireconst.ScreenMessagePositionTopCenter)
	w.WriteInt32(0) // not hidden
	w.WriteInt32(0) // normal size
	w.WriteInt32(0)
	w.WriteInt32(0)
	w.WriteInt32(0) // no upper effect
	w.WriteInt32(p.DurationMs)
	w.WriteInt32(0) // no fading
	w.WriteString(p.Text)
}

// DecodeExShowScreenMessage parses an ExShowScreenMessage payload.
func DecodeExShowScreenMessage(payload []byte) (ExShowScreenMessage, error) {
	r := newExtendedReader("ExShowScreenMessage", opcode.GameServerExShowScreenMessage, payload)
	r.fixed(screenMessageCustomText)
	r.fixed(screenMessageNoSystemMessage)
	r.fixed(wireconst.ScreenMessagePositionTopCenter)
	for range 5 {
		r.fixed(0)
	}
	p := ExShowScreenMessage{DurationMs: r.ReadInt32()}
	r.fixed(0)
	p.Text = r.ReadString()
	return decoded(&r, p)
}
