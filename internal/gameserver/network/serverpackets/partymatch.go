package serverpackets

import (
	"github.com/fatal10110/acis_golang/internal/commons/utf16"
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// Party-matching packet opcodes.
const (
	OpcodePartyMatchList   = opcode.GameServerPartyMatchList
	OpcodePartyMatchDetail = opcode.GameServerPartyMatchDetail

	OpcodeExPartyRoomMember              = opcode.GameServerExPartyRoomMember
	OpcodeExClosePartyRoom               = opcode.GameServerExClosePartyRoom
	OpcodeExManagePartyRoomMember        = opcode.GameServerExManagePartyRoomMember
	OpcodeExAskJoinPartyRoom             = opcode.GameServerExAskJoinPartyRoom
	OpcodeExListPartyMatchingWaitingRoom = opcode.GameServerExListPartyMatchingWaitingRoom
)

// Party-matching system message ids.
const (
	SystemMessagePartyRoomCreated               = wireconst.SystemMessagePartyRoomCreated
	SystemMessagePartyRoomRevised               = wireconst.SystemMessagePartyRoomRevised
	SystemMessagePartyRoomExited                = wireconst.SystemMessagePartyRoomExited
	SystemMessageS1LeftPartyRoom                = wireconst.SystemMessageS1LeftPartyRoom
	SystemMessageOustedFromPartyRoom            = wireconst.SystemMessageOustedFromPartyRoom
	SystemMessagePartyRoomDisbanded             = wireconst.SystemMessagePartyRoomDisbanded
	SystemMessageCantViewPartyRooms             = wireconst.SystemMessageCantViewPartyRooms
	SystemMessagePartyRoomLeaderChanged         = wireconst.SystemMessagePartyRoomLeaderChanged
	SystemMessageCantEnterPartyRoom             = wireconst.SystemMessageCantEnterPartyRoom
	SystemMessageCannotDismissPartyMember       = wireconst.SystemMessageCannotDismissPartyMember
	SystemMessagePartyMatchingRequestNoResponse = wireconst.SystemMessagePartyMatchingRequestNoResponse
	SystemMessageS1EnteredPartyRoom             = wireconst.SystemMessageS1EnteredPartyRoom
)

// PartyRoom is one row of a party-matching room list.
type PartyRoom = layout.PartyRoom

// FramePartyMatchList lists the rooms a player may browse. Rooms past the
// ones that fit one frame are left off the list, so the list always
// reaches the player.
func FramePartyMatchList(rooms []PartyRoom) wire.Frame {
	w := newWriter()
	layout.EncodePartyMatchList(w, layout.PartyMatchList{Rooms: roomsInFrame(rooms)})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// roomsInFrame returns the leading rooms whose rows fit one PartyMatchList
// frame.
func roomsInFrame(rooms []PartyRoom) []PartyRoom {
	const head = wire.FrameHeaderSize + 1 + 4 + 4 // opcode, flag, count
	const ints = 6 * 4
	size := head
	for i, r := range rooms {
		size += ints + 2*(utf16.Len(r.Title)+1) + 2*(utf16.Len(r.LeaderName)+1)
		if size > wire.MaxFrameLength {
			return rooms[:i]
		}
	}
	return rooms
}

// PartyRoomTerms are a room's terms, as its window shows them.
type PartyRoomTerms = layout.PartyMatchDetail

// FramePartyMatchDetail shows a room's terms.
func FramePartyMatchDetail(t PartyRoomTerms) wire.Frame {
	w := newWriter()
	layout.EncodePartyMatchDetail(w, t)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// PartyRoomMember is one row of a room's member list. Status is 1 for the
// room's leader, 2 for a member of the leader's party, 0 otherwise.
type PartyRoomMember = layout.PartyRoomMember

// FrameExPartyRoomMember shows a room's member list.
func FrameExPartyRoomMember(mode int32, members []PartyRoomMember) wire.Frame {
	w := newWriter()
	layout.EncodeExPartyRoomMember(w, layout.ExPartyRoomMember{Mode: mode, Members: members})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameExManagePartyRoomMember adds, updates or removes one row of a
// room's member list.
func FrameExManagePartyRoomMember(mode int32, m PartyRoomMember) wire.Frame {
	w := newWriter()
	layout.EncodeExManagePartyRoomMember(w, layout.ExManagePartyRoomMember{Mode: mode, Member: m})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameExClosePartyRoom closes the room window.
func FrameExClosePartyRoom() wire.Frame {
	w := newWriter()
	layout.EncodeExClosePartyRoom(w)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameExAskJoinPartyRoom asks the receiver to join the room of the player
// named requester.
func FrameExAskJoinPartyRoom(requester string) wire.Frame {
	w := newWriter()
	layout.EncodeExAskJoinPartyRoom(w, layout.ExAskJoinPartyRoom{Requester: requester})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// WaitingPlayer is one row of the party-matching waiting list.
type WaitingPlayer = layout.WaitingPlayer

// FrameExListPartyMatchingWaitingRoom lists the waiting players.
func FrameExListPartyMatchingWaitingRoom(mode int32, players []WaitingPlayer) wire.Frame {
	w := newWriter()
	layout.EncodeExListPartyMatchingWaitingRoom(w, layout.ExListPartyMatchingWaitingRoom{Mode: mode, Players: players})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
