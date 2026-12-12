package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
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

// Smallest rows of the party-matching lists: every string empty.
const (
	partyRoomMinSize       = 28
	partyRoomMemberMinSize = 22
	waitingPlayerMinSize   = 10
)

// PartyMatchList lists the rooms a player may browse.
type PartyMatchList struct {
	Rooms []PartyRoom
}

// EncodePartyMatchList writes a PartyMatchList payload.
func EncodePartyMatchList(w *wire.Writer, p PartyMatchList) {
	w.WriteUint8(opcode.GameServerPartyMatchList)
	w.WriteInt32(wire.BoolInt32(len(p.Rooms) > 0))
	w.WriteInt32(int32(len(p.Rooms)))
	for _, room := range p.Rooms {
		w.WriteInt32(room.ID)
		w.WriteString(room.Title)
		w.WriteInt32(room.Location)
		w.WriteInt32(room.MinLevel)
		w.WriteInt32(room.MaxLevel)
		w.WriteInt32(room.Members)
		w.WriteInt32(room.MaxMembers)
		w.WriteString(room.LeaderName)
	}
}

// DecodePartyMatchList parses a PartyMatchList payload.
func DecodePartyMatchList(payload []byte) (PartyMatchList, error) {
	r := newReader("PartyMatchList", opcode.GameServerPartyMatchList, payload)
	listed := r.flag()
	var p PartyMatchList
	p.Rooms = rows(&r, partyRoomMinSize, func() PartyRoom {
		return PartyRoom{
			ID: r.ReadInt32(), Title: r.ReadString(), Location: r.ReadInt32(),
			MinLevel: r.ReadInt32(), MaxLevel: r.ReadInt32(),
			Members: r.ReadInt32(), MaxMembers: r.ReadInt32(), LeaderName: r.ReadString(),
		}
	})
	if r.Err() == nil && listed != (len(p.Rooms) > 0) {
		r.fail("list flag disagrees with %d rooms", len(p.Rooms))
	}
	return decoded(&r, p)
}

// PartyMatchDetail is a room's terms, as its window shows them.
type PartyMatchDetail struct {
	ID         int32
	MaxMembers int32
	MinLevel   int32
	MaxLevel   int32
	Loot       int32
	Location   int32
	Title      string
}

// EncodePartyMatchDetail writes a PartyMatchDetail payload.
func EncodePartyMatchDetail(w *wire.Writer, p PartyMatchDetail) {
	w.WriteUint8(opcode.GameServerPartyMatchDetail)
	w.WriteInt32(p.ID)
	w.WriteInt32(p.MaxMembers)
	w.WriteInt32(p.MinLevel)
	w.WriteInt32(p.MaxLevel)
	w.WriteInt32(p.Loot)
	w.WriteInt32(p.Location)
	w.WriteString(p.Title)
}

