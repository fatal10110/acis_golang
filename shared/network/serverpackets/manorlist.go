package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// manorMinSize is the wire size of a row with an empty name.
const manorMinSize = 6

// ExSendManorList names the manors. The wire numbers them from 1 in order.
type ExSendManorList struct {
	Names []string
}

// EncodeExSendManorList writes an ExSendManorList payload.
func EncodeExSendManorList(w *wire.Writer, p ExSendManorList) {
	writeExtended(w, opcode.GameServerExSendManorList)
	w.WriteInt32(int32(len(p.Names)))
	for i, name := range p.Names {
		w.WriteInt32(int32(i + 1))
		w.WriteString(name)
	}
}

// DecodeExSendManorList parses an ExSendManorList payload.
func DecodeExSendManorList(payload []byte) (ExSendManorList, error) {
	r := newExtendedReader("ExSendManorList", opcode.GameServerExSendManorList, payload)
	id := int32(0)
	return decoded(&r, ExSendManorList{Names: rows(&r, manorMinSize, func() string {
		id++
		r.fixed(id)
		return r.ReadString()
	})})
}
