package clientpackets

import (
	"fmt"

	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeRequestGameStart is the wire opcode for RequestGameStart, valid once
// a client is authenticated; it picks the character slot to enter the world
// with.
const OpcodeRequestGameStart = opcode.GameClientRequestGameStart

// requestGameStartSize is the slot field plus three trailing fields the
// client always sends but this server has no use for.
const requestGameStartSize = 4 + 2 + 4 + 4 + 4

// RequestGameStart asks to enter the world with the character in the given
// character-list slot.
type RequestGameStart struct {
	Slot int32
}

// DecodeRequestGameStart parses a raw RequestGameStart payload (opcode byte
// included). The trailing fields after the slot are read and discarded.
func DecodeRequestGameStart(payload []byte) (RequestGameStart, error) {
	r := newReader(payload)
	if r.Remaining() < requestGameStartSize {
		return RequestGameStart{}, fmt.Errorf("clientpackets: RequestGameStart: need %d bytes, got %d: %w", requestGameStartSize, r.Remaining(), wire.ErrShortPacket)
	}
	slot := r.ReadInt32()
	r.ReadUint16()
	r.ReadInt32()
	r.ReadInt32()
	r.ReadInt32()
	return RequestGameStart{Slot: slot}, nil
}

// EncodeRequestGameStart writes the payload DecodeRequestGameStart parses.
// The fields after the slot, which the decoder drops, are written as zero.
func EncodeRequestGameStart(w *wire.Writer, req RequestGameStart) {
	w.WriteUint8(OpcodeRequestGameStart)
	w.WriteInt32(req.Slot)
	w.WriteUint16(0)
	writeInt32s(w, 0, 0, 0)
}
