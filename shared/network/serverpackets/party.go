package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// AskJoinParty asks the receiver to join Requester's party under the loot
// rule.
type AskJoinParty struct {
	Requester string
	Loot      int32
}

// EncodeAskJoinParty writes a AskJoinParty payload.
func EncodeAskJoinParty(w *wire.Writer, p AskJoinParty) {
	w.WriteUint8(opcode.GameServerAskJoinParty)
	w.WriteString(p.Requester)
	w.WriteInt32(p.Loot)
}

// DecodeAskJoinParty parses a AskJoinParty payload.
func DecodeAskJoinParty(payload []byte) (AskJoinParty, error) {
	r := newReader("AskJoinParty", opcode.GameServerAskJoinParty, payload)
	return decoded(&r, AskJoinParty{Requester: r.ReadString(), Loot: r.ReadInt32()})
}

// JoinParty tells an inviter the invited player's answer.
type JoinParty struct {
	Response int32
}

// EncodeJoinParty writes a JoinParty payload.
func EncodeJoinParty(w *wire.Writer, p JoinParty) {
	w.WriteUint8(opcode.GameServerJoinParty)
	w.WriteInt32(p.Response)
}

// DecodeJoinParty parses a JoinParty payload.
func DecodeJoinParty(payload []byte) (JoinParty, error) {
	r := newReader("JoinParty", opcode.GameServerJoinParty, payload)
	return decoded(&r, JoinParty{Response: r.ReadInt32()})
}

// PartyMemberVitals is one member as the party window shows it.
type PartyMemberVitals struct {
	ObjectID  int32
	Name      string
	CP, MaxCP int32
	HP, MaxHP int32
	MP, MaxMP int32
	Level     int32
	ClassID   int32
}

func writePartyMemberVitals(w *wire.Writer, m *PartyMemberVitals) {
	w.WriteInt32(m.ObjectID)
	w.WriteString(m.Name)
	w.WriteInt32(m.CP)
	w.WriteInt32(m.MaxCP)
	w.WriteInt32(m.HP)
	w.WriteInt32(m.MaxHP)
	w.WriteInt32(m.MP)
	w.WriteInt32(m.MaxMP)
	w.WriteInt32(m.Level)
	w.WriteInt32(m.ClassID)
}

func (r *reader) partyMemberVitals() PartyMemberVitals {
	return PartyMemberVitals{
		ObjectID: r.ReadInt32(), Name: r.ReadString(),
		CP: r.ReadInt32(), MaxCP: r.ReadInt32(),
		HP: r.ReadInt32(), MaxHP: r.ReadInt32(),
		MP: r.ReadInt32(), MaxMP: r.ReadInt32(),
		Level: r.ReadInt32(), ClassID: r.ReadInt32(),
	}
}

// PartyWindowMember is one row of a whole party window.
type PartyWindowMember struct {
	PartyMemberVitals
	Race int32
}

// Smallest rows of the party lists: every string empty.
const (
	partyWindowMemberMinSize  = 46
	partyMemberAtSize         = 16
	partyChannelMemberMinSize = 10
)

// PartySmallWindowAll fills the receiver's party window with every other
// member.
type PartySmallWindowAll struct {
	LeaderID int32
	Loot     int32
	Members  []PartyWindowMember
}

// EncodePartySmallWindowAll writes a PartySmallWindowAll payload.
func EncodePartySmallWindowAll(w *wire.Writer, p PartySmallWindowAll) {
	w.WriteUint8(opcode.GameServerPartySmallWindowAll)
	w.WriteInt32(p.LeaderID)
	w.WriteInt32(p.Loot)
	w.WriteInt32(int32(len(p.Members)))
	for i := range p.Members {
		m := &p.Members[i]
		writePartyMemberVitals(w, &m.PartyMemberVitals)
		w.WriteInt32(0)
		w.WriteInt32(m.Race)
	}
}

// DecodePartySmallWindowAll parses a PartySmallWindowAll payload.
func DecodePartySmallWindowAll(payload []byte) (PartySmallWindowAll, error) {
	r := newReader("PartySmallWindowAll", opcode.GameServerPartySmallWindowAll, payload)
	p := PartySmallWindowAll{LeaderID: r.ReadInt32(), Loot: r.ReadInt32()}
	p.Members = rows(&r, partyWindowMemberMinSize, func() PartyWindowMember {
		m := PartyWindowMember{PartyMemberVitals: r.partyMemberVitals()}
		r.fixed(0)
		m.Race = r.ReadInt32()
		return m
	})
	return decoded(&r, p)
}

// PartySmallWindowAdd adds one member to the receiver's party window.
type PartySmallWindowAdd struct {
	LeaderID int32
	Loot     int32
	Member   PartyMemberVitals
}

