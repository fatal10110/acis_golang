package serverpackets

import (
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// Duel server packet sub-opcodes.
const (
	OpcodeExDuelAskStart       = opcode.GameServerExDuelAskStart
	OpcodeExDuelReady          = opcode.GameServerExDuelReady
	OpcodeExDuelStart          = opcode.GameServerExDuelStart
	OpcodeExDuelEnd            = opcode.GameServerExDuelEnd
	OpcodeExDuelUpdateUserInfo = opcode.GameServerExDuelUpdateUserInfo
)

// FrameExDuelAskStart asks the receiver whether it takes requester's
// challenge to a duel, a party duel when party is set.
func FrameExDuelAskStart(requester string, party bool) wire.Frame {
	w := newWriter()
	layout.EncodeExDuelAskStart(w, layout.ExDuelAskStart{Requester: requester, Party: party})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameExDuelReady readies the receiver's duel window.
func FrameExDuelReady(party bool) wire.Frame {
	w := newWriter()
	layout.EncodeExDuelReady(w, layout.ExDuelReady{Party: party})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameExDuelStart starts the receiver's duel.
func FrameExDuelStart(party bool) wire.Frame {
	w := newWriter()
	layout.EncodeExDuelStart(w, layout.ExDuelStart{Party: party})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameExDuelEnd ends the receiver's duel.
func FrameExDuelEnd(party bool) wire.Frame {
	w := newWriter()
	layout.EncodeExDuelEnd(w, layout.ExDuelEnd{Party: party})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// DuelUserInfo is a duellist as its opponents' duel window shows it. The gauges
// are the live values; the packet narrows each to its wire int.
type DuelUserInfo struct {
	Name                 string
	ObjectID             int32
	ClassID, Level       int32
	HP, MaxHP, MP, MaxMP float64
	CP, MaxCP            float64
}

// FrameExDuelUpdateUserInfo refreshes one opponent in the receiver's duel
// window.
func FrameExDuelUpdateUserInfo(u DuelUserInfo) wire.Frame {
	w := newWriter()
	layout.EncodeExDuelUpdateUserInfo(w, layout.ExDuelUpdateUserInfo{
		Name:     u.Name,
		ObjectID: u.ObjectID,
		ClassID:  u.ClassID,
		Level:    u.Level,
		HP:       statInt32(u.HP),
		MaxHP:    statInt32(u.MaxHP),
		MP:       statInt32(u.MP),
		MaxMP:    statInt32(u.MaxMP),
		CP:       statInt32(u.CP),
		MaxCP:    statInt32(u.MaxCP),
	})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
