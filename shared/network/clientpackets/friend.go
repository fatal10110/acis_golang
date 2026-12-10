package clientpackets

import (
	"fmt"

	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// Friend and block list request opcodes.
const (
	OpcodeRequestFriendInvite       = opcode.GameClientRequestFriendInvite
	OpcodeRequestAnswerFriendInvite = opcode.GameClientRequestAnswerFriendInvite
	OpcodeRequestFriendList         = opcode.GameClientRequestFriendList
	OpcodeRequestFriendDel          = opcode.GameClientRequestFriendDel
	OpcodeRequestBlock              = opcode.GameClientRequestBlock
	OpcodeRequestSendL2FriendSay    = opcode.GameClientRequestSendL2FriendSay
)

// RequestFriendInvite invites the named player onto the sender's friend
// list.
type RequestFriendInvite struct {
	Name string
}

// DecodeRequestFriendInvite parses a raw RequestFriendInvite payload (opcode
// byte included).
func DecodeRequestFriendInvite(payload []byte) (RequestFriendInvite, error) {
	r := newReader(payload)
	req := RequestFriendInvite{Name: r.ReadString()}
	if err := r.Err(); err != nil {
		return RequestFriendInvite{}, fmt.Errorf("clientpackets: RequestFriendInvite: %w", err)
	}
	return req, nil
}

// EncodeRequestFriendInvite writes the payload
// DecodeRequestFriendInvite parses.
func EncodeRequestFriendInvite(w *wire.Writer, req RequestFriendInvite) {
	w.WriteUint8(OpcodeRequestFriendInvite)
	w.WriteString(req.Name)
}

// RequestAnswerFriendInvite answers the friend invitation the sender holds;
// Response 1 accepts.
type RequestAnswerFriendInvite struct {
	Response int32
}

// DecodeRequestAnswerFriendInvite parses a raw RequestAnswerFriendInvite
// payload (opcode byte included).
func DecodeRequestAnswerFriendInvite(payload []byte) (RequestAnswerFriendInvite, error) {
	r := newReader(payload)
	req := RequestAnswerFriendInvite{Response: r.ReadInt32()}
	if err := r.Err(); err != nil {
		return RequestAnswerFriendInvite{}, fmt.Errorf("clientpackets: RequestAnswerFriendInvite: %w", err)
	}
	return req, nil
}

// EncodeRequestAnswerFriendInvite writes the payload
// DecodeRequestAnswerFriendInvite parses.
func EncodeRequestAnswerFriendInvite(w *wire.Writer, req RequestAnswerFriendInvite) {
	w.WriteUint8(OpcodeRequestAnswerFriendInvite)
	w.WriteInt32(req.Response)
}

// RequestFriendDel removes the named character from the sender's friend
// list.
type RequestFriendDel struct {
	Name string
}

// DecodeRequestFriendDel parses a raw RequestFriendDel payload (opcode byte
// included).
func DecodeRequestFriendDel(payload []byte) (RequestFriendDel, error) {
	r := newReader(payload)
	req := RequestFriendDel{Name: r.ReadString()}
	if err := r.Err(); err != nil {
		return RequestFriendDel{}, fmt.Errorf("clientpackets: RequestFriendDel: %w", err)
	}
	return req, nil
}

// EncodeRequestFriendDel writes the payload DecodeRequestFriendDel parses.
func EncodeRequestFriendDel(w *wire.Writer, req RequestFriendDel) {
	w.WriteUint8(OpcodeRequestFriendDel)
	w.WriteString(req.Name)
}

// RequestBlock types.
const (
	BlockAdd        int32 = 0
	BlockRemove     int32 = 1
	BlockList       int32 = 2
	BlockAll        int32 = 3
	BlockAllRelease int32 = 4
)

// RequestBlock is one /block, /unblock, /blocklist, /allblock or
// /allunblock command. Name is read only for a block or an unblock.
type RequestBlock struct {
	Type int32
	Name string
}

// DecodeRequestBlock parses a raw RequestBlock payload (opcode byte
// included).
func DecodeRequestBlock(payload []byte) (RequestBlock, error) {
	r := newReader(payload)
	req := RequestBlock{Type: r.ReadInt32()}
	if req.Type == BlockAdd || req.Type == BlockRemove {
		req.Name = r.ReadString()
	}
	if err := r.Err(); err != nil {
		return RequestBlock{}, fmt.Errorf("clientpackets: RequestBlock: %w", err)
	}
	return req, nil
}

// EncodeRequestBlock writes the payload DecodeRequestBlock parses.
// Name is on the wire for BlockAdd and BlockRemove only.
func EncodeRequestBlock(w *wire.Writer, req RequestBlock) {
	w.WriteUint8(OpcodeRequestBlock)
	w.WriteInt32(req.Type)
	if req.Type == BlockAdd || req.Type == BlockRemove {
		w.WriteString(req.Name)
	}
}

// RequestSendL2FriendSay sends a private message to a friend.
type RequestSendL2FriendSay struct {
	Message   string
	Recipient string
}

// DecodeRequestSendL2FriendSay parses a raw RequestSendL2FriendSay payload
// (opcode byte included).
func DecodeRequestSendL2FriendSay(payload []byte) (RequestSendL2FriendSay, error) {
	r := newReader(payload)
	req := RequestSendL2FriendSay{Message: r.ReadString()}
	req.Recipient = r.ReadString()
	if err := r.Err(); err != nil {
		return RequestSendL2FriendSay{}, fmt.Errorf("clientpackets: RequestSendL2FriendSay: %w", err)
	}
	return req, nil
}

// EncodeRequestSendL2FriendSay writes the payload
// DecodeRequestSendL2FriendSay parses.
func EncodeRequestSendL2FriendSay(w *wire.Writer, req RequestSendL2FriendSay) {
	w.WriteUint8(OpcodeRequestSendL2FriendSay)
	w.WriteString(req.Message)
	w.WriteString(req.Recipient)
}
