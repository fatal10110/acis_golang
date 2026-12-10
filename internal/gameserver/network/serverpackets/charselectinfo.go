package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/model/item"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeCharSelectInfo is the wire opcode for CharSelectInfo, the character
// list shown at login and refreshed after every create/delete/restore.
const OpcodeCharSelectInfo = opcode.GameServerCharSelectInfo

// rhandPaperdollIndex is the equip-array position item.Slot.PaperdollIndex
// resolves a right-hand (or two-handed) weapon to.
const rhandPaperdollIndex = 7

// lhandPaperdollIndex is the left hand's equip-array position.
const lhandPaperdollIndex = 8

// maxDisplayedEnchant is the highest enchant level the client's enchant-level
// byte field can carry: the field is a signed byte, so a value above this
// would wrap negative on the wire.
const maxDisplayedEnchant = 127

// charSelectInfoCharID is the id every list entry carries ahead of its login
// name: every entry carries this same constant, never the character's object
// id.
const charSelectInfoCharID = 0x00030b7a

// paperdollWriteOrder is the equip-array position CharSelectInfo writes at
// each of its 17 paperdoll fields, in the client's expected order. Position
// 7 (the weapon hand) appears twice; that duplication is the client's own
// contract, not a mistake introduced here.
var paperdollWriteOrder = [...]int{16, 2, 1, 3, 5, 4, 6, 7, 8, 9, 10, 11, 12, 13, 7, 15, 14}

// CharacterSlot is one character-list entry: everything CharSelectInfo
// needs about one character, already resolved from the characters and
// items tables.
type CharacterSlot struct {
	Name     string
	ObjectID int32
	ClanID   int32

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

	HairStyle, HairColor, Face int32

	AccessLevel int32
	LastAccess  int64

	// DeleteTimerSeconds counts down to scheduled deletion (0 if none is
	// scheduled), or -1 for a banned character (AccessLevel < 0).
	DeleteTimerSeconds int32

	Paperdoll [item.PaperdollSlots]item.PaperdollEntry
}

// FrameCharSelectInfo builds the CharSelectInfo packet listing slots for
// loginName's session as an owned frame. activeID selects which slot the
// client highlights as the active one; -1 means "whichever was played most
// recently."
func FrameCharSelectInfo(loginName string, sessionID int32, slots []CharacterSlot, activeID int32) wire.Frame {
	w := newFrameWriter(OpcodeCharSelectInfo)
	writeCharSelectInfo(w, loginName, sessionID, slots, activeID)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

func writeCharSelectInfo(w *wire.Writer, loginName string, sessionID int32, slots []CharacterSlot, activeID int32) {
	if activeID == -1 {
		var lastAccess int64
		for i, s := range slots {
			if s.LastAccess > lastAccess {
				lastAccess = s.LastAccess
				activeID = int32(i)
			}
		}
	}

	w.WriteInt32(int32(len(slots)))

	for i, s := range slots {
		w.WriteString(s.Name)
		w.WriteInt32(charSelectInfoCharID)
		w.WriteString(loginName)
		w.WriteInt32(sessionID)
		w.WriteInt32(s.ClanID)
		w.WriteInt32(0) // builder level: GM builder mode is not modeled

		w.WriteInt32(s.Sex)
		w.WriteInt32(s.Race)
		w.WriteInt32(s.BaseClassID)

		w.WriteInt32(1)

		w.WriteInt32(s.X)
		w.WriteInt32(s.Y)
		w.WriteInt32(s.Z)

		w.WriteFloat64(s.CurHP)
		w.WriteFloat64(s.CurMP)

		w.WriteInt32(s.SP)
		w.WriteInt64(s.Exp)
		w.WriteInt32(s.Level)

		w.WriteInt32(s.Karma)
		w.WriteInt32(s.PKKills)
		w.WriteInt32(s.PvPKills)

		for j := 0; j < 7; j++ {
			w.WriteInt32(0)
		}

		for _, pos := range paperdollWriteOrder {
			w.WriteInt32(s.Paperdoll[pos].ObjectID)
		}
		for _, pos := range paperdollWriteOrder {
			w.WriteInt32(s.Paperdoll[pos].TemplateID)
		}

		w.WriteInt32(s.HairStyle)
		w.WriteInt32(s.HairColor)
		w.WriteInt32(s.Face)

		w.WriteFloat64(s.MaxHP)
		w.WriteFloat64(s.MaxMP)

		w.WriteInt32(s.DeleteTimerSeconds)
		w.WriteInt32(s.ClassID)
		w.WriteInt32(boolInt32(int32(i) == activeID))

		enchant := s.Paperdoll[rhandPaperdollIndex].EnchantLevel
		if enchant > maxDisplayedEnchant {
			enchant = maxDisplayedEnchant
		}
		w.WriteUint8(byte(enchant))
		augmentation := s.Paperdoll[rhandPaperdollIndex].AugmentationID
		if augmentation == -1 {
			augmentation = 0
		}
		w.WriteInt32(augmentation)
	}
}

func boolInt32(b bool) int32 {
	return wire.BoolInt32(b)
}
