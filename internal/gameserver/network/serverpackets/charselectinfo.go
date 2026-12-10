package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/model/item"
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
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
	if activeID == -1 {
		var lastAccess int64
		for i, s := range slots {
			if s.LastAccess > lastAccess {
				lastAccess = s.LastAccess
				activeID = int32(i)
			}
		}
	}

	// An account lists at most seven characters, so the entries stay off the
	// heap.
	var room [7]layout.CharSelectEntry
	entries := room[:0]
	for i := range slots {
		entries = append(entries, charSelectEntry(loginName, sessionID, &slots[i], int32(i) == activeID))
	}

	w := newWriter()
	layout.EncodeCharSelectInfo(w, layout.CharSelectInfo{Characters: entries})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// charSelectEntry lays one character out as the list carries it.
func charSelectEntry(loginName string, sessionID int32, s *CharacterSlot, active bool) layout.CharSelectEntry {
	weapon := s.Paperdoll[rhandPaperdollIndex]
	augmentation := weapon.AugmentationID
	if augmentation == -1 {
		augmentation = 0
	}
	e := layout.CharSelectEntry{
		Name:      s.Name,
		LoginName: loginName,
		SessionID: sessionID,
		ClanID:    s.ClanID,

		Sex:         s.Sex,
		Race:        s.Race,
		BaseClassID: s.BaseClassID,
		ClassID:     s.ClassID,

		X: s.X,
		Y: s.Y,
		Z: s.Z,

		CurHP: s.CurHP,
		CurMP: s.CurMP,
		MaxHP: s.MaxHP,
		MaxMP: s.MaxMP,

		SP:    s.SP,
		Exp:   s.Exp,
		Level: s.Level,

		Karma:    s.Karma,
		PKKills:  s.PKKills,
		PvPKills: s.PvPKills,

		HairStyle: s.HairStyle,
		HairColor: s.HairColor,
		Face:      s.Face,

		DeleteTimerSeconds: s.DeleteTimerSeconds,
		Active:             active,
		EnchantLevel:       byte(min(weapon.EnchantLevel, maxDisplayedEnchant)),
		AugmentationID:     augmentation,
	}
	for i, pos := range paperdollWriteOrder {
		e.PaperdollObjectIDs[i] = s.Paperdoll[pos].ObjectID
		e.PaperdollTemplateIDs[i] = s.Paperdoll[pos].TemplateID
	}
	return e
}

func boolInt32(b bool) int32 {
	return wire.BoolInt32(b)
}
