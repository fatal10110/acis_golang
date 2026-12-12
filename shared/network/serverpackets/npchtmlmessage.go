package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// NpcHtmlMessage is an HTML dialog.
type NpcHtmlMessage struct {
	ObjectID int32
	HTML     string
	ItemID   int32
}

// EncodeNpcHtmlMessage writes a NpcHtmlMessage payload.
func EncodeNpcHtmlMessage(w *wire.Writer, p NpcHtmlMessage) {
	w.WriteUint8(opcode.GameServerNpcHtmlMessage)
	w.WriteInt32(p.ObjectID)
	w.WriteString(p.HTML)
	w.WriteInt32(p.ItemID)
}

// DecodeNpcHtmlMessage parses a NpcHtmlMessage payload.
func DecodeNpcHtmlMessage(payload []byte) (NpcHtmlMessage, error) {
	r := newReader("NpcHtmlMessage", opcode.GameServerNpcHtmlMessage, payload)
	return decoded(&r, NpcHtmlMessage{ObjectID: r.ReadInt32(), HTML: r.ReadString(), ItemID: r.ReadInt32()})
}
