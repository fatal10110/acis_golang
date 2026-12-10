package serverpackets

import (
	"github.com/fatal10110/acis_golang/internal/commons/utf16"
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
type PartyRoom struct {
	ID         int32
	Title      string
	Location   int32
	MinLevel   int32
	MaxLevel   int32
	Members    int32
	MaxMembers int32
	LeaderName string
}

// FramePartyMatchList lists the rooms a player may browse. Rooms past the
// ones that fit one frame are left off the list, so the list always
// reaches the player.
func FramePartyMatchList(rooms []PartyRoom) wire.Frame {
	rooms = roomsInFrame(rooms)
	w := newFrameWriter(OpcodePartyMatchList)
	w.WriteInt32(boolInt32(len(rooms) > 0))
	w.WriteInt32(int32(len(rooms)))
	for _, r := range rooms {
		w.WriteInt32(r.ID)
		w.WriteString(r.Title)
		w.WriteInt32(r.Location)
		w.WriteInt32(r.MinLevel)
		w.WriteInt32(r.MaxLevel)
		w.WriteInt32(r.Members)
		w.WriteInt32(r.MaxMembers)
		w.WriteString(r.LeaderName)
	}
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
type PartyRoomTerms struct {
	ID         int32
	MaxMembers int32
	MinLevel   int32
	MaxLevel   int32
	Loot       int32
	Location   int32
	Title      string
}

// FramePartyMatchDetail shows a room's terms.
func FramePartyMatchDetail(t PartyRoomTerms) wire.Frame {
	w := newFrameWriter(OpcodePartyMatchDetail)
	w.WriteInt32(t.ID)
	w.WriteInt32(t.MaxMembers)
	w.WriteInt32(t.MinLevel)
	w.WriteInt32(t.MaxLevel)
	w.WriteInt32(t.Loot)
	w.WriteInt32(t.Location)
	w.WriteString(t.Title)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// PartyRoomMember is one row of a room's member list. Status is 1 for the
// room's leader, 2 for a member of the leader's party, 0 otherwise.
type PartyRoomMember struct {
	ObjectID int32
	Name     string
	ClassID  int32
	Level    int32
	Location int32
	Status   int32
}

func writePartyRoomMember(w *wire.Writer, m PartyRoomMember) {
	w.WriteInt32(m.ObjectID)
	w.WriteString(m.Name)
	w.WriteInt32(m.ClassID)
	w.WriteInt32(m.Level)
	w.WriteInt32(m.Location)
	w.WriteInt32(m.Status)
}

// FrameExPartyRoomMember shows a room's member list.
func FrameExPartyRoomMember(mode int32, members []PartyRoomMember) wire.Frame {
	w := newFrameWriter(OpcodeExtended)
	w.WriteUint16(OpcodeExPartyRoomMember)
	w.WriteInt32(mode)
	w.WriteInt32(int32(len(members)))
	for _, m := range members {
		writePartyRoomMember(w, m)
	}
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameExManagePartyRoomMember adds, updates or removes one row of a
// room's member list.
func FrameExManagePartyRoomMember(mode int32, m PartyRoomMember) wire.Frame {
	w := newFrameWriter(OpcodeExtended)
	w.WriteUint16(OpcodeExManagePartyRoomMember)
	w.WriteInt32(mode)
	writePartyRoomMember(w, m)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameExClosePartyRoom closes the room window.
func FrameExClosePartyRoom() wire.Frame { return frameExtendedOnly(OpcodeExClosePartyRoom) }

// FrameExAskJoinPartyRoom asks the receiver to join the room of the player
// named requester.
func FrameExAskJoinPartyRoom(requester string) wire.Frame {
	w := newFrameWriter(OpcodeExtended)
	w.WriteUint16(OpcodeExAskJoinPartyRoom)
	w.WriteString(requester)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// WaitingPlayer is one row of the party-matching waiting list.
type WaitingPlayer struct {
	Name    string
	ClassID int32
	Level   int32
}

// FrameExListPartyMatchingWaitingRoom lists the waiting players.
func FrameExListPartyMatchingWaitingRoom(mode int32, players []WaitingPlayer) wire.Frame {
	w := newFrameWriter(OpcodeExtended)
	w.WriteUint16(OpcodeExListPartyMatchingWaitingRoom)
	w.WriteInt32(mode)
	w.WriteInt32(int32(len(players)))
	for _, p := range players {
		w.WriteString(p.Name)
		w.WriteInt32(p.ClassID)
		w.WriteInt32(p.Level)
	}
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
