package serverpackets

import (
	"cmp"
	"slices"

	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"

	"github.com/fatal10110/acis_golang/shared/network/wireconst"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// Party and command channel packet opcodes.
const (
	OpcodeAskJoinParty              = opcode.GameServerAskJoinParty
	OpcodeJoinParty                 = opcode.GameServerJoinParty
	OpcodePartySmallWindowAll       = opcode.GameServerPartySmallWindowAll
	OpcodePartySmallWindowAdd       = opcode.GameServerPartySmallWindowAdd
	OpcodePartySmallWindowDeleteAll = opcode.GameServerPartySmallWindowDeleteAll
	OpcodePartySmallWindowDelete    = opcode.GameServerPartySmallWindowDelete
	OpcodePartySmallWindowUpdate    = opcode.GameServerPartySmallWindowUpdate
	OpcodePartyMemberPosition       = opcode.GameServerPartyMemberPosition

	OpcodeExOpenMPCC                = opcode.GameServerExOpenMPCC
	OpcodeExCloseMPCC               = opcode.GameServerExCloseMPCC
	OpcodeExAskJoinMPCC             = opcode.GameServerExAskJoinMPCC
	OpcodeExMPCCShowPartyMemberInfo = opcode.GameServerExMPCCShowPartyMemberInfo
	OpcodeExMPCCPartyInfoUpdate     = opcode.GameServerExMPCCPartyInfoUpdate
)

// Party and command channel system message ids.
const (
	SystemMessageYouInvitedS1ToParty                  = wireconst.SystemMessageYouInvitedS1ToParty
	SystemMessageYouJoinedS1Party                     = wireconst.SystemMessageYouJoinedS1Party
	SystemMessageS1JoinedParty                        = wireconst.SystemMessageS1JoinedParty
	SystemMessageS1LeftParty                          = wireconst.SystemMessageS1LeftParty
	SystemMessageYouHaveInvitedTheWrongTarget         = wireconst.SystemMessageYouHaveInvitedTheWrongTarget
	SystemMessageOnlyLeaderCanInvite                  = wireconst.SystemMessageOnlyLeaderCanInvite
	SystemMessagePartyFull                            = wireconst.SystemMessagePartyFull
	SystemMessageS1IsAlreadyInParty                   = wireconst.SystemMessageS1IsAlreadyInParty
	SystemMessageWaitingForAnotherReply               = wireconst.SystemMessageWaitingForAnotherReply
	SystemMessageFirstSelectUserToInviteToParty       = wireconst.SystemMessageFirstSelectUserToInviteToParty
	SystemMessageYouLeftParty                         = wireconst.SystemMessageYouLeftParty
	SystemMessageS1WasExpelledFromParty               = wireconst.SystemMessageS1WasExpelledFromParty
	SystemMessageHaveBeenExpelledFromParty            = wireconst.SystemMessageHaveBeenExpelledFromParty
	SystemMessagePartyDispersed                       = wireconst.SystemMessagePartyDispersed
	SystemMessageS1HasBecomeAPartyLeader              = wireconst.SystemMessageS1HasBecomeAPartyLeader
	SystemMessageOnlyPartyLeaderCanTransferRights     = wireconst.SystemMessageOnlyPartyLeaderCanTransferRights
	SystemMessageYouCannotTransferRightsToYourself    = wireconst.SystemMessageYouCannotTransferRightsToYourself
	SystemMessageCommandChannelConfirmFromS1          = wireconst.SystemMessageCommandChannelConfirmFromS1
	SystemMessageCommandChannelOnlyByLevel5ClanLeader = wireconst.SystemMessageCommandChannelOnlyByLevel5ClanLeader
	SystemMessageCommandChannelFormed                 = wireconst.SystemMessageCommandChannelFormed
	SystemMessageCommandChannelDisbanded              = wireconst.SystemMessageCommandChannelDisbanded
	SystemMessageJoinedCommandChannel                 = wireconst.SystemMessageJoinedCommandChannel
	SystemMessageDismissedFromCommandChannel          = wireconst.SystemMessageDismissedFromCommandChannel
	SystemMessageS1PartyDismissedFromCommandChannel   = wireconst.SystemMessageS1PartyDismissedFromCommandChannel
	SystemMessageCommandChannelLeaderNowS1            = wireconst.SystemMessageCommandChannelLeaderNowS1
	SystemMessageCannotLongerSetupCommandChannel      = wireconst.SystemMessageCannotLongerSetupCommandChannel
	SystemMessageCannotInviteToCommandChannel         = wireconst.SystemMessageCannotInviteToCommandChannel
	SystemMessageS1AlreadyMemberOfCommandChannel      = wireconst.SystemMessageS1AlreadyMemberOfCommandChannel
	SystemMessageS1DeclinedChannelInvitation          = wireconst.SystemMessageS1DeclinedChannelInvitation
	SystemMessageTargetCantFound                      = wireconst.SystemMessageTargetCantFound
)

// PartyMember is one member row of a party window packet. The gauges are
// the live values: the window sends them truncated toward zero and saturated
// to the wire int.
type PartyMember struct {
	ObjectID  int32
	Name      string
	CP, MaxCP float64
	HP, MaxHP float64
	MP, MaxMP float64
	Level     int32
	ClassID   int32
	Race      int32
}

// PartyMemberAt is one member's position in a PartyMemberPosition packet.
type PartyMemberAt = layout.PartyMemberAt

// PartyChannelMember is one member row of an ExMPCCShowPartyMemberInfo
// packet.
type PartyChannelMember = layout.PartyChannelMember

// FrameAskJoinParty asks the receiver to join requester's party under the
// loot rule.
func FrameAskJoinParty(requester string, loot int32) wire.Frame {
	w := newWriter()
	layout.EncodeAskJoinParty(w, layout.AskJoinParty{Requester: requester, Loot: loot})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameJoinParty tells an inviter the invited player's answer.
func FrameJoinParty(response int32) wire.Frame {
	w := newWriter()
	layout.EncodeJoinParty(w, layout.JoinParty{Response: response})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FramePartySmallWindowAll fills the receiver's party window with every
// other member.
func FramePartySmallWindowAll(leaderID, loot int32, others []PartyMember) wire.Frame {
	// A party window holds at most eight others; a longer list spills to
	// the heap.
	var buf [8]layout.PartyWindowMember
	rows := buf[:0]
	for _, m := range others {
		rows = append(rows, layout.PartyWindowMember{PartyMemberVitals: partyMemberVitals(m), Race: m.Race})
	}
	w := newWriter()
	layout.EncodePartySmallWindowAll(w, layout.PartySmallWindowAll{LeaderID: leaderID, Loot: loot, Members: rows})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FramePartySmallWindowAdd adds one member to the receiver's party window.
func FramePartySmallWindowAdd(leaderID, loot int32, m PartyMember) wire.Frame {
	w := newWriter()
	layout.EncodePartySmallWindowAdd(w, layout.PartySmallWindowAdd{LeaderID: leaderID, Loot: loot, Member: partyMemberVitals(m)})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FramePartySmallWindowDelete takes one member off the receiver's party
// window.
func FramePartySmallWindowDelete(objectID int32, name string) wire.Frame {
	w := newWriter()
	layout.EncodePartySmallWindowDelete(w, layout.PartySmallWindowDelete{ObjectID: objectID, Name: name})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FramePartySmallWindowDeleteAll clears the receiver's party window.
func FramePartySmallWindowDeleteAll() wire.Frame {
	w := newWriter()
	layout.EncodePartySmallWindowDeleteAll(w)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FramePartySmallWindowUpdate refreshes one member's row in the receiver's
// party window.
func FramePartySmallWindowUpdate(m PartyMember) wire.Frame {
	w := newWriter()
	layout.EncodePartySmallWindowUpdate(w, layout.PartySmallWindowUpdate{Member: partyMemberVitals(m)})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// partyMemberVitals is m as the party window carries it.
func partyMemberVitals(m PartyMember) layout.PartyMemberVitals {
	return layout.PartyMemberVitals{
		ObjectID: m.ObjectID, Name: m.Name,
		CP: statInt32(m.CP), MaxCP: statInt32(m.MaxCP),
		HP: statInt32(m.HP), MaxHP: statInt32(m.MaxHP),
		MP: statInt32(m.MP), MaxMP: statInt32(m.MaxMP),
		Level: m.Level, ClassID: m.ClassID,
	}
}

// FramePartyMemberPosition carries every party member's position, one row
// per member of the (party order) slice, in the order a hash map keyed by
// object id yields them (the client reads the rows by id).
func FramePartyMemberPosition(members []PartyMemberAt) wire.Frame {
	w := newWriter()
	layout.EncodePartyMemberPosition(w, layout.PartyMemberPosition{Members: inHashMapOrder(members)})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameExAskJoinMPCC asks the receiver to bring its party into requester's
// command channel.
func FrameExAskJoinMPCC(requester string) wire.Frame {
	w := newWriter()
	layout.EncodeExAskJoinMPCC(w, layout.ExAskJoinMPCC{Requester: requester})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameExOpenMPCC shows the command channel window.
func FrameExOpenMPCC() wire.Frame {
	w := newWriter()
	layout.EncodeExOpenMPCC(w)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameExCloseMPCC closes the command channel window.
func FrameExCloseMPCC() wire.Frame {
	w := newWriter()
	layout.EncodeExCloseMPCC(w)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameExMPCCPartyInfoUpdate adds (added) or removes the party leaderName
// leads on the receiver's command channel window.
func FrameExMPCCPartyInfoUpdate(leaderName string, leaderID, members int32, added bool) wire.Frame {
	w := newWriter()
	layout.EncodeExMPCCPartyInfoUpdate(w, layout.ExMPCCPartyInfoUpdate{LeaderName: leaderName, LeaderID: leaderID, Members: members, Added: added})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameExMPCCShowPartyMemberInfo lists one party's members.
func FrameExMPCCShowPartyMemberInfo(members []PartyChannelMember) wire.Frame {
	w := newWriter()
	layout.EncodeExMPCCShowPartyMemberInfo(w, layout.ExMPCCShowPartyMemberInfo{Members: members})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// inHashMapOrder returns members in the row order of a chained hash table
// keyed by object id and filled in slice order: ascending bucket, then
// insertion order within a bucket. The bucket is the id with its high half
// folded in, masked by the table size. The table starts at 16 and doubles when
// it holds more than three quarters of its size, and also when a bucket reaches
// nine nodes while the table is smaller than 64. Not modeled: a table that
// keeps the capacity it grew to across refreshes of the same packet, and the
// tree bin a ninth colliding node makes in a table of 64 or more.
func inHashMapOrder(members []PartyMemberAt) []PartyMemberAt {
	size := uint32(16)
	bucket := func(id int32) uint32 {
		h := uint32(id)
		return (h ^ h>>16) & (size - 1)
	}
	inBucket := func(upTo int, b uint32) int {
		n := 0
		for _, m := range members[:upTo] {
			if bucket(m.ObjectID) == b {
				n++
			}
		}
		return n
	}
	for i, m := range members {
		if inBucket(i+1, bucket(m.ObjectID)) >= 9 && size < 64 {
			size *= 2
		}
		if i+1 > int(size*3/4) {
			size *= 2
		}
	}
	ordered := slices.Clone(members)
	slices.SortStableFunc(ordered, func(a, b PartyMemberAt) int {
		return cmp.Compare(bucket(a.ObjectID), bucket(b.ObjectID))
	})
	return ordered
}
