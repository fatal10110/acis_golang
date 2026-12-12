package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// gmViewBonusSlots is the bonus-slot word GMViewCharacterInfo writes, armed
// or not.
const gmViewBonusSlots = 0x28

// gmViewRunningMark follows the running flag in GMViewCharacterInfo: the
// low byte of 321.
const gmViewRunningMark = 321 & 0xff

// GMViewCharacterInfo is the game master's status view of a character:
// UserInfo's character, combat and appearance fields under the character's
// own name and title, without the party, cubic, fishing and cursed weapon
// state. The paperdoll arrays are in the wire's slot order.
type GMViewCharacterInfo struct {
	At       location.Location
	Heading  int32
	ObjectID int32
	Name     string
	Race     int32
	Sex      int32
	ClassID  int32
	Level    int32
	Exp      int64

	STR, DEX, CON, INT, WIT, MEN int32

	MaxHP, CurHP               int32
	MaxMP, CurMP               int32
	SP                         int32
	CurrentWeight, WeightLimit int32

	PaperdollObjectIDs   [CharSelectPaperdollSlots]int32
	PaperdollTemplateIDs [CharSelectPaperdollSlots]int32

	PAtk, PAtkSpd, PDef             int32
	Evasion, Accuracy, CriticalRate int32
	MAtk, MAtkSpd, MDef             int32
	PvPFlag, Karma                  int32

	RunSpd, WalkSpd, SwimSpd int32
	// FlyRunSpd and FlyWalkSpd are zero on the ground.
	FlyRunSpd, FlyWalkSpd int32

	MoveMultiplier, AtkSpdMultiplier float64
	CollisionRadius, CollisionHeight float64

	HairStyle, HairColor, Face int32
	IsGM                       bool
	Title                      string
	ClanID, ClanCrestID        int32
	AllyID                     int32
	MountType, OperateType     uint8
	CanCrystallize             bool
	PKKills, PvPKills          int32
	RecommendationsLeft        uint16
	RecommendationsHave        uint16
	MaxCP, CurCP               int32
	Running                    bool
	PledgeClass                int32
	Noble, Hero                bool
	NameColor, TitleColor      int32
}

// EncodeGMViewCharacterInfo writes a GMViewCharacterInfo payload.
func EncodeGMViewCharacterInfo(w *wire.Writer, p GMViewCharacterInfo) {
	w.WriteUint8(opcode.GameServerGMViewCharacterInfo)
	writeLocation(w, p.At)
	w.WriteInt32(p.Heading)
	w.WriteInt32(p.ObjectID)
	w.WriteString(p.Name)
	w.WriteInt32(p.Race)
	w.WriteInt32(p.Sex)
	w.WriteInt32(p.ClassID)
	w.WriteInt32(p.Level)
	w.WriteInt64(p.Exp)
	w.WriteInt32(p.STR)
	w.WriteInt32(p.DEX)
	w.WriteInt32(p.CON)
	w.WriteInt32(p.INT)
	w.WriteInt32(p.WIT)
	w.WriteInt32(p.MEN)
	w.WriteInt32(p.MaxHP)
	w.WriteInt32(p.CurHP)
	w.WriteInt32(p.MaxMP)
	w.WriteInt32(p.CurMP)
	w.WriteInt32(p.SP)
	w.WriteInt32(p.CurrentWeight)
	w.WriteInt32(p.WeightLimit)
	w.WriteInt32(gmViewBonusSlots)
	for _, id := range p.PaperdollObjectIDs {
		w.WriteInt32(id)
	}
	for _, id := range p.PaperdollTemplateIDs {
		w.WriteInt32(id)
	}
	for range 34 {
		w.WriteUint16(0)
	}
	w.WriteInt32(p.PAtk)
	w.WriteInt32(p.PAtkSpd)
	w.WriteInt32(p.PDef)
	w.WriteInt32(p.Evasion)
	w.WriteInt32(p.Accuracy)
	w.WriteInt32(p.CriticalRate)
	w.WriteInt32(p.MAtk)
	w.WriteInt32(p.MAtkSpd)
	w.WriteInt32(p.PAtkSpd)
	w.WriteInt32(p.MDef)
	w.WriteInt32(p.PvPFlag)
	w.WriteInt32(p.Karma)
	w.WriteInt32(p.RunSpd)
	w.WriteInt32(p.WalkSpd)
	w.WriteInt32(p.SwimSpd)
	w.WriteInt32(p.SwimSpd)
	w.WriteInt32(0)
	w.WriteInt32(0)
	w.WriteInt32(p.FlyRunSpd)
	w.WriteInt32(p.FlyWalkSpd)
	w.WriteFloat64(p.MoveMultiplier)
	w.WriteFloat64(p.AtkSpdMultiplier)
	w.WriteFloat64(p.CollisionRadius)
	w.WriteFloat64(p.CollisionHeight)
	w.WriteInt32(p.HairStyle)
	w.WriteInt32(p.HairColor)
	w.WriteInt32(p.Face)
	writeFlag(w, p.IsGM)
	w.WriteString(p.Title)
	w.WriteInt32(p.ClanID)
	w.WriteInt32(p.ClanCrestID)
	w.WriteInt32(p.AllyID)
	w.WriteUint8(p.MountType)
	w.WriteUint8(p.OperateType)
	writeByteFlag(w, p.CanCrystallize)
	w.WriteInt32(p.PKKills)
	w.WriteInt32(p.PvPKills)
	w.WriteUint16(p.RecommendationsLeft)
	w.WriteUint16(p.RecommendationsHave)
	w.WriteInt32(p.ClassID)
	w.WriteInt32(0)
	w.WriteInt32(p.MaxCP)
	w.WriteInt32(p.CurCP)
	writeByteFlag(w, p.Running)
	w.WriteUint8(gmViewRunningMark)
	w.WriteInt32(p.PledgeClass)
	writeByteFlag(w, p.Noble)
	writeByteFlag(w, p.Hero)
	w.WriteInt32(p.NameColor)
	w.WriteInt32(p.TitleColor)
}

