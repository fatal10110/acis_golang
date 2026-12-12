package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// CharDeleteFail reports why a character deletion request was rejected.
type CharDeleteFail struct {
	Reason wireconst.CharDeleteFailReason
}

// EncodeCharDeleteFail writes a CharDeleteFail payload.
func EncodeCharDeleteFail(w *wire.Writer, p CharDeleteFail) {
	w.WriteUint8(opcode.GameServerCharDeleteFail)
	w.WriteInt32(int32(p.Reason))
}

// DecodeCharDeleteFail parses a CharDeleteFail payload.
func DecodeCharDeleteFail(payload []byte) (CharDeleteFail, error) {
	r := newReader("CharDeleteFail", opcode.GameServerCharDeleteFail, payload)
	return decoded(&r, CharDeleteFail{Reason: wireconst.CharDeleteFailReason(r.ReadInt32())})
}

// EncodeCharDeleteOk writes a CharDeleteOk payload, which acknowledges a
// successful character deletion request.
func EncodeCharDeleteOk(w *wire.Writer) {
	w.WriteUint8(opcode.GameServerCharDeleteOk)
}

// DecodeCharDeleteOk parses a CharDeleteOk payload.
func DecodeCharDeleteOk(payload []byte) error {
	return decodeBare("CharDeleteOk", opcode.GameServerCharDeleteOk, payload)
}
