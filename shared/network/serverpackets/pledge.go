package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// dissolvingCode is what a clan header carries for a clan being dissolved.
const dissolvingCode = 3

func writeDissolving(w *wire.Writer, dissolving bool) {
	if dissolving {
		w.WriteInt32(dissolvingCode)
		return
	}
	w.WriteInt32(0)
}

func (r *reader) dissolving() bool {
	v := r.ReadInt32()
	if v != 0 && v != dissolvingCode {
		r.fail("dissolving field holds %d, want 0 or %d", v, dissolvingCode)
	}
	return v == dissolvingCode
}

// PledgeShowInfoUpdate refreshes a clan's header.
type PledgeShowInfoUpdate struct {
	ClanID      int32
	CrestID     int32
	Level       int32
	CastleID    int32
	ClanHallID  int32
	Rank        int32
	Reputation  int32
	Dissolving  bool
	AllyID      int32
	AllyName    string
	AllyCrestID int32
	AtWar       bool
}

// EncodePledgeShowInfoUpdate writes a PledgeShowInfoUpdate payload.
func EncodePledgeShowInfoUpdate(w *wire.Writer, p PledgeShowInfoUpdate) {
	w.WriteUint8(opcode.GameServerPledgeShowInfoUpdate)
	w.WriteInt32(p.ClanID)
	w.WriteInt32(p.CrestID)
	w.WriteInt32(p.Level)
	w.WriteInt32(p.CastleID)
	w.WriteInt32(p.ClanHallID)
	w.WriteInt32(p.Rank)
	w.WriteInt32(p.Reputation)
	writeDissolving(w, p.Dissolving)
	w.WriteInt32(0)
	w.WriteInt32(p.AllyID)
	w.WriteString(p.AllyName)
	w.WriteInt32(p.AllyCrestID)
	w.WriteInt32(wire.BoolInt32(p.AtWar))
}

// DecodePledgeShowInfoUpdate parses a PledgeShowInfoUpdate payload.
func DecodePledgeShowInfoUpdate(payload []byte) (PledgeShowInfoUpdate, error) {
	r := newReader("PledgeShowInfoUpdate", opcode.GameServerPledgeShowInfoUpdate, payload)
	p := PledgeShowInfoUpdate{
		ClanID: r.ReadInt32(), CrestID: r.ReadInt32(), Level: r.ReadInt32(),
		CastleID: r.ReadInt32(), ClanHallID: r.ReadInt32(), Rank: r.ReadInt32(),
		Reputation: r.ReadInt32(), Dissolving: r.dissolving(),
	}
	r.fixed(0)
	p.AllyID = r.ReadInt32()
	p.AllyName = r.ReadString()
	p.AllyCrestID = r.ReadInt32()
	p.AtWar = r.flag()
	return decoded(&r, p)
}

// PledgeShowMemberListDelete removes the roster row named Name.
type PledgeShowMemberListDelete struct {
	Name string
}

// EncodePledgeShowMemberListDelete writes a PledgeShowMemberListDelete payload.
func EncodePledgeShowMemberListDelete(w *wire.Writer, p PledgeShowMemberListDelete) {
	w.WriteUint8(opcode.GameServerPledgeShowMemberListDelete)
	w.WriteString(p.Name)
}

// DecodePledgeShowMemberListDelete parses a PledgeShowMemberListDelete payload.
func DecodePledgeShowMemberListDelete(payload []byte) (PledgeShowMemberListDelete, error) {
	r := newReader("PledgeShowMemberListDelete", opcode.GameServerPledgeShowMemberListDelete, payload)
	return decoded(&r, PledgeShowMemberListDelete{Name: r.ReadString()})
}

// EncodePledgeShowMemberListDeleteAll writes a PledgeShowMemberListDeleteAll payload, which clears and disables
// the clan window.
func EncodePledgeShowMemberListDeleteAll(w *wire.Writer) {
	w.WriteUint8(opcode.GameServerPledgeShowMemberListDelAll)
}

// DecodePledgeShowMemberListDeleteAll parses a PledgeShowMemberListDeleteAll payload.
func DecodePledgeShowMemberListDeleteAll(payload []byte) error {
	return decodeBare("PledgeShowMemberListDeleteAll", opcode.GameServerPledgeShowMemberListDelAll, payload)
}

