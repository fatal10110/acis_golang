package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// ExFishingStart shows a player casting a line.
type ExFishingStart struct {
	ObjectID int32
	// FishType is the hooked fish's type, -1 to hide it.
	FishType      int32
	Bait          location.Location
	NightLure     bool
	RankingButton bool
}

// EncodeExFishingStart writes an ExFishingStart payload.
func EncodeExFishingStart(w *wire.Writer, p ExFishingStart) {
	writeExtended(w, opcode.GameServerExFishingStart)
	w.WriteInt32(p.ObjectID)
	w.WriteInt32(p.FishType)
	writeLocation(w, p.Bait)
	w.WriteUint8(wire.BoolByte(p.NightLure))
	w.WriteUint8(wire.BoolByte(p.RankingButton))
}

// DecodeExFishingStart parses an ExFishingStart payload.
func DecodeExFishingStart(payload []byte) (ExFishingStart, error) {
	r := newExtendedReader("ExFishingStart", opcode.GameServerExFishingStart, payload)
	p := ExFishingStart{ObjectID: r.ReadInt32(), FishType: r.ReadInt32(), Bait: r.location(), NightLure: r.byteFlag(), RankingButton: r.byteFlag()}
	return decoded(&r, p)
}

// ExFishingEnd shows a player taking the line out of the water.
type ExFishingEnd struct {
	ObjectID int32
	Win      bool
}

// EncodeExFishingEnd writes an ExFishingEnd payload.
func EncodeExFishingEnd(w *wire.Writer, p ExFishingEnd) {
	writeExtended(w, opcode.GameServerExFishingEnd)
	w.WriteInt32(p.ObjectID)
	w.WriteUint8(wire.BoolByte(p.Win))
}

// DecodeExFishingEnd parses an ExFishingEnd payload.
func DecodeExFishingEnd(payload []byte) (ExFishingEnd, error) {
	r := newExtendedReader("ExFishingEnd", opcode.GameServerExFishingEnd, payload)
	return decoded(&r, ExFishingEnd{ObjectID: r.ReadInt32(), Win: r.byteFlag()})
}

// ExFishingStartCombat opens the fight with a hooked fish.
type ExFishingStartCombat struct {
	ObjectID int32
	// Time is the seconds left.
	Time int32
	HP   int32
	// Mode is 0 for a resting fish, 1 for a fighting one.
	Mode uint8
	// LureType is 0 for a beginner lure, 1 for a normal one, 2 for a night
	// one.
	LureType  uint8
	Deceptive uint8
}

// EncodeExFishingStartCombat writes an ExFishingStartCombat payload.
func EncodeExFishingStartCombat(w *wire.Writer, p ExFishingStartCombat) {
	writeExtended(w, opcode.GameServerExFishingStartCombat)
	w.WriteInt32(p.ObjectID)
	w.WriteInt32(p.Time)
	w.WriteInt32(p.HP)
	w.WriteUint8(p.Mode)
	w.WriteUint8(p.LureType)
	w.WriteUint8(p.Deceptive)
}

// DecodeExFishingStartCombat parses an ExFishingStartCombat payload.
func DecodeExFishingStartCombat(payload []byte) (ExFishingStartCombat, error) {
	r := newExtendedReader("ExFishingStartCombat", opcode.GameServerExFishingStartCombat, payload)
	p := ExFishingStartCombat{ObjectID: r.ReadInt32(), Time: r.ReadInt32(), HP: r.ReadInt32(), Mode: r.ReadUint8(), LureType: r.ReadUint8(), Deceptive: r.ReadUint8()}
	return decoded(&r, p)
}

// FishingHPRegen is one fight gauge update.
type FishingHPRegen struct {
	Time, HP  int32
	Mode      uint8 // 0 HP stops, 1 HP rises
	GoodUse   uint8 // 0 none, 1 success, 2 failure
	Anim      uint8 // 0 none, 1 pumping, 2 reeling
	Penalty   int32
	Deceptive uint8 // 0 normal HP bar, 1 purple HP bar
}

// ExFishingHpRegen updates a player's fight gauge.
type ExFishingHpRegen struct {
	ObjectID int32
	FishingHPRegen
}

// EncodeExFishingHpRegen writes an ExFishingHpRegen payload.
func EncodeExFishingHpRegen(w *wire.Writer, p ExFishingHpRegen) {
	writeExtended(w, opcode.GameServerExFishingHpRegen)
	w.WriteInt32(p.ObjectID)
	w.WriteInt32(p.Time)
	w.WriteInt32(p.HP)
	w.WriteUint8(p.Mode)
	w.WriteUint8(p.GoodUse)
	w.WriteUint8(p.Anim)
	w.WriteInt32(p.Penalty)
	w.WriteUint8(p.Deceptive)
}

// DecodeExFishingHpRegen parses an ExFishingHpRegen payload.
func DecodeExFishingHpRegen(payload []byte) (ExFishingHpRegen, error) {
	r := newExtendedReader("ExFishingHpRegen", opcode.GameServerExFishingHpRegen, payload)
	p := ExFishingHpRegen{ObjectID: r.ReadInt32(), FishingHPRegen: FishingHPRegen{
		Time: r.ReadInt32(), HP: r.ReadInt32(),
		Mode: r.ReadUint8(), GoodUse: r.ReadUint8(), Anim: r.ReadUint8(),
		Penalty: r.ReadInt32(), Deceptive: r.ReadUint8(),
	}}
	return decoded(&r, p)
}