// DecodeGMViewCharacterInfo parses a GMViewCharacterInfo payload.
func DecodeGMViewCharacterInfo(payload []byte) (GMViewCharacterInfo, error) {
	r := newReader("GMViewCharacterInfo", opcode.GameServerGMViewCharacterInfo, payload)
	p := GMViewCharacterInfo{
		At: r.location(), Heading: r.ReadInt32(), ObjectID: r.ReadInt32(), Name: r.ReadString(),
		Race: r.ReadInt32(), Sex: r.ReadInt32(), ClassID: r.ReadInt32(), Level: r.ReadInt32(), Exp: r.ReadInt64(),
		STR: r.ReadInt32(), DEX: r.ReadInt32(), CON: r.ReadInt32(), INT: r.ReadInt32(), WIT: r.ReadInt32(), MEN: r.ReadInt32(),
		MaxHP: r.ReadInt32(), CurHP: r.ReadInt32(), MaxMP: r.ReadInt32(), CurMP: r.ReadInt32(),
		SP: r.ReadInt32(), CurrentWeight: r.ReadInt32(), WeightLimit: r.ReadInt32(),
	}
	r.fixed(gmViewBonusSlots)
	p.PaperdollObjectIDs = r.paperdoll()
	p.PaperdollTemplateIDs = r.paperdoll()
	r.zeros16(34)
	p.PAtk, p.PAtkSpd, p.PDef = r.ReadInt32(), r.ReadInt32(), r.ReadInt32()
	p.Evasion, p.Accuracy, p.CriticalRate = r.ReadInt32(), r.ReadInt32(), r.ReadInt32()
	p.MAtk, p.MAtkSpd = r.ReadInt32(), r.ReadInt32()
	r.fixed(p.PAtkSpd)
	p.MDef, p.PvPFlag, p.Karma = r.ReadInt32(), r.ReadInt32(), r.ReadInt32()
	p.RunSpd, p.WalkSpd, p.SwimSpd = r.ReadInt32(), r.ReadInt32(), r.ReadInt32()
	r.fixed(p.SwimSpd)
	r.fixed(0)
	r.fixed(0)
	p.FlyRunSpd, p.FlyWalkSpd = r.ReadInt32(), r.ReadInt32()
	p.MoveMultiplier, p.AtkSpdMultiplier = r.ReadFloat64(), r.ReadFloat64()
	p.CollisionRadius, p.CollisionHeight = r.ReadFloat64(), r.ReadFloat64()
	p.HairStyle, p.HairColor, p.Face = r.ReadInt32(), r.ReadInt32(), r.ReadInt32()
	p.IsGM = r.flag()
	p.Title = r.ReadString()
	p.ClanID, p.ClanCrestID, p.AllyID = r.ReadInt32(), r.ReadInt32(), r.ReadInt32()
	p.MountType, p.OperateType = r.ReadUint8(), r.ReadUint8()
	p.CanCrystallize = r.byteFlag()
	p.PKKills, p.PvPKills = r.ReadInt32(), r.ReadInt32()
	p.RecommendationsLeft, p.RecommendationsHave = r.ReadUint16(), r.ReadUint16()
	r.fixed(p.ClassID)
	r.fixed(0)
	p.MaxCP, p.CurCP = r.ReadInt32(), r.ReadInt32()
	p.Running = r.byteFlag()
	r.fixedByte(gmViewRunningMark)
	p.PledgeClass = r.ReadInt32()
	p.Noble, p.Hero = r.byteFlag(), r.byteFlag()
	p.NameColor, p.TitleColor = r.ReadInt32(), r.ReadInt32()
	return decoded(&r, p)
}

