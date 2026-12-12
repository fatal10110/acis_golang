package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// userInfoBonusSlots is the bonus-slot field every character reports: a
// character always holds a weapon, its class's fists when the right hand is
// empty, so the field never takes its no-weapon value.
const userInfoBonusSlots = 40

// UserInfo is a character's own status, sent to it on world entry and after
// any change to its visible state. The paperdoll arrays are in the wire's
// slot order.
type UserInfo struct {
	At       location.Location
	Heading  int32
	ObjectID int32
	Name     string
	Race     int32
	Sex      int32
	// VisibleClassID is the class the character looks like; ClassID is the
	// one it plays.
	VisibleClassID int32
	Level          int32
	Exp            int64

	STR, DEX, CON, INT, WIT, MEN int32

	MaxHP, CurHP               int32
	MaxMP, CurMP               int32
	SP                         int32
	CurrentWeight, WeightLimit int32

	PaperdollObjectIDs    [CharSelectPaperdollSlots]int32
	PaperdollTemplateIDs  [CharSelectPaperdollSlots]int32
	RightHandAugmentation int32
	LeftHandAugmentation  int32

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
	AllyID, AllyCrestID        int32
	// Relation combines the wireconst UserInfoRelation bits.
	Relation               int32
	MountType, OperateType uint8
	CanCrystallize         bool
	PKKills, PvPKills      int32
	CubicIDs               []int
	PartyRoom              bool
	AbnormalEffect         int32
	ClanPrivileges         int32
	RecommendationsLeft    uint16
	RecommendationsHave    uint16
	// MountNPCID is the mount's template id offset by 1000000, or 0.
	MountNPCID       int32
	InventoryLimit   uint16
	ClassID          int32
	MaxCP, CurCP     int32
	EnchantEffect    uint8
	Team             uint8
	ClanCrestLargeID int32
	Noble, Hero      bool
	Fishing          bool
	Bait             location.Location
	NameColor        int32
	Running          bool
	PledgeClass      int32
	PledgeType       int32
	TitleColor       int32
	// CursedWeaponStage is 0 without a cursed weapon.
	CursedWeaponStage int32
}

// EncodeUserInfo writes a UserInfo payload. CubicIDs must number at most
// math.MaxUint16.
func EncodeUserInfo(w *wire.Writer, p *UserInfo) {
	w.WriteUint8(opcode.GameServerUserInfo)
	writeLocation(w, p.At)
	w.WriteInt32(p.Heading)
	w.WriteInt32(p.ObjectID)
	w.WriteString(p.Name)
	w.WriteInt32(p.Race)
	w.WriteInt32(p.Sex)
	w.WriteInt32(p.VisibleClassID)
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
	w.WriteInt32(userInfoBonusSlots)
	for _, id := range p.PaperdollObjectIDs {
		w.WriteInt32(id)
	}
	for _, id := range p.PaperdollTemplateIDs {
		w.WriteInt32(id)
	}
	for range 14 {
		w.WriteUint16(0)
	}
	writeHandAugmentations(w, p.RightHandAugmentation, p.LeftHandAugmentation)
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
	w.WriteInt32(p.AllyCrestID)
	w.WriteInt32(p.Relation)
	w.WriteUint8(p.MountType)
	w.WriteUint8(p.OperateType)
	writeByteFlag(w, p.CanCrystallize)
	w.WriteInt32(p.PKKills)
	w.WriteInt32(p.PvPKills)
	writeCubicIDs(w, p.CubicIDs)
	writeByteFlag(w, p.PartyRoom)
	w.WriteInt32(p.AbnormalEffect)
	w.WriteUint8(0)
	w.WriteInt32(p.ClanPrivileges)
	w.WriteUint16(p.RecommendationsLeft)
	w.WriteUint16(p.RecommendationsHave)
	w.WriteInt32(p.MountNPCID)
	w.WriteUint16(p.InventoryLimit)
	w.WriteInt32(p.ClassID)
	w.WriteInt32(0)
	w.WriteInt32(p.MaxCP)
	w.WriteInt32(p.CurCP)
	w.WriteUint8(p.EnchantEffect)
	w.WriteUint8(p.Team)
	w.WriteInt32(p.ClanCrestLargeID)
	writeByteFlag(w, p.Noble)
	writeByteFlag(w, p.Hero)
	writeByteFlag(w, p.Fishing)
	writeLocation(w, p.Bait)
	w.WriteInt32(p.NameColor)
	writeByteFlag(w, p.Running)
	w.WriteInt32(p.PledgeClass)
	w.WriteInt32(p.PledgeType)
	w.WriteInt32(p.TitleColor)
	w.WriteInt32(p.CursedWeaponStage)
}

// DecodeUserInfo parses a UserInfo payload.
func DecodeUserInfo(payload []byte) (UserInfo, error) {
	r := newReader("UserInfo", opcode.GameServerUserInfo, payload)
	p := UserInfo{
		At: r.location(), Heading: r.ReadInt32(), ObjectID: r.ReadInt32(), Name: r.ReadString(),
		Race: r.ReadInt32(), Sex: r.ReadInt32(), VisibleClassID: r.ReadInt32(), Level: r.ReadInt32(), Exp: r.ReadInt64(),
		STR: r.ReadInt32(), DEX: r.ReadInt32(), CON: r.ReadInt32(), INT: r.ReadInt32(), WIT: r.ReadInt32(), MEN: r.ReadInt32(),
		MaxHP: r.ReadInt32(), CurHP: r.ReadInt32(), MaxMP: r.ReadInt32(), CurMP: r.ReadInt32(),
		SP: r.ReadInt32(), CurrentWeight: r.ReadInt32(), WeightLimit: r.ReadInt32(),
	}
	r.fixed(userInfoBonusSlots)
	p.PaperdollObjectIDs = r.paperdoll()
	p.PaperdollTemplateIDs = r.paperdoll()
	r.zeros16(14)
	p.RightHandAugmentation, p.LeftHandAugmentation = r.handAugmentations()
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
	p.ClanID, p.ClanCrestID = r.ReadInt32(), r.ReadInt32()
	p.AllyID, p.AllyCrestID = r.ReadInt32(), r.ReadInt32()
	p.Relation = r.ReadInt32()
	p.MountType, p.OperateType = r.ReadUint8(), r.ReadUint8()
	p.CanCrystallize = r.byteFlag()
	p.PKKills, p.PvPKills = r.ReadInt32(), r.ReadInt32()
	p.CubicIDs = r.cubicIDs()
	p.PartyRoom = r.byteFlag()
	p.AbnormalEffect = r.ReadInt32()
	r.fixedByte(0)
	p.ClanPrivileges = r.ReadInt32()
	p.RecommendationsLeft, p.RecommendationsHave = r.ReadUint16(), r.ReadUint16()
	p.MountNPCID = r.ReadInt32()
	p.InventoryLimit = r.ReadUint16()
	p.ClassID = r.ReadInt32()
	r.fixed(0)
	p.MaxCP, p.CurCP = r.ReadInt32(), r.ReadInt32()
	p.EnchantEffect, p.Team = r.ReadUint8(), r.ReadUint8()
	p.ClanCrestLargeID = r.ReadInt32()
	p.Noble, p.Hero, p.Fishing = r.byteFlag(), r.byteFlag(), r.byteFlag()
	p.Bait = r.location()
	p.NameColor = r.ReadInt32()
	p.Running = r.byteFlag()
	p.PledgeClass, p.PledgeType = r.ReadInt32(), r.ReadInt32()
	p.TitleColor, p.CursedWeaponStage = r.ReadInt32(), r.ReadInt32()
	return decoded(&r, p)
}
