package clientpackets

import (
	"fmt"

	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

const (
	// OpcodeRequestPledgeCrest is the wire opcode for RequestPledgeCrest,
	// valid once a client is authenticated.
	OpcodeRequestPledgeCrest = opcode.GameClientRequestPledgeCrest
	// OpcodeRequestAllyCrest is the wire opcode for RequestAllyCrest, valid
	// once a client is in game.
	OpcodeRequestAllyCrest = opcode.GameClientRequestAllyCrest
)

const (
	requestCrestIDSize            = 4
	requestExPledgeCrestLargeSize = 6
)

// RequestPledgeCrest asks the server to send the small pledge crest data for
// a crest id.
type RequestPledgeCrest struct {
	CrestID int32
}

// RequestAllyCrest asks the server to send the alliance crest data for a
// crest id.
type RequestAllyCrest struct {
	CrestID int32
}

// RequestExPledgeCrestLarge asks the server to send the large pledge crest
// data for a crest id.
type RequestExPledgeCrestLarge struct {
	CrestID int32
}

// DecodeRequestPledgeCrest parses a raw RequestPledgeCrest payload (opcode
// byte included).
func DecodeRequestPledgeCrest(payload []byte) (RequestPledgeCrest, error) {
	r := newReader(payload)
	if r.Remaining() < requestCrestIDSize {
		return RequestPledgeCrest{}, fmt.Errorf("clientpackets: RequestPledgeCrest: need %d bytes, got %d: %w", requestCrestIDSize, r.Remaining(), wire.ErrShortPacket)
	}
	return RequestPledgeCrest{CrestID: r.ReadInt32()}, nil
}

// EncodeRequestPledgeCrest writes the payload
// DecodeRequestPledgeCrest parses.
func EncodeRequestPledgeCrest(w *wire.Writer, req RequestPledgeCrest) {
	w.WriteUint8(OpcodeRequestPledgeCrest)
	w.WriteInt32(req.CrestID)
}

// DecodeRequestAllyCrest parses a raw RequestAllyCrest payload (opcode byte
// included).
func DecodeRequestAllyCrest(payload []byte) (RequestAllyCrest, error) {
	r := newReader(payload)
	if r.Remaining() < requestCrestIDSize {
		return RequestAllyCrest{}, fmt.Errorf("clientpackets: RequestAllyCrest: need %d bytes, got %d: %w", requestCrestIDSize, r.Remaining(), wire.ErrShortPacket)
	}
	return RequestAllyCrest{CrestID: r.ReadInt32()}, nil
}

// EncodeRequestAllyCrest writes the payload DecodeRequestAllyCrest parses.
func EncodeRequestAllyCrest(w *wire.Writer, req RequestAllyCrest) {
	w.WriteUint8(OpcodeRequestAllyCrest)
	w.WriteInt32(req.CrestID)
}

// DecodeRequestExPledgeCrestLarge parses a raw extended
// RequestExPledgeCrestLarge payload (opcode byte included).
func DecodeRequestExPledgeCrestLarge(payload []byte) (RequestExPledgeCrestLarge, error) {
	r := newReader(payload)
	if r.Remaining() < requestExPledgeCrestLargeSize {
		return RequestExPledgeCrestLarge{}, fmt.Errorf("clientpackets: RequestExPledgeCrestLarge: need %d bytes, got %d: %w", requestExPledgeCrestLargeSize, r.Remaining(), wire.ErrShortPacket)
	}
	if second := r.ReadUint16(); second != OpcodeRequestExPledgeCrestLarge {
		return RequestExPledgeCrestLarge{}, fmt.Errorf("clientpackets: RequestExPledgeCrestLarge: extended opcode %#x", second)
	}
	return RequestExPledgeCrestLarge{CrestID: r.ReadInt32()}, nil
}

// EncodeRequestExPledgeCrestLarge writes the payload
// DecodeRequestExPledgeCrestLarge parses.
func EncodeRequestExPledgeCrestLarge(w *wire.Writer, req RequestExPledgeCrestLarge) {
	writeExtended(w, OpcodeRequestExPledgeCrestLarge)
	w.WriteInt32(req.CrestID)
}
