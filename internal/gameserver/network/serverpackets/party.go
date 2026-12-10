package serverpackets

import (
	"cmp"
	"slices"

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
type PartyMemberAt struct {
	ObjectID int32
	X, Y, Z  int32
}

// PartyChannelMember is one member row of an ExMPCCShowPartyMemberInfo
// packet.
type PartyChannelMember struct {
	Name     string
	ObjectID int32
	ClassID  int32
}

// FrameAskJoinParty asks the receiver to join requester's party under the
// loot rule.
func FrameAskJoinParty(requester string, loot int32) wire.Frame {
	w := newFrameWriter(OpcodeAskJoinParty)
	w.WriteString(requester)
	w.WriteInt32(loot)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameJoinParty tells an inviter the invited player's answer.
func FrameJoinParty(response int32) wire.Frame {
	w := newFrameWriter(OpcodeJoinParty)
	w.WriteInt32(response)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FramePartySmallWindowAll fills the receiver's party window with every
// other member.
func FramePartySmallWindowAll(leaderID, loot int32, others []PartyMember) wire.Frame {
	w := newFrameWriter(OpcodePartySmallWindowAll)
	w.WriteInt32(leaderID)
	w.WriteInt32(loot)
	w.WriteInt32(int32(len(others)))
	for _, m := range others {
		writePartyMemberVitals(w, m)
		w.WriteInt32(0)
		w.WriteInt32(m.Race)
	}
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FramePartySmallWindowAdd adds one member to the receiver's party window.
func FramePartySmallWindowAdd(leaderID, loot int32, m PartyMember) wire.Frame {
	w := newFrameWriter(OpcodePartySmallWindowAdd)
	w.WriteInt32(leaderID)
	w.WriteInt32(loot)
	writePartyMemberVitals(w, m)
	w.WriteInt32(0)
	w.WriteInt32(0)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FramePartySmallWindowDelete takes one member off the receiver's party
// window.
func FramePartySmallWindowDelete(objectID int32, name string) wire.Frame {
	w := newFrameWriter(OpcodePartySmallWindowDelete)
	w.WriteInt32(objectID)
	w.WriteString(name)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FramePartySmallWindowDeleteAll clears the receiver's party window.
func FramePartySmallWindowDeleteAll() wire.Frame {
	w := newFrameWriter(OpcodePartySmallWindowDeleteAll)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FramePartySmallWindowUpdate refreshes one member's row in the receiver's
// party window.
func FramePartySmallWindowUpdate(m PartyMember) wire.Frame {
	w := newFrameWriter(OpcodePartySmallWindowUpdate)
	writePartyMemberVitals(w, m)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

func writePartyMemberVitals(w *wire.Writer, m PartyMember) {
	w.WriteInt32(m.ObjectID)
	w.WriteString(m.Name)
	w.WriteInt32(statInt32(m.CP))
	w.WriteInt32(statInt32(m.MaxCP))
	w.WriteInt32(statInt32(m.HP))
	w.WriteInt32(statInt32(m.MaxHP))
	w.WriteInt32(statInt32(m.MP))
	w.WriteInt32(statInt32(m.MaxMP))
	w.WriteInt32(m.Level)
	w.WriteInt32(m.ClassID)
}

// FramePartyMemberPosition carries every party member's position, one row
// per member of the (party order) slice, in the order a hash map keyed by
// object id yields them (the client reads the rows by id).
func FramePartyMemberPosition(members []PartyMemberAt) wire.Frame {
	w := newFrameWriter(OpcodePartyMemberPosition)
	w.WriteInt32(int32(len(members)))
	for _, m := range inHashMapOrder(members) {
		w.WriteInt32(m.ObjectID)
		w.WriteInt32(m.X)
		w.WriteInt32(m.Y)
		w.WriteInt32(m.Z)
	}
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameExAskJoinMPCC asks the receiver to bring its party into requester's
// command channel.
func FrameExAskJoinMPCC(requester string) wire.Frame {
	w := newFrameWriter(OpcodeExtended)
	w.WriteUint16(OpcodeExAskJoinMPCC)
	w.WriteString(requester)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameExOpenMPCC shows the command channel window.
func FrameExOpenMPCC() wire.Frame { return frameExtendedOnly(OpcodeExOpenMPCC) }

// FrameExCloseMPCC closes the command channel window.
func FrameExCloseMPCC() wire.Frame { return frameExtendedOnly(OpcodeExCloseMPCC) }

// FrameExMPCCPartyInfoUpdate adds (added) or removes the party leaderName
// leads on the receiver's command channel window.
func FrameExMPCCPartyInfoUpdate(leaderName string, leaderID, members int32, added bool) wire.Frame {
	w := newFrameWriter(OpcodeExtended)
	w.WriteUint16(OpcodeExMPCCPartyInfoUpdate)
	w.WriteString(leaderName)
	w.WriteInt32(leaderID)
	w.WriteInt32(members)
	w.WriteInt32(boolInt32(added))
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameExMPCCShowPartyMemberInfo lists one party's members.
func FrameExMPCCShowPartyMemberInfo(members []PartyChannelMember) wire.Frame {
	w := newFrameWriter(OpcodeExtended)
	w.WriteUint16(OpcodeExMPCCShowPartyMemberInfo)
	w.WriteInt32(int32(len(members)))
	for _, m := range members {
		w.WriteString(m.Name)
		w.WriteInt32(m.ObjectID)
		w.WriteInt32(m.ClassID)
	}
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