// EncodePartySmallWindowAdd writes a PartySmallWindowAdd payload.
func EncodePartySmallWindowAdd(w *wire.Writer, p PartySmallWindowAdd) {
	w.WriteUint8(opcode.GameServerPartySmallWindowAdd)
	w.WriteInt32(p.LeaderID)
	w.WriteInt32(p.Loot)
	writePartyMemberVitals(w, &p.Member)
	w.WriteInt32(0)
	w.WriteInt32(0)
}

// DecodePartySmallWindowAdd parses a PartySmallWindowAdd payload.
func DecodePartySmallWindowAdd(payload []byte) (PartySmallWindowAdd, error) {
	r := newReader("PartySmallWindowAdd", opcode.GameServerPartySmallWindowAdd, payload)
	p := PartySmallWindowAdd{LeaderID: r.ReadInt32(), Loot: r.ReadInt32(), Member: r.partyMemberVitals()}
	r.fixed(0)
	r.fixed(0)
	return decoded(&r, p)
}

// PartySmallWindowDelete takes one member off the receiver's party window.
type PartySmallWindowDelete struct {
	ObjectID int32
	Name     string
}

// EncodePartySmallWindowDelete writes a PartySmallWindowDelete payload.
func EncodePartySmallWindowDelete(w *wire.Writer, p PartySmallWindowDelete) {
	w.WriteUint8(opcode.GameServerPartySmallWindowDelete)
	w.WriteInt32(p.ObjectID)
	w.WriteString(p.Name)
}

// DecodePartySmallWindowDelete parses a PartySmallWindowDelete payload.
func DecodePartySmallWindowDelete(payload []byte) (PartySmallWindowDelete, error) {
	r := newReader("PartySmallWindowDelete", opcode.GameServerPartySmallWindowDelete, payload)
	return decoded(&r, PartySmallWindowDelete{ObjectID: r.ReadInt32(), Name: r.ReadString()})
}

// EncodePartySmallWindowDeleteAll writes a PartySmallWindowDeleteAll payload, which clears the receiver's
// party window.
func EncodePartySmallWindowDeleteAll(w *wire.Writer) {
	w.WriteUint8(opcode.GameServerPartySmallWindowDeleteAll)
}

// DecodePartySmallWindowDeleteAll parses a PartySmallWindowDeleteAll payload.
func DecodePartySmallWindowDeleteAll(payload []byte) error {
	return decodeBare("PartySmallWindowDeleteAll", opcode.GameServerPartySmallWindowDeleteAll, payload)
}

// PartySmallWindowUpdate refreshes one member's row in the receiver's party
// window.
type PartySmallWindowUpdate struct {
	Member PartyMemberVitals
}

// EncodePartySmallWindowUpdate writes a PartySmallWindowUpdate payload.
func EncodePartySmallWindowUpdate(w *wire.Writer, p PartySmallWindowUpdate) {
	w.WriteUint8(opcode.GameServerPartySmallWindowUpdate)
	writePartyMemberVitals(w, &p.Member)
}

// DecodePartySmallWindowUpdate parses a PartySmallWindowUpdate payload.
func DecodePartySmallWindowUpdate(payload []byte) (PartySmallWindowUpdate, error) {
	r := newReader("PartySmallWindowUpdate", opcode.GameServerPartySmallWindowUpdate, payload)
	return decoded(&r, PartySmallWindowUpdate{Member: r.partyMemberVitals()})
}

// PartyMemberAt is one member's position in a PartyMemberPosition packet.
type PartyMemberAt struct {
	ObjectID int32
	X, Y, Z  int32
}

// PartyMemberPosition carries the party members' positions.
type PartyMemberPosition struct {
	Members []PartyMemberAt
}

// EncodePartyMemberPosition writes a PartyMemberPosition payload.
func EncodePartyMemberPosition(w *wire.Writer, p PartyMemberPosition) {
	w.WriteUint8(opcode.GameServerPartyMemberPosition)
	w.WriteInt32(int32(len(p.Members)))
	for _, m := range p.Members {
		w.WriteInt32(m.ObjectID)
		w.WriteInt32(m.X)
		w.WriteInt32(m.Y)
		w.WriteInt32(m.Z)
	}
}

// DecodePartyMemberPosition parses a PartyMemberPosition payload.
func DecodePartyMemberPosition(payload []byte) (PartyMemberPosition, error) {
	r := newReader("PartyMemberPosition", opcode.GameServerPartyMemberPosition, payload)
	var p PartyMemberPosition
	p.Members = rows(&r, partyMemberAtSize, func() PartyMemberAt {
		return PartyMemberAt{ObjectID: r.ReadInt32(), X: r.ReadInt32(), Y: r.ReadInt32(), Z: r.ReadInt32()}
	})
	return decoded(&r, p)
}

