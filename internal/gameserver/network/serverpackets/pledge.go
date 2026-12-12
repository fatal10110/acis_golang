package serverpackets

import (
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// Clan packet opcodes.
const (
	OpcodeManagePledgePower          = opcode.GameServerManagePledgePower
	OpcodeAskJoinPledge              = opcode.GameServerAskJoinPledge
	OpcodeJoinPledge                 = opcode.GameServerJoinPledge
	OpcodePledgeShowMemberListAdd    = opcode.GameServerPledgeShowMemberListAdd
	OpcodePledgeShowMemberListDelete = opcode.GameServerPledgeShowMemberListDelete
	OpcodePledgeShowMemberListDelAll = opcode.GameServerPledgeShowMemberListDelAll
	OpcodePledgeInfo                 = opcode.GameServerPledgeInfo
	OpcodePledgeShowInfoUpdate       = opcode.GameServerPledgeShowInfoUpdate
	OpcodePledgeStatusChanged        = opcode.GameServerPledgeStatusChanged

	OpcodeExPledgePowerGradeList    = opcode.GameServerExPledgePowerGradeList
	OpcodeExPledgeReceivePowerInfo  = opcode.GameServerExPledgeReceivePowerInfo
	OpcodeExPledgeReceiveMemberInfo = opcode.GameServerExPledgeReceiveMemberInfo
)

// PledgeHeader is a clan's header as PledgeShowInfoUpdate carries it.
type PledgeHeader = layout.PledgeShowInfoUpdate

// FramePledgeShowInfoUpdate builds the clan header refresh.
func FramePledgeShowInfoUpdate(h PledgeHeader) wire.Frame {
	w := newWriter()
	layout.EncodePledgeShowInfoUpdate(w, h)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FramePledgeShowMemberListAdd builds the roster row added for a new
// member.
func FramePledgeShowMemberListAdd(m PledgeMemberListMember) wire.Frame {
	w := newWriter()
	layout.EncodePledgeShowMemberListAdd(w, layout.PledgeShowMemberListAdd{PledgeMember: pledgeMember(m), PledgeType: m.PledgeType})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FramePledgeShowMemberListDelete builds the removal of the roster row
// named name.
func FramePledgeShowMemberListDelete(name string) wire.Frame {
	w := newWriter()
	layout.EncodePledgeShowMemberListDelete(w, layout.PledgeShowMemberListDelete{Name: name})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FramePledgeShowMemberListDeleteAll builds the packet that clears and
// disables the clan window.
func FramePledgeShowMemberListDeleteAll() wire.Frame {
	w := newWriter()
	layout.EncodePledgeShowMemberListDeleteAll(w)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FramePledgeInfo builds a clan's name card: id, name and alliance name.
func FramePledgeInfo(clanID int32, name, allyName string) wire.Frame {
	w := newWriter()
	layout.EncodePledgeInfo(w, layout.PledgeInfo{ClanID: clanID, Name: name, AllyName: allyName})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FramePledgeStatusChanged builds a clan's leader, crest and alliance
// status.
func FramePledgeStatusChanged(leaderID, clanID, crestID, allyID, allyCrestID int32) wire.Frame {
	w := newWriter()
	layout.EncodePledgeStatusChanged(w, layout.PledgeStatusChanged{LeaderID: leaderID, ClanID: clanID, CrestID: crestID, AllyID: allyID, AllyCrestID: allyCrestID})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameAskJoinPledge builds the invitation dialog from requesterID into
// the clan named pledgeName.
func FrameAskJoinPledge(requesterID int32, pledgeName string) wire.Frame {
	w := newWriter()
	layout.EncodeAskJoinPledge(w, layout.AskJoinPledge{RequesterID: requesterID, PledgeName: pledgeName})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameJoinPledge builds the notice that the player joined clanID.
func FrameJoinPledge(clanID int32) wire.Frame {
	w := newWriter()
	layout.EncodeJoinPledge(w, layout.JoinPledge{ClanID: clanID})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameManagePledgePower builds a rank's privileges for the privilege
// window.
func FrameManagePledgePower(rank, action, privs int32) wire.Frame {
	w := newWriter()
	layout.EncodeManagePledgePower(w, layout.ManagePledgePower{Rank: rank, Action: action, Privs: privs})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FramePledgePowerGradeList builds the member count of each rank 1-9;
// counts is indexed by rank, 0 being the leader's.
func FramePledgePowerGradeList(counts [10]int) wire.Frame {
	var list layout.PledgePowerGradeList
	for i := range list.Counts {
		list.Counts[i] = int32(counts[i+1])
	}
	w := newWriter()
	layout.EncodePledgePowerGradeList(w, list)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FramePledgeReceivePowerInfo builds a member's rank and that rank's
// privileges.
func FramePledgeReceivePowerInfo(powerGrade int32, name string, privs int32) wire.Frame {
	w := newWriter()
	layout.EncodePledgeReceivePowerInfo(w, layout.PledgeReceivePowerInfo{PowerGrade: powerGrade, Name: name, Privs: privs})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// PledgeMemberInfo is one member's detail card.
type PledgeMemberInfo = layout.PledgeReceiveMemberInfo

// FramePledgeReceiveMemberInfo builds a member's detail card.
func FramePledgeReceiveMemberInfo(m PledgeMemberInfo) wire.Frame {
	w := newWriter()
	layout.EncodePledgeReceiveMemberInfo(w, m)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
