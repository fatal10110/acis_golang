package serverpackets

import (
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

const (
	// OpcodePledgeShowMemberListAll is the wire opcode for a pledge member list.
	OpcodePledgeShowMemberListAll = opcode.GameServerPledgeShowMemberListAll
	// OpcodePledgeShowMemberListUpdate is the wire opcode for a pledge member row update.
	OpcodePledgeShowMemberListUpdate = opcode.GameServerPledgeShowMemberListUpdate
)

// PledgeMemberList is the clan header and member rows sent to the pledge UI.
type PledgeMemberList struct {
	ClanID      int32
	PledgeType  int32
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
	Members     []PledgeMemberListMember
}

// PledgeMemberListMember is one member row in the pledge UI.
type PledgeMemberListMember struct {
	Name           string
	Level          int32
	ClassID        int32
	Sex            int32
	Race           int32
	OnlineObjectID int32
	PledgeType     int32
	HasSponsor     bool
}

// FramePledgeShowMemberListAll builds a pledge member list packet.
func FramePledgeShowMemberListAll(list PledgeMemberList) wire.Frame {
	w := newWriter()
	layout.EncodePledgeShowMemberListAllHead(w, layout.PledgeShowMemberListAll{
		ClanID:             list.ClanID,
		PledgeType:         list.PledgeType,
		PledgeRosterHeader: pledgeRosterHeader(list),
	}, pledgeMemberCount(list.Members, list.PledgeType))
	for _, member := range list.Members {
		if member.PledgeType != list.PledgeType {
			continue
		}
		layout.EncodePledgeRosterRow(w, pledgeRosterRow(member))
	}
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FramePledgeShowMemberListUpdate builds a pledge member row update packet.
func FramePledgeShowMemberListUpdate(member PledgeMemberListMember) wire.Frame {
	w := newWriter()
	layout.EncodePledgeShowMemberListUpdate(w, layout.PledgeShowMemberListUpdate{PledgeMember: pledgeMember(member), PledgeType: member.PledgeType, HasSponsor: member.HasSponsor})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

func pledgeMemberCount(members []PledgeMemberListMember, pledgeType int32) int {
	var count int
	for _, member := range members {
		if member.PledgeType == pledgeType {
			count++
		}
	}
	return count
}

// pledgeRosterHeader is list's clan header as the roster packets carry it.
func pledgeRosterHeader(list PledgeMemberList) layout.PledgeRosterHeader {
	return layout.PledgeRosterHeader{
		PledgeName: list.PledgeName, LeaderName: list.LeaderName, CrestID: list.CrestID,
		Level: list.Level, CastleID: list.CastleID, ClanHallID: list.ClanHallID,
		Rank: list.Rank, Reputation: list.Reputation, Dissolving: list.Dissolving,
		AllyID: list.AllyID, AllyName: list.AllyName, AllyCrestID: list.AllyCrestID, AtWar: list.AtWar,
	}
}

func pledgeMember(m PledgeMemberListMember) layout.PledgeMember {
	return layout.PledgeMember{
		Name: m.Name, Level: m.Level, ClassID: m.ClassID,
		Sex: m.Sex, Race: m.Race, OnlineObjectID: m.OnlineObjectID,
	}
}

func pledgeRosterRow(m PledgeMemberListMember) layout.PledgeRosterRow {
	return layout.PledgeRosterRow{PledgeMember: pledgeMember(m), HasSponsor: m.HasSponsor}
}