// ExAskJoinMPCC asks the receiver to bring its party into Requester's
// command channel.
type ExAskJoinMPCC struct {
	Requester string
}

// EncodeExAskJoinMPCC writes a ExAskJoinMPCC payload.
func EncodeExAskJoinMPCC(w *wire.Writer, p ExAskJoinMPCC) {
	writeExtended(w, opcode.GameServerExAskJoinMPCC)
	w.WriteString(p.Requester)
}

// DecodeExAskJoinMPCC parses a ExAskJoinMPCC payload.
func DecodeExAskJoinMPCC(payload []byte) (ExAskJoinMPCC, error) {
	r := newExtendedReader("ExAskJoinMPCC", opcode.GameServerExAskJoinMPCC, payload)
	return decoded(&r, ExAskJoinMPCC{Requester: r.ReadString()})
}

// EncodeExOpenMPCC writes a ExOpenMPCC payload, which shows the command channel window.
func EncodeExOpenMPCC(w *wire.Writer) {
	writeExtended(w, opcode.GameServerExOpenMPCC)
}

// DecodeExOpenMPCC parses a ExOpenMPCC payload.
func DecodeExOpenMPCC(payload []byte) error {
	return decodeBareExtended("ExOpenMPCC", opcode.GameServerExOpenMPCC, payload)
}

// EncodeExCloseMPCC writes a ExCloseMPCC payload, which closes the command channel
// window.
func EncodeExCloseMPCC(w *wire.Writer) {
	writeExtended(w, opcode.GameServerExCloseMPCC)
}

// DecodeExCloseMPCC parses a ExCloseMPCC payload.
func DecodeExCloseMPCC(payload []byte) error {
	return decodeBareExtended("ExCloseMPCC", opcode.GameServerExCloseMPCC, payload)
}

// ExMPCCPartyInfoUpdate adds (Added) or removes the party LeaderName leads
// on the receiver's command channel window.
type ExMPCCPartyInfoUpdate struct {
	LeaderName string
	LeaderID   int32
	Members    int32
	Added      bool
}

// EncodeExMPCCPartyInfoUpdate writes a ExMPCCPartyInfoUpdate payload.
func EncodeExMPCCPartyInfoUpdate(w *wire.Writer, p ExMPCCPartyInfoUpdate) {
	writeExtended(w, opcode.GameServerExMPCCPartyInfoUpdate)
	w.WriteString(p.LeaderName)
	w.WriteInt32(p.LeaderID)
	w.WriteInt32(p.Members)
	w.WriteInt32(wire.BoolInt32(p.Added))
}

// DecodeExMPCCPartyInfoUpdate parses a ExMPCCPartyInfoUpdate payload.
func DecodeExMPCCPartyInfoUpdate(payload []byte) (ExMPCCPartyInfoUpdate, error) {
	r := newExtendedReader("ExMPCCPartyInfoUpdate", opcode.GameServerExMPCCPartyInfoUpdate, payload)
	return decoded(&r, ExMPCCPartyInfoUpdate{LeaderName: r.ReadString(), LeaderID: r.ReadInt32(), Members: r.ReadInt32(), Added: r.flag()})
}

// PartyChannelMember is one member row of an ExMPCCShowPartyMemberInfo
// packet.
type PartyChannelMember struct {
	Name     string
	ObjectID int32
	ClassID  int32
}

// ExMPCCShowPartyMemberInfo lists one party's members.
type ExMPCCShowPartyMemberInfo struct {
	Members []PartyChannelMember
}

// EncodeExMPCCShowPartyMemberInfo writes a ExMPCCShowPartyMemberInfo payload.
func EncodeExMPCCShowPartyMemberInfo(w *wire.Writer, p ExMPCCShowPartyMemberInfo) {
	writeExtended(w, opcode.GameServerExMPCCShowPartyMemberInfo)
	w.WriteInt32(int32(len(p.Members)))
	for _, m := range p.Members {
		w.WriteString(m.Name)
		w.WriteInt32(m.ObjectID)
		w.WriteInt32(m.ClassID)
	}
}

// DecodeExMPCCShowPartyMemberInfo parses a ExMPCCShowPartyMemberInfo payload.
func DecodeExMPCCShowPartyMemberInfo(payload []byte) (ExMPCCShowPartyMemberInfo, error) {
	r := newExtendedReader("ExMPCCShowPartyMemberInfo", opcode.GameServerExMPCCShowPartyMemberInfo, payload)
	var p ExMPCCShowPartyMemberInfo
	p.Members = rows(&r, partyChannelMemberMinSize, func() PartyChannelMember {
		return PartyChannelMember{Name: r.ReadString(), ObjectID: r.ReadInt32(), ClassID: r.ReadInt32()}
	})
	return decoded(&r, p)
}
