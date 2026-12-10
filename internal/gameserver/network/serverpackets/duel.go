package serverpackets

import (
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
	w := newFrameWriter(OpcodeExtended)
	w.WriteUint16(OpcodeExDuelAskStart)
	w.WriteString(requester)
	w.WriteInt32(boolInt32(party))
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameExDuelReady readies the receiver's duel window.
func FrameExDuelReady(party bool) wire.Frame { return frameDuelFlag(OpcodeExDuelReady, party) }

// FrameExDuelStart starts the receiver's duel.
func FrameExDuelStart(party bool) wire.Frame { return frameDuelFlag(OpcodeExDuelStart, party) }

// FrameExDuelEnd ends the receiver's duel.
func FrameExDuelEnd(party bool) wire.Frame { return frameDuelFlag(OpcodeExDuelEnd, party) }

func frameDuelFlag(opcode uint16, party bool) wire.Frame {
	w := newFrameWriter(OpcodeExtended)
	w.WriteUint16(opcode)
	w.WriteInt32(boolInt32(party))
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
	w := newFrameWriter(OpcodeExtended)
	w.WriteUint16(OpcodeExDuelUpdateUserInfo)
	w.WriteString(u.Name)
	w.WriteInt32(u.ObjectID)
	w.WriteInt32(u.ClassID)
	w.WriteInt32(u.Level)
	w.WriteInt32(statInt32(u.HP))
	w.WriteInt32(statInt32(u.MaxHP))
	w.WriteInt32(statInt32(u.MP))
	w.WriteInt32(statInt32(u.MaxMP))
	w.WriteInt32(statInt32(u.CP))
	w.WriteInt32(statInt32(u.MaxCP))
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
