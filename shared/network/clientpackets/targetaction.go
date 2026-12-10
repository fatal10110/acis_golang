package clientpackets

import (
	"fmt"

	"github.com/fatal10110/acis_golang/shared/wire"
)

const targetActionSize = 4*4 + 1

// Action is the normal client click/action request against a world object.
type Action struct {
	ObjectID         int32
	OriginX, OriginY int32
	OriginZ          int32
	Shift            bool
}

// DecodeAction parses a raw Action payload (opcode byte included).
func DecodeAction(payload []byte) (Action, error) {
	req, err := decodeTargetAction(payload, "Action")
	return Action(req), err
}

// EncodeAction writes the payload DecodeAction parses.
func EncodeAction(w *wire.Writer, req Action) {
	encodeTargetAction(w, OpcodeAction, targetAction(req))
}

// AttackRequest is the client physical-attack request against a world object.
type AttackRequest struct {
	ObjectID         int32
	OriginX, OriginY int32
	OriginZ          int32
	Shift            bool
}

// DecodeAttackRequest parses a raw AttackRequest payload (opcode byte included).
func DecodeAttackRequest(payload []byte) (AttackRequest, error) {
	req, err := decodeTargetAction(payload, "AttackRequest")
	return AttackRequest(req), err
}

// EncodeAttackRequest writes the payload DecodeAttackRequest parses.
func EncodeAttackRequest(w *wire.Writer, req AttackRequest) {
	encodeTargetAction(w, OpcodeAttackRequest, targetAction(req))
}

type targetAction struct {
	ObjectID         int32
	OriginX, OriginY int32
	OriginZ          int32
	Shift            bool
}

func decodeTargetAction(payload []byte, name string) (targetAction, error) {
	r := newReader(payload)
	if r.Remaining() < targetActionSize {
		return targetAction{}, fmt.Errorf("clientpackets: %s: need %d bytes, got %d: %w", name, targetActionSize, r.Remaining(), wire.ErrShortPacket)
	}
	req := targetAction{
		ObjectID: r.ReadInt32(),
		OriginX:  r.ReadInt32(),
		OriginY:  r.ReadInt32(),
		OriginZ:  r.ReadInt32(),
		Shift:    r.ReadUint8() != 0,
	}
	if err := r.Err(); err != nil {
		return targetAction{}, fmt.Errorf("clientpackets: %s: %w", name, err)
	}
	return req, nil
}

// RequestTargetCancel asks the server to clear the current target.
type RequestTargetCancel struct {
	Unselect uint16
}

// DecodeRequestTargetCancel parses a raw RequestTargetCancel payload (opcode
// byte included).
func DecodeRequestTargetCancel(payload []byte) (RequestTargetCancel, error) {
	r := newReader(payload)
	if r.Remaining() < 2 {
		return RequestTargetCancel{}, fmt.Errorf("clientpackets: RequestTargetCancel: need 2 bytes, got %d: %w", r.Remaining(), wire.ErrShortPacket)
	}
	req := RequestTargetCancel{Unselect: r.ReadUint16()}
	if err := r.Err(); err != nil {
		return RequestTargetCancel{}, fmt.Errorf("clientpackets: RequestTargetCancel: %w", err)
	}
	return req, nil
}

// EncodeRequestTargetCancel writes the payload
// DecodeRequestTargetCancel parses.
func EncodeRequestTargetCancel(w *wire.Writer, req RequestTargetCancel) {
	w.WriteUint8(OpcodeRequestTargetCancel)
	w.WriteUint16(req.Unselect)
}

func encodeTargetAction(w *wire.Writer, op byte, req targetAction) {
	w.WriteUint8(op)
	writeInt32s(w, req.ObjectID, req.OriginX, req.OriginY, req.OriginZ)
	w.WriteUint8(wire.BoolByte(req.Shift))
}
