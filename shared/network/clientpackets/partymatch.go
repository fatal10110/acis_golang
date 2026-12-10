package clientpackets

import (
	"fmt"

	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// Party-matching client packet opcodes.
const (
	OpcodeRequestListPartyWaiting = opcode.GameClientRequestListPartyWaiting
	OpcodeRequestManagePartyRoom  = opcode.GameClientRequestManagePartyRoom
	OpcodeRequestJoinPartyRoom    = opcode.GameClientRequestJoinPartyRoom

	OpcodeRequestOustFromPartyRoom            = opcode.GameClientRequestOustFromPartyRoom
	OpcodeRequestDismissPartyRoom             = opcode.GameClientRequestDismissPartyRoom
	OpcodeRequestWithdrawPartyRoom            = opcode.GameClientRequestWithdrawPartyRoom
	OpcodeRequestAskJoinPartyRoom             = opcode.GameClientRequestAskJoinPartyRoom
	OpcodeAnswerJoinPartyRoom                 = opcode.GameClientAnswerJoinPartyRoom
	OpcodeRequestListPartyMatchingWaitingRoom = opcode.GameClientRequestListPartyMatchingWaitingRoom
	OpcodeRequestExitPartyMatchingWaitingRoom = opcode.GameClientRequestExitPartyMatchingWaitingRoom
)

// RequestListPartyWaiting opens the party-matching window: the rooms at
// Location (or near the player, or anywhere) whose level range LevelMode
// filters.
type RequestListPartyWaiting struct {
	Auto      int32
	Location  int32
	LevelMode int32
}

// DecodeRequestListPartyWaiting parses a raw RequestListPartyWaiting
// payload (opcode byte included).
func DecodeRequestListPartyWaiting(payload []byte) (RequestListPartyWaiting, error) {
	r := newReader(payload)
	req := RequestListPartyWaiting{Auto: r.ReadInt32(), Location: r.ReadInt32(), LevelMode: r.ReadInt32()}
	if err := r.Err(); err != nil {
		return RequestListPartyWaiting{}, fmt.Errorf("clientpackets: RequestListPartyWaiting: %w", err)
	}
	return req, nil
}

// EncodeRequestListPartyWaiting writes the payload
// DecodeRequestListPartyWaiting parses.
func EncodeRequestListPartyWaiting(w *wire.Writer, req RequestListPartyWaiting) {
	w.WriteUint8(OpcodeRequestListPartyWaiting)
	writeInt32s(w, req.Auto, req.Location, req.LevelMode)
}

// RequestManagePartyRoom opens a room (RoomID 0) or revises the room
// RoomID.
type RequestManagePartyRoom struct {
	RoomID     int32
	MaxMembers int32
	MinLevel   int32
	MaxLevel   int32
	Loot       int32
	Title      string
}

// DecodeRequestManagePartyRoom parses a raw RequestManagePartyRoom payload
// (opcode byte included).
func DecodeRequestManagePartyRoom(payload []byte) (RequestManagePartyRoom, error) {
	r := newReader(payload)
	req := RequestManagePartyRoom{
		RoomID:     r.ReadInt32(),
		MaxMembers: r.ReadInt32(),
		MinLevel:   r.ReadInt32(),
		MaxLevel:   r.ReadInt32(),
		Loot:       r.ReadInt32(),
		Title:      r.ReadString(),
	}
	if err := r.Err(); err != nil {
		return RequestManagePartyRoom{}, fmt.Errorf("clientpackets: RequestManagePartyRoom: %w", err)
	}
	return req, nil
}

// EncodeRequestManagePartyRoom writes the payload
// DecodeRequestManagePartyRoom parses.
func EncodeRequestManagePartyRoom(w *wire.Writer, req RequestManagePartyRoom) {
	w.WriteUint8(OpcodeRequestManagePartyRoom)
	writeInt32s(w, req.RoomID, req.MaxMembers, req.MinLevel, req.MaxLevel, req.Loot)
	w.WriteString(req.Title)
}

// RequestJoinPartyRoom enters the room RoomID, or with RoomID 0 the first
// room the window's Location and LevelMode would list.
type RequestJoinPartyRoom struct {
	RoomID    int32
	Location  int32
	LevelMode int32
}

// DecodeRequestJoinPartyRoom parses a raw RequestJoinPartyRoom payload
// (opcode byte included).
func DecodeRequestJoinPartyRoom(payload []byte) (RequestJoinPartyRoom, error) {
	r := newReader(payload)
	req := RequestJoinPartyRoom{RoomID: r.ReadInt32(), Location: r.ReadInt32(), LevelMode: r.ReadInt32()}
	if err := r.Err(); err != nil {
		return RequestJoinPartyRoom{}, fmt.Errorf("clientpackets: RequestJoinPartyRoom: %w", err)
	}
	return req, nil
}

// EncodeRequestJoinPartyRoom writes the payload
// DecodeRequestJoinPartyRoom parses.
func EncodeRequestJoinPartyRoom(w *wire.Writer, req RequestJoinPartyRoom) {
	w.WriteUint8(OpcodeRequestJoinPartyRoom)
	writeInt32s(w, req.RoomID, req.Location, req.LevelMode)
}

// ObjectTarget names the player a request acts on by object id.
type ObjectTarget struct {
	ObjectID int32
}

// DecodeRequestOustFromPartyRoom parses a raw RequestOustFromPartyRoom
// payload (opcode byte and sub-opcode included).
func DecodeRequestOustFromPartyRoom(payload []byte) (ObjectTarget, error) {
	r, err := newExtendedReader(payload, "RequestOustFromPartyRoom", OpcodeRequestOustFromPartyRoom, 2+4)
	if err != nil {
		return ObjectTarget{}, err
	}
	return ObjectTarget{ObjectID: r.ReadInt32()}, nil
}

// EncodeRequestOustFromPartyRoom writes the payload
// DecodeRequestOustFromPartyRoom parses.
func EncodeRequestOustFromPartyRoom(w *wire.Writer, req ObjectTarget) {
	writeExtended(w, OpcodeRequestOustFromPartyRoom)
	w.WriteInt32(req.ObjectID)
}

// PartyRoomRef names a room a request acts on.
type PartyRoomRef struct {
	RoomID int32
}

// DecodeRequestDismissPartyRoom parses a raw RequestDismissPartyRoom
// payload (opcode byte and sub-opcode included): the room id, then an
// unused int.
func DecodeRequestDismissPartyRoom(payload []byte) (PartyRoomRef, error) {
	return decodePartyRoomRef(payload, "RequestDismissPartyRoom", OpcodeRequestDismissPartyRoom)
}

// EncodeRequestDismissPartyRoom writes the payload
// DecodeRequestDismissPartyRoom parses.
// The trailing field, which the decoder drops, is written as zero.
func EncodeRequestDismissPartyRoom(w *wire.Writer, req PartyRoomRef) {
	writeExtended(w, OpcodeRequestDismissPartyRoom)
	writeInt32s(w, req.RoomID, 0)
}

// DecodeRequestWithdrawPartyRoom parses a raw RequestWithdrawPartyRoom
// payload (opcode byte and sub-opcode included): the room id, then an
// unused int.
func DecodeRequestWithdrawPartyRoom(payload []byte) (PartyRoomRef, error) {
	return decodePartyRoomRef(payload, "RequestWithdrawPartyRoom", OpcodeRequestWithdrawPartyRoom)
}

// EncodeRequestWithdrawPartyRoom writes the payload
// DecodeRequestWithdrawPartyRoom parses.
// The trailing field, which the decoder drops, is written as zero.
func EncodeRequestWithdrawPartyRoom(w *wire.Writer, req PartyRoomRef) {
	writeExtended(w, OpcodeRequestWithdrawPartyRoom)
	writeInt32s(w, req.RoomID, 0)
}

func decodePartyRoomRef(payload []byte, name string, opcode uint16) (PartyRoomRef, error) {
	r, err := newExtendedReader(payload, name, opcode, 2+4+4)
	if err != nil {
		return PartyRoomRef{}, err
	}
	return PartyRoomRef{RoomID: r.ReadInt32()}, nil
}

// DecodeRequestAskJoinPartyRoom parses a raw RequestAskJoinPartyRoom
// payload (opcode byte and sub-opcode included).
func DecodeRequestAskJoinPartyRoom(payload []byte) (TargetName, error) {
	return decodeExtendedName(payload, "RequestAskJoinPartyRoom", OpcodeRequestAskJoinPartyRoom)
}

// EncodeRequestAskJoinPartyRoom writes the payload
// DecodeRequestAskJoinPartyRoom parses.
func EncodeRequestAskJoinPartyRoom(w *wire.Writer, req TargetName) {
	writeExtended(w, OpcodeRequestAskJoinPartyRoom)
	w.WriteString(req.Name)
}

// DecodeAnswerJoinPartyRoom parses a raw AnswerJoinPartyRoom payload
// (opcode byte and sub-opcode included); 1 accepts.
func DecodeAnswerJoinPartyRoom(payload []byte) (Response, error) {
	r, err := newExtendedReader(payload, "AnswerJoinPartyRoom", OpcodeAnswerJoinPartyRoom, 2+4)
	if err != nil {
		return Response{}, err
	}
	return Response{Response: r.ReadInt32()}, nil
}

// EncodeAnswerJoinPartyRoom writes the payload
// DecodeAnswerJoinPartyRoom parses.
func EncodeAnswerJoinPartyRoom(w *wire.Writer, req Response) {
	writeExtended(w, OpcodeAnswerJoinPartyRoom)
	w.WriteInt32(req.Response)
}

// RequestListPartyMatchingWaitingRoom asks for the waiting players whose
// level lies in [MinLevel, MaxLevel]. Page is not used: the whole list
// comes back.
type RequestListPartyMatchingWaitingRoom struct {
	Page     int32
	MinLevel int32
	MaxLevel int32
	Mode     int32
}

// DecodeRequestListPartyMatchingWaitingRoom parses a raw
// RequestListPartyMatchingWaitingRoom payload (opcode byte and sub-opcode
// included).
func DecodeRequestListPartyMatchingWaitingRoom(payload []byte) (RequestListPartyMatchingWaitingRoom, error) {
	r, err := newExtendedReader(payload, "RequestListPartyMatchingWaitingRoom", OpcodeRequestListPartyMatchingWaitingRoom, 2+16)
	if err != nil {
		return RequestListPartyMatchingWaitingRoom{}, err
	}
	return RequestListPartyMatchingWaitingRoom{Page: r.ReadInt32(), MinLevel: r.ReadInt32(), MaxLevel: r.ReadInt32(), Mode: r.ReadInt32()}, nil
}

// EncodeRequestListPartyMatchingWaitingRoom writes the payload
// DecodeRequestListPartyMatchingWaitingRoom parses.
func EncodeRequestListPartyMatchingWaitingRoom(w *wire.Writer, req RequestListPartyMatchingWaitingRoom) {
	writeExtended(w, OpcodeRequestListPartyMatchingWaitingRoom)
	writeInt32s(w, req.Page, req.MinLevel, req.MaxLevel, req.Mode)
}