// PledgeInfo is a clan's name card.
type PledgeInfo struct {
	ClanID   int32
	Name     string
	AllyName string
}

// EncodePledgeInfo writes a PledgeInfo payload.
func EncodePledgeInfo(w *wire.Writer, p PledgeInfo) {
	w.WriteUint8(opcode.GameServerPledgeInfo)
	w.WriteInt32(p.ClanID)
	w.WriteString(p.Name)
	w.WriteString(p.AllyName)
}

// DecodePledgeInfo parses a PledgeInfo payload.
func DecodePledgeInfo(payload []byte) (PledgeInfo, error) {
	r := newReader("PledgeInfo", opcode.GameServerPledgeInfo, payload)
	return decoded(&r, PledgeInfo{ClanID: r.ReadInt32(), Name: r.ReadString(), AllyName: r.ReadString()})
}

// PledgeStatusChanged is a clan's leader, crest and alliance status.
type PledgeStatusChanged struct {
	LeaderID    int32
	ClanID      int32
	CrestID     int32
	AllyID      int32
	AllyCrestID int32
}

// EncodePledgeStatusChanged writes a PledgeStatusChanged payload.
func EncodePledgeStatusChanged(w *wire.Writer, p PledgeStatusChanged) {
	w.WriteUint8(opcode.GameServerPledgeStatusChanged)
	w.WriteInt32(p.LeaderID)
	w.WriteInt32(p.ClanID)
	w.WriteInt32(p.CrestID)
	w.WriteInt32(p.AllyID)
	w.WriteInt32(p.AllyCrestID)
	w.WriteInt32(0)
	w.WriteInt32(0)
}

// DecodePledgeStatusChanged parses a PledgeStatusChanged payload.
func DecodePledgeStatusChanged(payload []byte) (PledgeStatusChanged, error) {
	r := newReader("PledgeStatusChanged", opcode.GameServerPledgeStatusChanged, payload)
	p := PledgeStatusChanged{LeaderID: r.ReadInt32(), ClanID: r.ReadInt32(), CrestID: r.ReadInt32(), AllyID: r.ReadInt32(), AllyCrestID: r.ReadInt32()}
	r.fixed(0)
	r.fixed(0)
	return decoded(&r, p)
}

// AskJoinPledge is the invitation dialog from RequesterID into the clan
// named PledgeName.
type AskJoinPledge struct {
	RequesterID int32
	PledgeName  string
}

// EncodeAskJoinPledge writes a AskJoinPledge payload.
func EncodeAskJoinPledge(w *wire.Writer, p AskJoinPledge) {
	w.WriteUint8(opcode.GameServerAskJoinPledge)
	w.WriteInt32(p.RequesterID)
	w.WriteString(p.PledgeName)
}

// DecodeAskJoinPledge parses a AskJoinPledge payload.
func DecodeAskJoinPledge(payload []byte) (AskJoinPledge, error) {
	r := newReader("AskJoinPledge", opcode.GameServerAskJoinPledge, payload)
	return decoded(&r, AskJoinPledge{RequesterID: r.ReadInt32(), PledgeName: r.ReadString()})
}

// JoinPledge is the notice that the player joined ClanID.
type JoinPledge struct {
	ClanID int32
}

// EncodeJoinPledge writes a JoinPledge payload.
func EncodeJoinPledge(w *wire.Writer, p JoinPledge) {
	w.WriteUint8(opcode.GameServerJoinPledge)
	w.WriteInt32(p.ClanID)
}

// DecodeJoinPledge parses a JoinPledge payload.
func DecodeJoinPledge(payload []byte) (JoinPledge, error) {
	r := newReader("JoinPledge", opcode.GameServerJoinPledge, payload)
	return decoded(&r, JoinPledge{ClanID: r.ReadInt32()})
}

// ManagePledgePower is a rank's privileges for the privilege window.
type ManagePledgePower struct {
	Rank   int32
	Action int32
	Privs  int32
}

// EncodeManagePledgePower writes a ManagePledgePower payload.
func EncodeManagePledgePower(w *wire.Writer, p ManagePledgePower) {
	w.WriteUint8(opcode.GameServerManagePledgePower)
	w.WriteInt32(p.Rank)
	w.WriteInt32(p.Action)
	w.WriteInt32(p.Privs)
}

