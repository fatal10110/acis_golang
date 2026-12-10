package clientpackets

import (
	"fmt"

	"github.com/fatal10110/acis_golang/shared/wire"
)

const rotatingSize = 2 * 4

// StartRotating reports the beginning of client-side character rotation.
type StartRotating struct {
	Degree int32
	Side   int32
}

// DecodeStartRotating parses a raw start-rotation payload (opcode byte
// included).
func DecodeStartRotating(payload []byte) (StartRotating, error) {
	r := newReader(payload)
	if r.Remaining() < rotatingSize {
		return StartRotating{}, fmt.Errorf("clientpackets: StartRotating: need %d bytes, got %d: %w", rotatingSize, r.Remaining(), wire.ErrShortPacket)
	}
	req := StartRotating{
		Degree: r.ReadInt32(),
		Side:   r.ReadInt32(),
	}
	if err := r.Err(); err != nil {
		return StartRotating{}, fmt.Errorf("clientpackets: StartRotating: %w", err)
	}
	return req, nil
}

// EncodeStartRotating writes the payload DecodeStartRotating parses.
func EncodeStartRotating(w *wire.Writer, req StartRotating) {
	w.WriteUint8(OpcodeStartRotating)
	writeInt32s(w, req.Degree, req.Side)
}

// FinishRotating reports the final client-side character heading.
type FinishRotating struct {
	Degree int32
	Side   int32
}

// DecodeFinishRotating parses a raw finish-rotation payload (opcode byte
// included).
func DecodeFinishRotating(payload []byte) (FinishRotating, error) {
	r := newReader(payload)
	if r.Remaining() < rotatingSize {
		return FinishRotating{}, fmt.Errorf("clientpackets: FinishRotating: need %d bytes, got %d: %w", rotatingSize, r.Remaining(), wire.ErrShortPacket)
	}
	req := FinishRotating{
		Degree: r.ReadInt32(),
		Side:   r.ReadInt32(),
	}
	if err := r.Err(); err != nil {
		return FinishRotating{}, fmt.Errorf("clientpackets: FinishRotating: %w", err)
	}
	return req, nil
}

// EncodeFinishRotating writes the payload DecodeFinishRotating parses.
func EncodeFinishRotating(w *wire.Writer, req FinishRotating) {
	w.WriteUint8(OpcodeFinishRotating)
	writeInt32s(w, req.Degree, req.Side)
}
