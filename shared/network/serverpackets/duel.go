package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// ExDuelAskStart asks the receiver whether it takes a challenge to a duel.
type ExDuelAskStart struct {
	// Requester is the challenger's name.
	Requester string
	// Party is set for a party duel.
	Party bool
}

// EncodeExDuelAskStart writes an ExDuelAskStart payload.
func EncodeExDuelAskStart(w *wire.Writer, p ExDuelAskStart) {
	writeExtended(w, opcode.GameServerExDuelAskStart)
	w.WriteString(p.Requester)
	w.WriteInt32(wire.BoolInt32(p.Party))
}

// DecodeExDuelAskStart parses an ExDuelAskStart payload.
func DecodeExDuelAskStart(payload []byte) (ExDuelAskStart, error) {
	r := newExtendedReader("ExDuelAskStart", opcode.GameServerExDuelAskStart, payload)
	return decoded(&r, ExDuelAskStart{Requester: r.ReadString(), Party: r.flag()})
}

func encodeDuelFlag(w *wire.Writer, sub uint16, party bool) {
	writeExtended(w, sub)
	w.WriteInt32(wire.BoolInt32(party))
}

func decodeDuelFlag(packet string, sub uint16, payload []byte) (bool, error) {
	r := newExtendedReader(packet, sub, payload)
	return decoded(&r, r.flag())
}

// ExDuelReady readies the receiver's duel window.
type ExDuelReady struct{ Party bool }

// EncodeExDuelReady writes an ExDuelReady payload.
func EncodeExDuelReady(w *wire.Writer, p ExDuelReady) {
	encodeDuelFlag(w, opcode.GameServerExDuelReady, p.Party)
}

// DecodeExDuelReady parses an ExDuelReady payload.
func DecodeExDuelReady(payload []byte) (ExDuelReady, error) {
	party, err := decodeDuelFlag("ExDuelReady", opcode.GameServerExDuelReady, payload)
	return ExDuelReady{Party: party}, err
}

// ExDuelStart starts the receiver's duel.
type ExDuelStart struct{ Party bool }

// EncodeExDuelStart writes an ExDuelStart payload.
func EncodeExDuelStart(w *wire.Writer, p ExDuelStart) {
	encodeDuelFlag(w, opcode.GameServerExDuelStart, p.Party)
}

// DecodeExDuelStart parses an ExDuelStart payload.
func DecodeExDuelStart(payload []byte) (ExDuelStart, error) {
	party, err := decodeDuelFlag("ExDuelStart", opcode.GameServerExDuelStart, payload)
	return ExDuelStart{Party: party}, err
}

// ExDuelEnd ends the receiver's duel.
type ExDuelEnd struct{ Party bool }

// EncodeExDuelEnd writes an ExDuelEnd payload.
func EncodeExDuelEnd(w *wire.Writer, p ExDuelEnd) {
	encodeDuelFlag(w, opcode.GameServerExDuelEnd, p.Party)
}

// DecodeExDuelEnd parses an ExDuelEnd payload.
func DecodeExDuelEnd(payload []byte) (ExDuelEnd, error) {
	party, err := decodeDuelFlag("ExDuelEnd", opcode.GameServerExDuelEnd, payload)
	return ExDuelEnd{Party: party}, err
}

// ExDuelUpdateUserInfo refreshes one opponent in the receiver's duel window.
type ExDuelUpdateUserInfo struct {
	Name     string
	ObjectID int32
	ClassID  int32
	Level    int32
	HP       int32
	MaxHP    int32
	MP       int32
	MaxMP    int32
	CP       int32
	MaxCP    int32
}

// EncodeExDuelUpdateUserInfo writes an ExDuelUpdateUserInfo payload.
func EncodeExDuelUpdateUserInfo(w *wire.Writer, p ExDuelUpdateUserInfo) {
	writeExtended(w, opcode.GameServerExDuelUpdateUserInfo)
	w.WriteString(p.Name)
	w.WriteInt32(p.ObjectID)
	w.WriteInt32(p.ClassID)
	w.WriteInt32(p.Level)
	w.WriteInt32(p.HP)
	w.WriteInt32(p.MaxHP)
	w.WriteInt32(p.MP)
	w.WriteInt32(p.MaxMP)
	w.WriteInt32(p.CP)
	w.WriteInt32(p.MaxCP)
}

// DecodeExDuelUpdateUserInfo parses an ExDuelUpdateUserInfo payload.
func DecodeExDuelUpdateUserInfo(payload []byte) (ExDuelUpdateUserInfo, error) {
	r := newExtendedReader("ExDuelUpdateUserInfo", opcode.GameServerExDuelUpdateUserInfo, payload)
	p := ExDuelUpdateUserInfo{Name: r.ReadString(), ObjectID: r.ReadInt32(), ClassID: r.ReadInt32(), Level: r.ReadInt32()}
	p.HP = r.ReadInt32()
	p.MaxHP = r.ReadInt32()
	p.MP = r.ReadInt32()
	p.MaxMP = r.ReadInt32()
	p.CP = r.ReadInt32()
	p.MaxCP = r.ReadInt32()
	return decoded(&r, p)
}

// ChannelParty is one party row of the command channel overview.
type ChannelParty struct {
	LeaderName string
	LeaderID   int32
	Members    int32
}

// channelPartyMinSize is the wire size of a ChannelParty with an empty name.
const channelPartyMinSize = 10

// ExMultiPartyCommandChannelInfo is the command channel overview.
type ExMultiPartyCommandChannelInfo struct {
	LeaderName string
	// Members counts the members over every party.
	Members int32
	Parties []ChannelParty
}

// EncodeExMultiPartyCommandChannelInfo writes an
// ExMultiPartyCommandChannelInfo payload. The channel loot field is always 0.
func EncodeExMultiPartyCommandChannelInfo(w *wire.Writer, p ExMultiPartyCommandChannelInfo) {
	writeExtended(w, opcode.GameServerExMultiPartyCommandChannelInfo)
	w.WriteString(p.LeaderName)
	w.WriteInt32(0)
	w.WriteInt32(p.Members)
	w.WriteInt32(int32(len(p.Parties)))
	for _, party := range p.Parties {
		w.WriteString(party.LeaderName)
		w.WriteInt32(party.LeaderID)
		w.WriteInt32(party.Members)
	}
}

// DecodeExMultiPartyCommandChannelInfo parses an ExMultiPartyCommandChannelInfo
// payload.
func DecodeExMultiPartyCommandChannelInfo(payload []byte) (ExMultiPartyCommandChannelInfo, error) {
	r := newExtendedReader("ExMultiPartyCommandChannelInfo", opcode.GameServerExMultiPartyCommandChannelInfo, payload)
	p := ExMultiPartyCommandChannelInfo{LeaderName: r.ReadString()}
	r.fixed(0)
	p.Members = r.ReadInt32()
	if n := r.count(channelPartyMinSize); n > 0 {
		p.Parties = make([]ChannelParty, n)
		for i := range p.Parties {
			party := &p.Parties[i]
			party.LeaderName = r.ReadString()
			party.LeaderID = r.ReadInt32()
			party.Members = r.ReadInt32()
		}
	}
	return decoded(&r, p)
}