// gmViewSkillSize is the wire size of one skill row of GMViewSkillInfo.
const gmViewSkillSize = 13

// GMViewSkillInfo is the game master's view of a character's skills.
type GMViewSkillInfo struct {
	Name   string
	Skills []SkillListEntry
}

// EncodeGMViewSkillInfo writes a GMViewSkillInfo payload.
func EncodeGMViewSkillInfo(w *wire.Writer, p GMViewSkillInfo) {
	w.WriteUint8(opcode.GameServerGMViewSkillInfo)
	w.WriteString(p.Name)
	w.WriteInt32(int32(len(p.Skills)))
	for _, s := range p.Skills {
		writeFlag(w, s.Passive)
		w.WriteInt32(s.Level)
		w.WriteInt32(s.ID)
		writeByteFlag(w, s.Disabled)
	}
}

// DecodeGMViewSkillInfo parses a GMViewSkillInfo payload.
func DecodeGMViewSkillInfo(payload []byte) (GMViewSkillInfo, error) {
	r := newReader("GMViewSkillInfo", opcode.GameServerGMViewSkillInfo, payload)
	p := GMViewSkillInfo{Name: r.ReadString()}
	p.Skills = rows(&r, gmViewSkillSize, func() SkillListEntry {
		var s SkillListEntry
		s.Passive = r.flag()
		s.Level, s.ID = r.ReadInt32(), r.ReadInt32()
		s.Disabled = r.byteFlag()
		return s
	})
	return decoded(&r, p)
}

// GMViewQuestList is the game master's view of a character's quest log.
type GMViewQuestList struct {
	Name   string
	Quests []QuestListEntry
}

// EncodeGMViewQuestList writes a GMViewQuestList payload.
func EncodeGMViewQuestList(w *wire.Writer, p GMViewQuestList) {
	w.WriteUint8(opcode.GameServerGMViewQuestList)
	w.WriteString(p.Name)
	w.WriteUint16(uint16(len(p.Quests)))
	for _, q := range p.Quests {
		w.WriteInt32(q.QuestID)
		w.WriteInt32(q.Flags)
	}
}

// DecodeGMViewQuestList parses a GMViewQuestList payload.
func DecodeGMViewQuestList(payload []byte) (GMViewQuestList, error) {
	r := newReader("GMViewQuestList", opcode.GameServerGMViewQuestList, payload)
	p := GMViewQuestList{Name: r.ReadString()}
	p.Quests = rows16(&r, questListEntrySize, func() QuestListEntry {
		return QuestListEntry{QuestID: r.ReadInt32(), Flags: r.ReadInt32()}
	})
	return decoded(&r, p)
}

// gmViewWarehouseItemMinSize is the wire size of a warehouse row that cannot
// be worn.
const gmViewWarehouseItemMinSize = 22

