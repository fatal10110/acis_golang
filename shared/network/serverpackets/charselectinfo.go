package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// CharSelectPaperdollSlots is the number of equipment fields a character list
// entry carries, once as item object ids and once as item template ids.
const CharSelectPaperdollSlots = 17

// charSelectInfoCharID is the id every list entry carries ahead of its login
// name: every entry carries this same constant, never the character's object
// id.
const charSelectInfoCharID = 0x00030b7a

// charSelectZeros is the number of int32 fields after a list entry's PvP
// kills that are always zero.
const charSelectZeros = 7

// charSelectEntryMinSize is the length of a list entry whose two strings are
// empty.
const charSelectEntryMinSize = 301

// CharSelectInfo is the character list shown at login and refreshed after
// every create, delete or restore.
type CharSelectInfo struct {
	Characters []CharSelectEntry
}

// CharSelectEntry is one character of the list. LoginName and SessionID are
// the session's, repeated in every entry.
type CharSelectEntry struct {
	Name      string
	LoginName string
	SessionID int32
	ClanID    int32

	Sex, Race int32
	// BaseClassID is the class shown on the character model; ClassID the
	// class played.
	BaseClassID, ClassID int32

	X, Y, Z int32

	CurHP, CurMP float64
	MaxHP, MaxMP float64

	SP    int32
	Exp   int64
	Level int32

	Karma, PKKills, PvPKills int32

	// PaperdollObjectIDs and PaperdollTemplateIDs hold the worn items in the
	// order the client reads them.
	PaperdollObjectIDs   [CharSelectPaperdollSlots]int32
	PaperdollTemplateIDs [CharSelectPaperdollSlots]int32

	HairStyle, HairColor, Face int32

	// DeleteTimerSeconds counts down to scheduled deletion (0 if none is
	// scheduled), or -1 for a banned character.
	DeleteTimerSeconds int32
	// Active marks the entry the client highlights.
	Active bool
	// EnchantLevel and AugmentationID describe the weapon in hand.
	EnchantLevel   uint8
	AugmentationID int32
}

// EncodeCharSelectInfo writes a CharSelectInfo payload.
func EncodeCharSelectInfo(w *wire.Writer, p CharSelectInfo) {
	w.WriteUint8(opcode.GameServerCharSelectInfo)
	w.WriteInt32(int32(len(p.Characters)))
	for i := range p.Characters {
		writeCharSelectEntry(w, &p.Characters[i])
	}
}

func writeCharSelectEntry(w *wire.Writer, e *CharSelectEntry) {
	w.WriteString(e.Name)
	w.WriteInt32(charSelectInfoCharID)
	w.WriteString(e.LoginName)
	w.WriteInt32(e.SessionID)
	w.WriteInt32(e.ClanID)
	w.WriteInt32(0) // builder level: GM builder mode is not modeled

	w.WriteInt32(e.Sex)
	w.WriteInt32(e.Race)
	w.WriteInt32(e.BaseClassID)

	w.WriteInt32(1)

	w.WriteInt32(e.X)
	w.WriteInt32(e.Y)
	w.WriteInt32(e.Z)

	w.WriteFloat64(e.CurHP)
	w.WriteFloat64(e.CurMP)

	w.WriteInt32(e.SP)
	w.WriteInt64(e.Exp)
	w.WriteInt32(e.Level)

	w.WriteInt32(e.Karma)
	w.WriteInt32(e.PKKills)
	w.WriteInt32(e.PvPKills)

	for range charSelectZeros {
		w.WriteInt32(0)
	}

	for _, id := range e.PaperdollObjectIDs {
		w.WriteInt32(id)
	}
	for _, id := range e.PaperdollTemplateIDs {
		w.WriteInt32(id)
	}

	w.WriteInt32(e.HairStyle)
	w.WriteInt32(e.HairColor)
	w.WriteInt32(e.Face)

	w.WriteFloat64(e.MaxHP)
	w.WriteFloat64(e.MaxMP)

	w.WriteInt32(e.DeleteTimerSeconds)
	w.WriteInt32(e.ClassID)
	w.WriteInt32(wire.BoolInt32(e.Active))

	w.WriteUint8(e.EnchantLevel)
	w.WriteInt32(e.AugmentationID)
}

// DecodeCharSelectInfo parses a CharSelectInfo payload.
func DecodeCharSelectInfo(payload []byte) (CharSelectInfo, error) {
	r := newReader("CharSelectInfo", opcode.GameServerCharSelectInfo, payload)
	var p CharSelectInfo
	if n := r.count(charSelectEntryMinSize); n > 0 {
		p.Characters = make([]CharSelectEntry, n)
		for i := range p.Characters {
			readCharSelectEntry(&r, &p.Characters[i])
		}
	}
	return decoded(&r, p)
}

func readCharSelectEntry(r *reader, e *CharSelectEntry) {
	e.Name = r.ReadString()
	r.fixed(charSelectInfoCharID)
	e.LoginName = r.ReadString()
	e.SessionID = r.ReadInt32()
	e.ClanID = r.ReadInt32()
	r.fixed(0) // builder level

	e.Sex = r.ReadInt32()
	e.Race = r.ReadInt32()
	e.BaseClassID = r.ReadInt32()

	r.fixed(1)

	e.X = r.ReadInt32()
	e.Y = r.ReadInt32()
	e.Z = r.ReadInt32()

	e.CurHP = r.ReadFloat64()
	e.CurMP = r.ReadFloat64()

	e.SP = r.ReadInt32()
	e.Exp = r.ReadInt64()
	e.Level = r.ReadInt32()

	e.Karma = r.ReadInt32()
	e.PKKills = r.ReadInt32()
	e.PvPKills = r.ReadInt32()

	for range charSelectZeros {
		r.fixed(0)
	}

	for i := range e.PaperdollObjectIDs {
		e.PaperdollObjectIDs[i] = r.ReadInt32()
	}
	for i := range e.PaperdollTemplateIDs {
		e.PaperdollTemplateIDs[i] = r.ReadInt32()
	}

	e.HairStyle = r.ReadInt32()
	e.HairColor = r.ReadInt32()
	e.Face = r.ReadInt32()

	e.MaxHP = r.ReadFloat64()
	e.MaxMP = r.ReadFloat64()

	e.DeleteTimerSeconds = r.ReadInt32()
	e.ClassID = r.ReadInt32()
	e.Active = r.flag()

	e.EnchantLevel = r.ReadUint8()
	e.AugmentationID = r.ReadInt32()
}
