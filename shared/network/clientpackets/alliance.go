package clientpackets

import (
	"fmt"

	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// Alliance packet opcodes, valid once a client is in game.
const (
	OpcodeRequestJoinAlly       = opcode.GameClientRequestJoinAlly
	OpcodeRequestAnswerJoinAlly = opcode.GameClientRequestAnswerJoinAlly
	OpcodeAllyLeave             = opcode.GameClientAllyLeave
	OpcodeAllyDismiss           = opcode.GameClientAllyDismiss
	OpcodeRequestDismissAlly    = opcode.GameClientRequestDismissAlly
	OpcodeRequestSetAllyCrest   = opcode.GameClientRequestSetAllyCrest
	OpcodeRequestAllyInfo       = opcode.GameClientRequestAllyInfo
)

// AllyCrestMaxLength is the largest alliance crest image an upload
// carries; a longer declared length is read as no image at all.
const AllyCrestMaxLength = 192

// RequestJoinAlly invites the leader of another clan into the requester's
// alliance.
type RequestJoinAlly struct {
	TargetID int32
}

// DecodeRequestJoinAlly parses a raw RequestJoinAlly payload (opcode byte
// included).
func DecodeRequestJoinAlly(payload []byte) (RequestJoinAlly, error) {
	r := newReader(payload)
	req := RequestJoinAlly{TargetID: r.ReadInt32()}
	if err := r.Err(); err != nil {
		return RequestJoinAlly{}, fmt.Errorf("clientpackets: RequestJoinAlly: %w", err)
	}
	return req, nil
}

// EncodeRequestJoinAlly writes the payload DecodeRequestJoinAlly parses.
func EncodeRequestJoinAlly(w *wire.Writer, req RequestJoinAlly) {
	w.WriteUint8(OpcodeRequestJoinAlly)
	w.WriteInt32(req.TargetID)
}

// RequestAnswerJoinAlly answers an alliance invitation: 0 refuses.
type RequestAnswerJoinAlly struct {
	Answer int32
}

// DecodeRequestAnswerJoinAlly parses a raw RequestAnswerJoinAlly payload
// (opcode byte included).
func DecodeRequestAnswerJoinAlly(payload []byte) (RequestAnswerJoinAlly, error) {
	r := newReader(payload)
	req := RequestAnswerJoinAlly{Answer: r.ReadInt32()}
	if err := r.Err(); err != nil {
		return RequestAnswerJoinAlly{}, fmt.Errorf("clientpackets: RequestAnswerJoinAlly: %w", err)
	}
	return req, nil
}

// EncodeRequestAnswerJoinAlly writes the payload
// DecodeRequestAnswerJoinAlly parses.
func EncodeRequestAnswerJoinAlly(w *wire.Writer, req RequestAnswerJoinAlly) {
	w.WriteUint8(OpcodeRequestAnswerJoinAlly)
	w.WriteInt32(req.Answer)
}

// AllyDismiss dismisses the clan named Name from the requester's alliance.
type AllyDismiss struct {
	Name string
}

// DecodeAllyDismiss parses a raw AllyDismiss payload (opcode byte
// included).
func DecodeAllyDismiss(payload []byte) (AllyDismiss, error) {
	r := newReader(payload)
	req := AllyDismiss{Name: r.ReadString()}
	if err := r.Err(); err != nil {
		return AllyDismiss{}, fmt.Errorf("clientpackets: AllyDismiss: %w", err)
	}
	return req, nil
}

// EncodeAllyDismiss writes the payload DecodeAllyDismiss parses.
func EncodeAllyDismiss(w *wire.Writer, req AllyDismiss) {
	w.WriteUint8(OpcodeAllyDismiss)
	w.WriteString(req.Name)
}

// DecodeRequestSetAllyCrest parses a raw RequestSetAllyCrest payload
// (opcode byte included).
func DecodeRequestSetAllyCrest(payload []byte) (CrestUpload, error) {
	return readCrestUpload(newReader(payload), "RequestSetAllyCrest", AllyCrestMaxLength)
}

// EncodeRequestSetAllyCrest writes the payload
// DecodeRequestSetAllyCrest parses.
func EncodeRequestSetAllyCrest(w *wire.Writer, req CrestUpload) {
	w.WriteUint8(OpcodeRequestSetAllyCrest)
	writeCrestUpload(w, req)
}
