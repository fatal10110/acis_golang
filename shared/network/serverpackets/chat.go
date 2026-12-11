package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// CreatureSay is a chat line shown in the chat window and, when it names a
// speaker in view, over the speaker's head.
type CreatureSay struct {
	// ObjectID is the speaker, 0 for none.
	ObjectID int32
	// SayType is the chat channel.
	SayType int32
	// Name is shown before Text.
	Name string
	Text string
}

// EncodeCreatureSay writes a CreatureSay payload.
func EncodeCreatureSay(w *wire.Writer, p CreatureSay) {
	w.WriteUint8(opcode.GameServerCreatureSay)
	w.WriteInt32(p.ObjectID)
	w.WriteInt32(p.SayType)
	w.WriteString(p.Name)
	w.WriteString(p.Text)
}

// DecodeCreatureSay parses a CreatureSay payload.
func DecodeCreatureSay(payload []byte) (CreatureSay, error) {
	r := newReader("CreatureSay", opcode.GameServerCreatureSay, payload)
	p := CreatureSay{ObjectID: r.ReadInt32(), SayType: r.ReadInt32(), Name: r.ReadString(), Text: r.ReadString()}
	return decoded(&r, p)
}