// GMViewWarehouseItem is one row of GMViewWarehouseWithdrawList. Only an
// equipable item's row carries the fields after Equipable, and the row does
// not say whether it does.
type GMViewWarehouseItem struct {
	Category    uint16
	ObjectID    int32
	ItemID      int32
	Count       int32
	SubCategory uint16
	CustomType1 uint16

	Equipable       bool
	BodyPart        int32
	Enchant         uint16
	SoulshotCount   uint16
	SpiritshotCount uint16
	// Augmentation is the attributes of an augmented weapon, 0 otherwise,
	// which the wire splits into the low and the high half.
	Augmentation int32
}

// GMViewWarehouseWithdrawList is the game master's view of a warehouse:
// Name is the player, or the leader of the clan, it belongs to.
type GMViewWarehouseWithdrawList struct {
	Name  string
	Adena int32
	Items []GMViewWarehouseItem
}

// EncodeGMViewWarehouseWithdrawList writes a GMViewWarehouseWithdrawList
// payload.
func EncodeGMViewWarehouseWithdrawList(w *wire.Writer, p GMViewWarehouseWithdrawList) {
	offset := EncodeGMViewWarehouseWithdrawListHead(w, p.Name, p.Adena)
	w.PatchUint16(offset, uint16(len(p.Items)))
	for i := range p.Items {
		EncodeGMViewWarehouseItem(w, &p.Items[i])
	}
}

// EncodeGMViewWarehouseWithdrawListHead writes a
// GMViewWarehouseWithdrawList up to its rows and returns the offset of the
// row count, which the sender patches with PatchUint16 once it has written
// the rows with EncodeGMViewWarehouseItem.
func EncodeGMViewWarehouseWithdrawListHead(w *wire.Writer, name string, adena int32) int {
	w.WriteUint8(opcode.GameServerGMViewWarehouseWithdrawList)
	w.WriteString(name)
	w.WriteInt32(adena)
	return rowCount16(w)
}

// EncodeGMViewWarehouseItem writes one GMViewWarehouseWithdrawList row.
func EncodeGMViewWarehouseItem(w *wire.Writer, it *GMViewWarehouseItem) {
	w.WriteUint16(it.Category)
	w.WriteInt32(it.ObjectID)
	w.WriteInt32(it.ItemID)
	w.WriteInt32(it.Count)
	w.WriteUint16(it.SubCategory)
	w.WriteUint16(it.CustomType1)
	if it.Equipable {
		w.WriteInt32(it.BodyPart)
		w.WriteUint16(it.Enchant)
		w.WriteUint16(it.SoulshotCount)
		w.WriteUint16(it.SpiritshotCount)
		w.WriteInt32(it.Augmentation & 0x0000ffff)
		w.WriteInt32(it.Augmentation >> 16)
	}
	w.WriteInt32(0)
}

// DecodeGMViewWarehouseWithdrawList parses a GMViewWarehouseWithdrawList
// payload. equipable reports whether the item with a template id can be worn,
// which the packet does not say and which decides a row's length.
func DecodeGMViewWarehouseWithdrawList(payload []byte, equipable func(itemID int32) bool) (GMViewWarehouseWithdrawList, error) {
	r := newReader("GMViewWarehouseWithdrawList", opcode.GameServerGMViewWarehouseWithdrawList, payload)
	p := GMViewWarehouseWithdrawList{Name: r.ReadString(), Adena: r.ReadInt32()}
	p.Items = rows16(&r, gmViewWarehouseItemMinSize, func() GMViewWarehouseItem {
		it := GMViewWarehouseItem{
			Category: r.ReadUint16(), ObjectID: r.ReadInt32(), ItemID: r.ReadInt32(), Count: r.ReadInt32(),
			SubCategory: r.ReadUint16(), CustomType1: r.ReadUint16(),
		}
		if it.Equipable = equipable(it.ItemID); it.Equipable {
			it.BodyPart, it.Enchant = r.ReadInt32(), r.ReadUint16()
			it.SoulshotCount, it.SpiritshotCount = r.ReadUint16(), r.ReadUint16()
			it.Augmentation = r.augmentation()
		}
		r.fixed(0)
		return it
	})
	return decoded(&r, p)
}