// DecodeManagePledgePower parses a ManagePledgePower payload.
func DecodeManagePledgePower(payload []byte) (ManagePledgePower, error) {
	r := newReader("ManagePledgePower", opcode.GameServerManagePledgePower, payload)
	return decoded(&r, ManagePledgePower{Rank: r.ReadInt32(), Action: r.ReadInt32(), Privs: r.ReadInt32()})
}

// PledgePowerGrades is how many ranks a PledgePowerGradeList counts: 1 up to
// this.
const PledgePowerGrades = 9

// PledgePowerGradeList is the member count of each rank; Counts[i] is that of
// rank i+1.
type PledgePowerGradeList struct {
	Counts [PledgePowerGrades]int32
}

// EncodePledgePowerGradeList writes a PledgePowerGradeList payload.
func EncodePledgePowerGradeList(w *wire.Writer, p PledgePowerGradeList) {
	writeExtended(w, opcode.GameServerExPledgePowerGradeList)
	w.WriteInt32(PledgePowerGrades)
	for i, count := range p.Counts {
		w.WriteInt32(int32(i) + 1)
		w.WriteInt32(count)
	}
}

// DecodePledgePowerGradeList parses a PledgePowerGradeList payload.
func DecodePledgePowerGradeList(payload []byte) (PledgePowerGradeList, error) {
	r := newExtendedReader("PledgePowerGradeList", opcode.GameServerExPledgePowerGradeList, payload)
	r.fixed(PledgePowerGrades)
	var p PledgePowerGradeList
	for i := range p.Counts {
		r.fixed(int32(i) + 1)
		p.Counts[i] = r.ReadInt32()
	}
	return decoded(&r, p)
}

// PledgeReceivePowerInfo is a member's rank and that rank's privileges.
type PledgeReceivePowerInfo struct {
	PowerGrade int32
	Name       string
	Privs      int32
}

// EncodePledgeReceivePowerInfo writes a PledgeReceivePowerInfo payload.
func EncodePledgeReceivePowerInfo(w *wire.Writer, p PledgeReceivePowerInfo) {
	writeExtended(w, opcode.GameServerExPledgeReceivePowerInfo)
	w.WriteInt32(p.PowerGrade)
	w.WriteString(p.Name)
	w.WriteInt32(p.Privs)
}

// DecodePledgeReceivePowerInfo parses a PledgeReceivePowerInfo payload.
func DecodePledgeReceivePowerInfo(payload []byte) (PledgeReceivePowerInfo, error) {
	r := newExtendedReader("PledgeReceivePowerInfo", opcode.GameServerExPledgeReceivePowerInfo, payload)
	return decoded(&r, PledgeReceivePowerInfo{PowerGrade: r.ReadInt32(), Name: r.ReadString(), Privs: r.ReadInt32()})
}

// PledgeReceiveMemberInfo is one member's detail card.
type PledgeReceiveMemberInfo struct {
	PledgeType int32
	Name       string
	Title      string
	PowerGrade int32
	// PledgeName is the clan's name, or the member's sub-unit's.
	PledgeName string
	// Mentor is the member's apprentice's or sponsor's name.
	Mentor string
}

// EncodePledgeReceiveMemberInfo writes a PledgeReceiveMemberInfo payload.
func EncodePledgeReceiveMemberInfo(w *wire.Writer, p PledgeReceiveMemberInfo) {
	writeExtended(w, opcode.GameServerExPledgeReceiveMemberInfo)
	w.WriteInt32(p.PledgeType)
	w.WriteString(p.Name)
	w.WriteString(p.Title)
	w.WriteInt32(p.PowerGrade)
	w.WriteString(p.PledgeName)
	w.WriteString(p.Mentor)
}

// DecodePledgeReceiveMemberInfo parses a PledgeReceiveMemberInfo payload.
func DecodePledgeReceiveMemberInfo(payload []byte) (PledgeReceiveMemberInfo, error) {
	r := newExtendedReader("PledgeReceiveMemberInfo", opcode.GameServerExPledgeReceiveMemberInfo, payload)
	return decoded(&r, PledgeReceiveMemberInfo{
		PledgeType: r.ReadInt32(), Name: r.ReadString(), Title: r.ReadString(),
		PowerGrade: r.ReadInt32(), PledgeName: r.ReadString(), Mentor: r.ReadString(),
	})
}
