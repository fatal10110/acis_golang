package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// EncodeExMailArrived writes an ExMailArrived payload, the mail popup.
func EncodeExMailArrived(w *wire.Writer) {
	writeExtended(w, opcode.GameServerExMailArrived)
}

// DecodeExMailArrived parses an ExMailArrived payload.
func DecodeExMailArrived(payload []byte) error {
	return decodeBareExtended("ExMailArrived", opcode.GameServerExMailArrived, payload)
}

// EncodeExShowQuestInfo writes an ExShowQuestInfo payload, which opens the
// client's own quest information window.
func EncodeExShowQuestInfo(w *wire.Writer) {
	writeExtended(w, opcode.GameServerExShowQuestInfo)
}

// DecodeExShowQuestInfo parses an ExShowQuestInfo payload.
func DecodeExShowQuestInfo(payload []byte) error {
	return decodeBareExtended("ExShowQuestInfo", opcode.GameServerExShowQuestInfo, payload)
}
