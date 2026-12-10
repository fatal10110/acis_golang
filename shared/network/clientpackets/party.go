package clientpackets

import (
	"fmt"

	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// Party client packet opcodes.
const (
	OpcodeRequestJoinParty         = opcode.GameClientRequestJoinParty
	OpcodeRequestAnswerJoinParty   = opcode.GameClientRequestAnswerJoinParty
	OpcodeRequestWithdrawParty     = opcode.GameClientRequestWithdrawParty
	OpcodeRequestOustPartyMember   = opcode.GameClientRequestOustPartyMember
	OpcodeRequestChangePartyLeader = opcode.GameClientRequestChangePartyLeader

	OpcodeRequestExAskJoinMPCC              = opcode.GameClientRequestExAskJoinMPCC
	OpcodeRequestExAcceptJoinMPCC           = opcode.GameClientRequestExAcceptJoinMPCC
	OpcodeRequestExOustFromMPCC             = opcode.GameClientRequestExOustFromMPCC
	OpcodeRequestExMPCCShowPartyMembersInfo = opcode.GameClientRequestExMPCCShowPartyMembersInfo
)

// RequestJoinParty invites the player named Target into the sender's
// party, offering LootRule when the sender has none yet.
type RequestJoinParty struct {
	Target   string
	LootRule int32
}

// DecodeRequestJoinParty parses a raw RequestJoinParty payload (opcode
// byte included).
func DecodeRequestJoinParty(payload []byte) (RequestJoinParty, error) {
	r := newReader(payload)
	req := RequestJoinParty{Target: r.ReadString()}
	if r.Remaining() < 4 {
		return RequestJoinParty{}, fmt.Errorf("clientpackets: RequestJoinParty: need 4 bytes after the name, got %d: %w", r.Remaining(), wire.ErrShortPacket)
	}
	req.LootRule = r.ReadInt32()
	if err := r.Err(); err != nil {
		return RequestJoinParty{}, fmt.Errorf("clientpackets: RequestJoinParty: %w", err)
	}
	return req, nil
}

// EncodeRequestJoinParty writes the payload DecodeRequestJoinParty parses.
func EncodeRequestJoinParty(w *wire.Writer, req RequestJoinParty) {
	w.WriteUint8(OpcodeRequestJoinParty)
	w.WriteString(req.Target)
	w.WriteInt32(req.LootRule)
}

// Response is an answer to a party or command channel invitation; 1
// accepts.
type Response struct {
	Response int32
}

// DecodeRequestAnswerJoinParty parses a raw RequestAnswerJoinParty payload
// (opcode byte included).
func DecodeRequestAnswerJoinParty(payload []byte) (Response, error) {
	r := newReader(payload)
	if r.Remaining() < 4 {
		return Response{}, fmt.Errorf("clientpackets: RequestAnswerJoinParty: need 4 bytes, got %d: %w", r.Remaining(), wire.ErrShortPacket)
	}
	return Response{Response: r.ReadInt32()}, nil
}

// EncodeRequestAnswerJoinParty writes the payload
// DecodeRequestAnswerJoinParty parses.
func EncodeRequestAnswerJoinParty(w *wire.Writer, req Response) {
	w.WriteUint8(OpcodeRequestAnswerJoinParty)
	w.WriteInt32(req.Response)
}

// TargetName names the player a party or command channel request acts on.
type TargetName struct {
	Name string
}

// DecodeRequestOustPartyMember parses a raw RequestOustPartyMember payload
// (opcode byte included).
func DecodeRequestOustPartyMember(payload []byte) (TargetName, error) {
	r := newReader(payload)
	req := TargetName{Name: r.ReadString()}
	if err := r.Err(); err != nil {
		return TargetName{}, fmt.Errorf("clientpackets: RequestOustPartyMember: %w", err)
	}
	return req, nil
}

// EncodeRequestOustPartyMember writes the payload
// DecodeRequestOustPartyMember parses.
func EncodeRequestOustPartyMember(w *wire.Writer, req TargetName) {
	w.WriteUint8(OpcodeRequestOustPartyMember)
	w.WriteString(req.Name)
}

// DecodeRequestChangePartyLeader parses a raw RequestChangePartyLeader
// payload (opcode byte and sub-opcode included).
func DecodeRequestChangePartyLeader(payload []byte) (TargetName, error) {
	return decodeExtendedName(payload, "RequestChangePartyLeader", OpcodeRequestChangePartyLeader)
}

// EncodeRequestChangePartyLeader writes the payload
// DecodeRequestChangePartyLeader parses.
func EncodeRequestChangePartyLeader(w *wire.Writer, req TargetName) {
	writeExtended(w, OpcodeRequestChangePartyLeader)
	w.WriteString(req.Name)
}

// DecodeRequestExAskJoinMPCC parses a raw RequestExAskJoinMPCC payload
// (opcode byte and sub-opcode included).
func DecodeRequestExAskJoinMPCC(payload []byte) (TargetName, error) {
	return decodeExtendedName(payload, "RequestExAskJoinMPCC", OpcodeRequestExAskJoinMPCC)
}

// EncodeRequestExAskJoinMPCC writes the payload
// DecodeRequestExAskJoinMPCC parses.
func EncodeRequestExAskJoinMPCC(w *wire.Writer, req TargetName) {
	writeExtended(w, OpcodeRequestExAskJoinMPCC)
	w.WriteString(req.Name)
}

// DecodeRequestExOustFromMPCC parses a raw RequestExOustFromMPCC payload
// (opcode byte and sub-opcode included).
func DecodeRequestExOustFromMPCC(payload []byte) (TargetName, error) {
	return decodeExtendedName(payload, "RequestExOustFromMPCC", OpcodeRequestExOustFromMPCC)
}

// EncodeRequestExOustFromMPCC writes the payload
// DecodeRequestExOustFromMPCC parses.
func EncodeRequestExOustFromMPCC(w *wire.Writer, req TargetName) {
	writeExtended(w, OpcodeRequestExOustFromMPCC)
	w.WriteString(req.Name)
}

// DecodeRequestExAcceptJoinMPCC parses a raw RequestExAcceptJoinMPCC
// payload (opcode byte and sub-opcode included).
func DecodeRequestExAcceptJoinMPCC(payload []byte) (Response, error) {
	r, err := newExtendedReader(payload, "RequestExAcceptJoinMPCC", OpcodeRequestExAcceptJoinMPCC, 2+4)
	if err != nil {
		return Response{}, err
	}
	return Response{Response: r.ReadInt32()}, nil
}

// EncodeRequestExAcceptJoinMPCC writes the payload
// DecodeRequestExAcceptJoinMPCC parses.
func EncodeRequestExAcceptJoinMPCC(w *wire.Writer, req Response) {
	writeExtended(w, OpcodeRequestExAcceptJoinMPCC)
	w.WriteInt32(req.Response)
}

// RequestExMPCCShowPartyMembersInfo asks for the member list of the party
// the player PartyLeaderID is in.
type RequestExMPCCShowPartyMembersInfo struct {
	PartyLeaderID int32
}

// DecodeRequestExMPCCShowPartyMembersInfo parses a raw
// RequestExMPCCShowPartyMembersInfo payload (opcode byte and sub-opcode
// included).
func DecodeRequestExMPCCShowPartyMembersInfo(payload []byte) (RequestExMPCCShowPartyMembersInfo, error) {
	r, err := newExtendedReader(payload, "RequestExMPCCShowPartyMembersInfo", OpcodeRequestExMPCCShowPartyMembersInfo, 2+4)
	if err != nil {
		return RequestExMPCCShowPartyMembersInfo{}, err
	}
	return RequestExMPCCShowPartyMembersInfo{PartyLeaderID: r.ReadInt32()}, nil
}

// EncodeRequestExMPCCShowPartyMembersInfo writes the payload
// DecodeRequestExMPCCShowPartyMembersInfo parses.
func EncodeRequestExMPCCShowPartyMembersInfo(w *wire.Writer, req RequestExMPCCShowPartyMembersInfo) {
	writeExtended(w, OpcodeRequestExMPCCShowPartyMembersInfo)
	w.WriteInt32(req.PartyLeaderID)
}

func decodeExtendedName(payload []byte, name string, opcode uint16) (TargetName, error) {
	r, err := newExtendedReader(payload, name, opcode, 2)
	if err != nil {
		return TargetName{}, err
	}
	req := TargetName{Name: r.ReadString()}
	if err := r.Err(); err != nil {
		return TargetName{}, fmt.Errorf("clientpackets: %s: %w", name, err)
	}
	return req, nil
}