// DecodePartyMatchDetail parses a PartyMatchDetail payload.
func DecodePartyMatchDetail(payload []byte) (PartyMatchDetail, error) {
	r := newReader("PartyMatchDetail", opcode.GameServerPartyMatchDetail, payload)
	return decoded(&r, PartyMatchDetail{
		ID: r.ReadInt32(), MaxMembers: r.ReadInt32(), MinLevel: r.ReadInt32(), MaxLevel: r.ReadInt32(),
		Loot: r.ReadInt32(), Location: r.ReadInt32(), Title: r.ReadString(),
	})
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

func (r *reader) partyRoomMember() PartyRoomMember {
	return PartyRoomMember{
		ObjectID: r.ReadInt32(), Name: r.ReadString(), ClassID: r.ReadInt32(),
		Level: r.ReadInt32(), Location: r.ReadInt32(), Status: r.ReadInt32(),
	}
}

// ExPartyRoomMember is a room's member list.
type ExPartyRoomMember struct {
	Mode    int32
	Members []PartyRoomMember
}

// EncodeExPartyRoomMember writes a ExPartyRoomMember payload.
func EncodeExPartyRoomMember(w *wire.Writer, p ExPartyRoomMember) {
	writeExtended(w, opcode.GameServerExPartyRoomMember)
	w.WriteInt32(p.Mode)
	w.WriteInt32(int32(len(p.Members)))
	for _, m := range p.Members {
		writePartyRoomMember(w, m)
	}
}

// DecodeExPartyRoomMember parses a ExPartyRoomMember payload.
func DecodeExPartyRoomMember(payload []byte) (ExPartyRoomMember, error) {
	r := newExtendedReader("ExPartyRoomMember", opcode.GameServerExPartyRoomMember, payload)
	p := ExPartyRoomMember{Mode: r.ReadInt32()}
	p.Members = rows(&r, partyRoomMemberMinSize, r.partyRoomMember)
	return decoded(&r, p)
}

// ExManagePartyRoomMember adds, updates or removes one row of a room's
// member list.
type ExManagePartyRoomMember struct {
	Mode   int32
	Member PartyRoomMember
}

// EncodeExManagePartyRoomMember writes a ExManagePartyRoomMember payload.
func EncodeExManagePartyRoomMember(w *wire.Writer, p ExManagePartyRoomMember) {
	writeExtended(w, opcode.GameServerExManagePartyRoomMember)
	w.WriteInt32(p.Mode)
	writePartyRoomMember(w, p.Member)
}

// DecodeExManagePartyRoomMember parses a ExManagePartyRoomMember payload.
func DecodeExManagePartyRoomMember(payload []byte) (ExManagePartyRoomMember, error) {
	r := newExtendedReader("ExManagePartyRoomMember", opcode.GameServerExManagePartyRoomMember, payload)
	return decoded(&r, ExManagePartyRoomMember{Mode: r.ReadInt32(), Member: r.partyRoomMember()})
}

// EncodeExClosePartyRoom writes a ExClosePartyRoom payload, which closes the room window.
func EncodeExClosePartyRoom(w *wire.Writer) {
	writeExtended(w, opcode.GameServerExClosePartyRoom)
}

// DecodeExClosePartyRoom parses a ExClosePartyRoom payload.
func DecodeExClosePartyRoom(payload []byte) error {
	return decodeBareExtended("ExClosePartyRoom", opcode.GameServerExClosePartyRoom, payload)
}

// ExAskJoinPartyRoom asks the receiver to join the room of the player named
// Requester.
type ExAskJoinPartyRoom struct {
	Requester string
}

// EncodeExAskJoinPartyRoom writes a ExAskJoinPartyRoom payload.
func EncodeExAskJoinPartyRoom(w *wire.Writer, p ExAskJoinPartyRoom) {
	writeExtended(w, opcode.GameServerExAskJoinPartyRoom)
	w.WriteString(p.Requester)
}

// DecodeExAskJoinPartyRoom parses a ExAskJoinPartyRoom payload.
func DecodeExAskJoinPartyRoom(payload []byte) (ExAskJoinPartyRoom, error) {
	r := newExtendedReader("ExAskJoinPartyRoom", opcode.GameServerExAskJoinPartyRoom, payload)
	return decoded(&r, ExAskJoinPartyRoom{Requester: r.ReadString()})
}

// WaitingPlayer is one row of the party-matching waiting list.
type WaitingPlayer struct {
	Name    string
	ClassID int32
	Level   int32
}

// ExListPartyMatchingWaitingRoom lists the waiting players.
type ExListPartyMatchingWaitingRoom struct {
	Mode    int32
	Players []WaitingPlayer
}

// EncodeExListPartyMatchingWaitingRoom writes a ExListPartyMatchingWaitingRoom payload.
func EncodeExListPartyMatchingWaitingRoom(w *wire.Writer, p ExListPartyMatchingWaitingRoom) {
	writeExtended(w, opcode.GameServerExListPartyMatchingWaitingRoom)
	w.WriteInt32(p.Mode)
	w.WriteInt32(int32(len(p.Players)))
	for _, player := range p.Players {
		w.WriteString(player.Name)
		w.WriteInt32(player.ClassID)
		w.WriteInt32(player.Level)
	}
}

// DecodeExListPartyMatchingWaitingRoom parses a ExListPartyMatchingWaitingRoom payload.
func DecodeExListPartyMatchingWaitingRoom(payload []byte) (ExListPartyMatchingWaitingRoom, error) {
	r := newExtendedReader("ExListPartyMatchingWaitingRoom", opcode.GameServerExListPartyMatchingWaitingRoom, payload)
	p := ExListPartyMatchingWaitingRoom{Mode: r.ReadInt32()}
	p.Players = rows(&r, waitingPlayerMinSize, func() WaitingPlayer {
		return WaitingPlayer{Name: r.ReadString(), ClassID: r.ReadInt32(), Level: r.ReadInt32()}
	})
	return decoded(&r, p)
}
