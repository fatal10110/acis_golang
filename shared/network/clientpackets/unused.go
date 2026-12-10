package clientpackets

import (
	"errors"
	"fmt"

	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// Opcodes of requests that ask the server for nothing. The client sends
// them, so they are accepted, but nothing a client can observe follows.
const (
	// OpcodeRequestDismissParty and OpcodeMessengerDialog build no request
	// at all: nothing reads their bodies and nothing runs for them.
	OpcodeRequestDismissParty = opcode.GameClientRequestDismissParty
	OpcodeMessengerDialog     = opcode.GameClientMessengerDialog
	// OpcodeSnoopQuit reads one int32 and runs nothing.
	OpcodeSnoopQuit = opcode.GameClientSnoopQuit
	// OpcodeRequestPCCafeCouponUse reads one string and runs nothing.
	OpcodeRequestPCCafeCouponUse = opcode.GameClientRequestPCCafeCouponUse
)

// ErrDiscarded marks a request that was read in full but whose contents are
// refused before anything is done with them: the frame counts as read, so the
// player acted, yet the request is dropped without an answer.
var ErrDiscarded = errors.New("request discarded")

// discarded marks err, a refusal of a request's contents, as ErrDiscarded.
func discarded(err error) error {
	return fmt.Errorf("%w: %w", err, ErrDiscarded)
}

// DecodeSnoopQuit reads a raw SnoopQuit payload (opcode byte included): one
// int32 nothing uses.
func DecodeSnoopQuit(payload []byte) (struct{}, error) {
	r := newReader(payload)
	r.ReadInt32()
	if err := r.Err(); err != nil {
		return struct{}{}, fmt.Errorf("clientpackets: SnoopQuit: %w", err)
	}
	return struct{}{}, nil
}

// EncodeSnoopQuit writes the payload DecodeSnoopQuit parses.
// The one field, which the decoder drops, is written as zero.
func EncodeSnoopQuit(w *wire.Writer, _ struct{}) {
	w.WriteUint8(OpcodeSnoopQuit)
	w.WriteInt32(0)
}

// DecodeRequestPCCafeCouponUse reads a raw RequestPCCafeCouponUse payload
// (extended opcode included): one string nothing uses.
func DecodeRequestPCCafeCouponUse(payload []byte) (struct{}, error) {
	const name = "RequestPCCafeCouponUse"
	r, err := newExtendedReader(payload, name, OpcodeRequestPCCafeCouponUse, 2)
	if err != nil {
		return struct{}{}, err
	}
	r.ReadString()
	if err := r.Err(); err != nil {
		return struct{}{}, fmt.Errorf("clientpackets: %s: %w", name, err)
	}
	return struct{}{}, nil
}

// EncodeRequestPCCafeCouponUse writes the payload
// DecodeRequestPCCafeCouponUse parses.
// The coupon code, which the decoder drops, is written empty.
func EncodeRequestPCCafeCouponUse(w *wire.Writer, _ struct{}) {
	writeExtended(w, OpcodeRequestPCCafeCouponUse)
	w.WriteString("")
}
