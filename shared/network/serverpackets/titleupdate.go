package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// TitleUpdate redraws a creature's title.
type TitleUpdate struct {
	ObjectID int32
	Title    string
}

// EncodeTitleUpdate writes a TitleUpdate payload.
func EncodeTitleUpdate(w *wire.Writer, p TitleUpdate) {
	w.WriteUint8(opcode.GameServerTitleUpdate)
	w.WriteInt32(p.ObjectID)
	w.WriteString(p.Title)
}

// DecodeTitleUpdate parses a TitleUpdate payload.
func DecodeTitleUpdate(payload []byte) (TitleUpdate, error) {
	r := newReader("TitleUpdate", opcode.GameServerTitleUpdate, payload)
	return decoded(&r, TitleUpdate{ObjectID: r.ReadInt32(), Title: r.ReadString()})
}
