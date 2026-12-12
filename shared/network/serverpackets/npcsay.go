package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// NpcSay is a chat line spoken by a live NPC or summon.
type NpcSay struct {
	ObjectID int32
	// SayType is one of wireconst.SayType*.
	SayType int32
	// TemplateID is the speaker's template id as the client knows it,
	// offset by 1000000.
	TemplateID int32
	Text       string
}

// EncodeNpcSay writes an NpcSay payload.
func EncodeNpcSay(w *wire.Writer, p NpcSay) {
	w.WriteUint8(opcode.GameServerNpcSay)
	w.WriteInt32(p.ObjectID)
	w.WriteInt32(p.SayType)
	w.WriteInt32(p.TemplateID)
	w.WriteString(p.Text)
}

// DecodeNpcSay parses an NpcSay payload.
func DecodeNpcSay(payload []byte) (NpcSay, error) {
	r := newReader("NpcSay", opcode.GameServerNpcSay, payload)
	return decoded(&r, NpcSay{ObjectID: r.ReadInt32(), SayType: r.ReadInt32(), TemplateID: r.ReadInt32(), Text: r.ReadString()})
}
