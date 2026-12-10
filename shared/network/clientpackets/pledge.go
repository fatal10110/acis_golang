package clientpackets

import (
	"fmt"

	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// Clan packet opcodes.
const (
	OpcodeRequestJoinPledge         = opcode.GameClientRequestJoinPledge
	OpcodeRequestAnswerJoinPledge   = opcode.GameClientRequestAnswerJoinPledge
	OpcodeRequestWithdrawPledge     = opcode.GameClientRequestWithdrawPledge
	OpcodeRequestOustPledgeMember   = opcode.GameClientRequestOustPledgeMember
	OpcodeRequestPledgeMemberList   = opcode.GameClientRequestPledgeMemberList
	OpcodeRequestPledgeInfo         = opcode.GameClientRequestPledgeInfo
	OpcodeRequestPledgePower        = opcode.GameClientRequestPledgePower
	pledgePowerSetPrivilegesAction  = 2
	OpcodeRequestPledgePowerGrades  = opcode.GameClientRequestPledgePowerGrades
	OpcodeRequestPledgeMemberPower  = opcode.GameClientRequestPledgeMemberPower
	OpcodeRequestPledgeSetGrade     = opcode.GameClientRequestPledgeSetGrade
	OpcodeRequestPledgeMemberDetail = opcode.GameClientRequestPledgeMemberDetail
)

// RequestJoinPledge invites a player into the requester's clan.
type RequestJoinPledge struct {
	TargetID   int32
	PledgeType int32
}

// DecodeRequestJoinPledge parses a raw RequestJoinPledge payload (opcode
// byte included).
func DecodeRequestJoinPledge(payload []byte) (RequestJoinPledge, error) {
	r := newReader(payload)
	req := RequestJoinPledge{TargetID: r.ReadInt32(), PledgeType: r.ReadInt32()}
	if err := r.Err(); err != nil {
		return RequestJoinPledge{}, fmt.Errorf("clientpackets: RequestJoinPledge: %w", err)
	}
	return req, nil
}

// EncodeRequestJoinPledge writes the payload DecodeRequestJoinPledge parses.
func EncodeRequestJoinPledge(w *wire.Writer, req RequestJoinPledge) {
	w.WriteUint8(OpcodeRequestJoinPledge)
	writeInt32s(w, req.TargetID, req.PledgeType)
}

// RequestAnswerJoinPledge answers a clan invitation: 0 refuses.
type RequestAnswerJoinPledge struct {
	Answer int32
}

// DecodeRequestAnswerJoinPledge parses a raw RequestAnswerJoinPledge
// payload (opcode byte included).
func DecodeRequestAnswerJoinPledge(payload []byte) (RequestAnswerJoinPledge, error) {
	r := newReader(payload)
	req := RequestAnswerJoinPledge{Answer: r.ReadInt32()}
	if err := r.Err(); err != nil {
		return RequestAnswerJoinPledge{}, fmt.Errorf("clientpackets: RequestAnswerJoinPledge: %w", err)
	}
	return req, nil
}

// EncodeRequestAnswerJoinPledge writes the payload
// DecodeRequestAnswerJoinPledge parses.
func EncodeRequestAnswerJoinPledge(w *wire.Writer, req RequestAnswerJoinPledge) {
	w.WriteUint8(OpcodeRequestAnswerJoinPledge)
	w.WriteInt32(req.Answer)
}

// RequestOustPledgeMember expels the clan member named Name.
type RequestOustPledgeMember struct {
	Name string
}

// DecodeRequestOustPledgeMember parses a raw RequestOustPledgeMember
// payload (opcode byte included).
func DecodeRequestOustPledgeMember(payload []byte) (RequestOustPledgeMember, error) {
	r := newReader(payload)
	req := RequestOustPledgeMember{Name: r.ReadString()}
	if err := r.Err(); err != nil {
		return RequestOustPledgeMember{}, fmt.Errorf("clientpackets: RequestOustPledgeMember: %w", err)
	}
	return req, nil
}

// EncodeRequestOustPledgeMember writes the payload
// DecodeRequestOustPledgeMember parses.
func EncodeRequestOustPledgeMember(w *wire.Writer, req RequestOustPledgeMember) {
	w.WriteUint8(OpcodeRequestOustPledgeMember)
	w.WriteString(req.Name)
}

// RequestPledgeInfo asks for a clan's name card.
type RequestPledgeInfo struct {
	ClanID int32
}

// DecodeRequestPledgeInfo parses a raw RequestPledgeInfo payload (opcode
// byte included).
func DecodeRequestPledgeInfo(payload []byte) (RequestPledgeInfo, error) {
	r := newReader(payload)
	req := RequestPledgeInfo{ClanID: r.ReadInt32()}
	if err := r.Err(); err != nil {
		return RequestPledgeInfo{}, fmt.Errorf("clientpackets: RequestPledgeInfo: %w", err)
	}
	return req, nil
}

// EncodeRequestPledgeInfo writes the payload DecodeRequestPledgeInfo parses.
func EncodeRequestPledgeInfo(w *wire.Writer, req RequestPledgeInfo) {
	w.WriteUint8(OpcodeRequestPledgeInfo)
	w.WriteInt32(req.ClanID)
}

// RequestPledgePower reads (Action other than 2) or sets (Action 2) a
// rank's privileges.
type RequestPledgePower struct {
	Rank   int32
	Action int32
	Privs  int32
}

// SetsPrivileges reports whether the request sets the rank's privileges.
func (r RequestPledgePower) SetsPrivileges() bool { return r.Action == pledgePowerSetPrivilegesAction }

// DecodeRequestPledgePower parses a raw RequestPledgePower payload (opcode
// byte included). The privileges follow only when they are set.
func DecodeRequestPledgePower(payload []byte) (RequestPledgePower, error) {
	r := newReader(payload)
	req := RequestPledgePower{Rank: r.ReadInt32(), Action: r.ReadInt32()}
	if req.SetsPrivileges() {
		req.Privs = r.ReadInt32()
	}
	if err := r.Err(); err != nil {
		return RequestPledgePower{}, fmt.Errorf("clientpackets: RequestPledgePower: %w", err)
	}
	return req, nil
}

// EncodeRequestPledgePower writes the payload
// DecodeRequestPledgePower parses.
// Privs is on the wire only when the request sets privileges.
func EncodeRequestPledgePower(w *wire.Writer, req RequestPledgePower) {
	w.WriteUint8(OpcodeRequestPledgePower)
	writeInt32s(w, req.Rank, req.Action)
	if req.SetsPrivileges() {
		w.WriteInt32(req.Privs)
	}
}

// RequestPledgeMemberName names a clan member, for the member-detail and
// member-rank windows. The pledge type the client sends ahead of it is
// ignored: the member's own is used.
type RequestPledgeMemberName struct {
	Name string
}

// DecodeRequestPledgeMemberName parses a raw RequestPledgeMemberInfo or
// RequestPledgeMemberPowerInfo payload (extended opcode included).
func DecodeRequestPledgeMemberName(payload []byte, opcode uint16) (RequestPledgeMemberName, error) {
	r, err := newExtendedReader(payload, "RequestPledgeMemberName", opcode, 2)
	if err != nil {
		return RequestPledgeMemberName{}, err
	}
	r.ReadInt32()
	req := RequestPledgeMemberName{Name: r.ReadString()}
	if err := r.Err(); err != nil {
		return RequestPledgeMemberName{}, fmt.Errorf("clientpackets: RequestPledgeMemberName: %w", err)
	}
	return req, nil
}

// EncodeRequestPledgeMemberName writes the payload
// DecodeRequestPledgeMemberName parses.
// op is OpcodeRequestPledgeMemberPower or OpcodeRequestPledgeMemberDetail. The
// field before the name, which the decoder drops, is written as zero.
func EncodeRequestPledgeMemberName(w *wire.Writer, req RequestPledgeMemberName, op uint16) {
	writeExtended(w, op)
	w.WriteInt32(0)
	w.WriteString(req.Name)
}

// RequestPledgeSetMemberPowerGrade gives a clan member a power grade.
type RequestPledgeSetMemberPowerGrade struct {
	Name       string
	PowerGrade int32
}

// DecodeRequestPledgeSetMemberPowerGrade parses a raw
// RequestPledgeSetMemberPowerGrade payload (extended opcode included).
func DecodeRequestPledgeSetMemberPowerGrade(payload []byte) (RequestPledgeSetMemberPowerGrade, error) {
	r, err := newExtendedReader(payload, "RequestPledgeSetMemberPowerGrade", OpcodeRequestPledgeSetGrade, 2)
	if err != nil {
		return RequestPledgeSetMemberPowerGrade{}, err
	}
	req := RequestPledgeSetMemberPowerGrade{Name: r.ReadString()}
	req.PowerGrade = r.ReadInt32()
	if err := r.Err(); err != nil {
		return RequestPledgeSetMemberPowerGrade{}, fmt.Errorf("clientpackets: RequestPledgeSetMemberPowerGrade: %w", err)
	}
	return req, nil
}

// EncodeRequestPledgeSetMemberPowerGrade writes the payload
// DecodeRequestPledgeSetMemberPowerGrade parses.
func EncodeRequestPledgeSetMemberPowerGrade(w *wire.Writer, req RequestPledgeSetMemberPowerGrade) {
	writeExtended(w, OpcodeRequestPledgeSetGrade)
	w.WriteString(req.Name)
	w.WriteInt32(req.PowerGrade)
}
