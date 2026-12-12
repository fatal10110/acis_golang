package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// PledgeMember is the columns every roster row starts with.
type PledgeMember struct {
	Name           string
	Level          int32
	ClassID        int32
	Sex            int32
	Race           int32
	OnlineObjectID int32
}

func writePledgeMember(w *wire.Writer, m *PledgeMember) {
	w.WriteString(m.Name)
	w.WriteInt32(m.Level)
	w.WriteInt32(m.ClassID)
	w.WriteInt32(m.Sex)
	w.WriteInt32(m.Race)
	w.WriteInt32(m.OnlineObjectID)
}

func (r *reader) pledgeMember() PledgeMember {
	return PledgeMember{
		Name: r.ReadString(), Level: r.ReadInt32(), ClassID: r.ReadInt32(),
		Sex: r.ReadInt32(), Race: r.ReadInt32(), OnlineObjectID: r.ReadInt32(),
	}
}

// PledgeRosterRow is one row of a whole roster.
type PledgeRosterRow struct {
	PledgeMember
	HasSponsor bool
}

// pledgeRosterRowMinSize is a roster row with an empty name.
const pledgeRosterRowMinSize = 26

// EncodePledgeRosterRow writes one row of a PledgeShowMemberListAll or
// GMViewPledgeInfo payload, after its head.
func EncodePledgeRosterRow(w *wire.Writer, row PledgeRosterRow) {
	writePledgeMember(w, &row.PledgeMember)
	w.WriteInt32(wire.BoolInt32(row.HasSponsor))
}

func (r *reader) pledgeRosterRows() []PledgeRosterRow {
	return rows(r, pledgeRosterRowMinSize, func() PledgeRosterRow {
		return PledgeRosterRow{PledgeMember: r.pledgeMember(), HasSponsor: r.flag()}
	})
}

