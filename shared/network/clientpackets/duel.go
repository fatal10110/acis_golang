package clientpackets

import (
	"fmt"

	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// Duel client packet sub-opcodes.
const (
	OpcodeRequestDuelStart       = opcode.GameClientRequestDuelStart
	OpcodeRequestDuelAnswerStart = opcode.GameClientRequestDuelAnswerStart
	OpcodeRequestDuelSurrender   = opcode.GameClientRequestDuelSurrender
)

// RequestDuelStart challenges the player named Target to a duel, or its
// party to a party duel.
type RequestDuelStart struct {
	Target string
	Party  bool
}

// DecodeRequestDuelStart parses a raw RequestDuelStart payload (opcode byte
// and sub-opcode included).
func DecodeRequestDuelStart(payload []byte) (RequestDuelStart, error) {
	r, err := newExtendedReader(payload, "RequestDuelStart", OpcodeRequestDuelStart, 2)
	if err != nil {
		return RequestDuelStart{}, err
	}
	req := RequestDuelStart{Target: r.ReadString()}
	if r.Remaining() < 4 {
		return RequestDuelStart{}, fmt.Errorf("clientpackets: RequestDuelStart: need 4 bytes after the name, got %d: %w", r.Remaining(), wire.ErrShortPacket)
	}
	req.Party = r.ReadInt32() == 1
	if err := r.Err(); err != nil {
		return RequestDuelStart{}, fmt.Errorf("clientpackets: RequestDuelStart: %w", err)
	}
	return req, nil
}

// EncodeRequestDuelStart writes the payload DecodeRequestDuelStart parses.
func EncodeRequestDuelStart(w *wire.Writer, req RequestDuelStart) {
	writeExtended(w, OpcodeRequestDuelStart)
	w.WriteString(req.Target)
	w.WriteInt32(wire.BoolInt32(req.Party))
}

// RequestDuelAnswerStart answers a duel challenge: Accepted takes it. Party
// is the kind of duel the answer claims to take.
type RequestDuelAnswerStart struct {
	Party    bool
	Accepted bool
}

// DecodeRequestDuelAnswerStart parses a raw RequestDuelAnswerStart payload
// (opcode byte and sub-opcode included). Its second field is unused.
func DecodeRequestDuelAnswerStart(payload []byte) (RequestDuelAnswerStart, error) {
	r, err := newExtendedReader(payload, "RequestDuelAnswerStart", OpcodeRequestDuelAnswerStart, 2+12)
	if err != nil {
		return RequestDuelAnswerStart{}, err
	}
	party := r.ReadInt32() == 1
	r.ReadInt32()
	return RequestDuelAnswerStart{Party: party, Accepted: r.ReadInt32() == 1}, nil
}

// EncodeRequestDuelAnswerStart writes the payload
// DecodeRequestDuelAnswerStart parses.
// The middle field, which the decoder drops, is written as zero.
func EncodeRequestDuelAnswerStart(w *wire.Writer, req RequestDuelAnswerStart) {
	writeExtended(w, OpcodeRequestDuelAnswerStart)
	writeInt32s(w, wire.BoolInt32(req.Party), 0, wire.BoolInt32(req.Accepted))
}