// PledgeRosterHeader is a clan's header as the roster packets carry it.
type PledgeRosterHeader struct {
	PledgeName  string
	LeaderName  string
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

func writePledgeRosterHeader(w *wire.Writer, h PledgeRosterHeader) {
	w.WriteString(h.PledgeName)
	w.WriteString(h.LeaderName)
	w.WriteInt32(h.CrestID)
	w.WriteInt32(h.Level)
	w.WriteInt32(h.CastleID)
	w.WriteInt32(h.ClanHallID)
	w.WriteInt32(h.Rank)
	w.WriteInt32(h.Reputation)
	writeDissolving(w, h.Dissolving)
	w.WriteInt32(0)
	w.WriteInt32(h.AllyID)
	w.WriteString(h.AllyName)
	w.WriteInt32(h.AllyCrestID)
	w.WriteInt32(wire.BoolInt32(h.AtWar))
}

func (r *reader) pledgeRosterHeader() PledgeRosterHeader {
	h := PledgeRosterHeader{
		PledgeName: r.ReadString(), LeaderName: r.ReadString(), CrestID: r.ReadInt32(),
		Level: r.ReadInt32(), CastleID: r.ReadInt32(), ClanHallID: r.ReadInt32(),
		Rank: r.ReadInt32(), Reputation: r.ReadInt32(), Dissolving: r.dissolving(),
	}
	r.fixed(0)
	h.AllyID = r.ReadInt32()
	h.AllyName = r.ReadString()
	h.AllyCrestID = r.ReadInt32()
	h.AtWar = r.flag()
	return h
}

// PledgeShowMemberListAll is the roster of the clan, or of the sub-unit
// PledgeType.
type PledgeShowMemberListAll struct {
	ClanID     int32
	PledgeType int32
	PledgeRosterHeader
	Members []PledgeRosterRow
}

// EncodePledgeShowMemberListAll writes a PledgeShowMemberListAll payload.
func EncodePledgeShowMemberListAll(w *wire.Writer, p PledgeShowMemberListAll) {
	EncodePledgeShowMemberListAllHead(w, p, len(p.Members))
	for _, row := range p.Members {
		EncodePledgeRosterRow(w, row)
	}
}

// EncodePledgeShowMemberListAllHead writes a PledgeShowMemberListAll payload
// up to its rows, ignoring p.Members: the caller writes exactly rows of them
// with EncodePledgeRosterRow, so a sender need not build the list.
func EncodePledgeShowMemberListAllHead(w *wire.Writer, p PledgeShowMemberListAll, rows int) {
	w.WriteUint8(opcode.GameServerPledgeShowMemberListAll)
	w.WriteInt32(wire.BoolInt32(p.PledgeType != 0))
	w.WriteInt32(p.ClanID)
	w.WriteInt32(p.PledgeType)
	writePledgeRosterHeader(w, p.PledgeRosterHeader)
	w.WriteInt32(int32(rows))
}

// DecodePledgeShowMemberListAll parses a PledgeShowMemberListAll payload.
func DecodePledgeShowMemberListAll(payload []byte) (PledgeShowMemberListAll, error) {
	r := newReader("PledgeShowMemberListAll", opcode.GameServerPledgeShowMemberListAll, payload)
	sub := r.flag()
	p := PledgeShowMemberListAll{ClanID: r.ReadInt32(), PledgeType: r.ReadInt32()}
	if r.Err() == nil && sub != (p.PledgeType != 0) {
		r.fail("sub-unit flag disagrees with pledge type %d", p.PledgeType)
	}
	p.PledgeRosterHeader = r.pledgeRosterHeader()
	p.Members = r.pledgeRosterRows()
	return decoded(&r, p)
}

// PledgeShowMemberListAdd is the roster row added for a new member.
type PledgeShowMemberListAdd struct {
	PledgeMember
	PledgeType int32
}

// EncodePledgeShowMemberListAdd writes a PledgeShowMemberListAdd payload.
func EncodePledgeShowMemberListAdd(w *wire.Writer, p PledgeShowMemberListAdd) {
	w.WriteUint8(opcode.GameServerPledgeShowMemberListAdd)
	writePledgeMember(w, &p.PledgeMember)
	w.WriteInt32(p.PledgeType)
}

// DecodePledgeShowMemberListAdd parses a PledgeShowMemberListAdd payload.
func DecodePledgeShowMemberListAdd(payload []byte) (PledgeShowMemberListAdd, error) {
	r := newReader("PledgeShowMemberListAdd", opcode.GameServerPledgeShowMemberListAdd, payload)
	return decoded(&r, PledgeShowMemberListAdd{PledgeMember: r.pledgeMember(), PledgeType: r.ReadInt32()})
}

// PledgeShowMemberListUpdate replaces one member's roster row.
type PledgeShowMemberListUpdate struct {
	PledgeMember
	PledgeType int32
	HasSponsor bool
}

// EncodePledgeShowMemberListUpdate writes a PledgeShowMemberListUpdate payload.
func EncodePledgeShowMemberListUpdate(w *wire.Writer, p PledgeShowMemberListUpdate) {
	w.WriteUint8(opcode.GameServerPledgeShowMemberListUpdate)
	writePledgeMember(w, &p.PledgeMember)
	w.WriteInt32(p.PledgeType)
	w.WriteInt32(wire.BoolInt32(p.HasSponsor))
}

// DecodePledgeShowMemberListUpdate parses a PledgeShowMemberListUpdate payload.
func DecodePledgeShowMemberListUpdate(payload []byte) (PledgeShowMemberListUpdate, error) {
	r := newReader("PledgeShowMemberListUpdate", opcode.GameServerPledgeShowMemberListUpdate, payload)
	return decoded(&r, PledgeShowMemberListUpdate{PledgeMember: r.pledgeMember(), PledgeType: r.ReadInt32(), HasSponsor: r.flag()})
}

// GMViewPledgeInfo is a game master's view of Player's clan: its header, then
// every member whatever its sub-unit.
type GMViewPledgeInfo struct {
	Player string
	ClanID int32
	PledgeRosterHeader
	Members []PledgeRosterRow
}

// EncodeGMViewPledgeInfo writes a GMViewPledgeInfo payload.
func EncodeGMViewPledgeInfo(w *wire.Writer, p GMViewPledgeInfo) {
	EncodeGMViewPledgeInfoHead(w, p, len(p.Members))
	for _, row := range p.Members {
		EncodePledgeRosterRow(w, row)
	}
}

// EncodeGMViewPledgeInfoHead writes a GMViewPledgeInfo payload up to its
// rows, ignoring p.Members: the caller writes exactly rows of them with
// EncodePledgeRosterRow.
func EncodeGMViewPledgeInfoHead(w *wire.Writer, p GMViewPledgeInfo, rows int) {
	w.WriteUint8(opcode.GameServerGMViewPledgeInfo)
	w.WriteString(p.Player)
	w.WriteInt32(p.ClanID)
	w.WriteInt32(0)
	writePledgeRosterHeader(w, p.PledgeRosterHeader)
	w.WriteInt32(int32(rows))
}

// DecodeGMViewPledgeInfo parses a GMViewPledgeInfo payload.
func DecodeGMViewPledgeInfo(payload []byte) (GMViewPledgeInfo, error) {
	r := newReader("GMViewPledgeInfo", opcode.GameServerGMViewPledgeInfo, payload)
	p := GMViewPledgeInfo{Player: r.ReadString(), ClanID: r.ReadInt32()}
	r.fixed(0)
	p.PledgeRosterHeader = r.pledgeRosterHeader()
	p.Members = r.pledgeRosterRows()
	return decoded(&r, p)
}
