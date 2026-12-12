package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// CharInfoPaperdollSlots is how many worn template ids a CharInfo carries.
const CharInfoPaperdollSlots = 12

// CharInfo is a visible player other than the viewer. The paperdoll array is
// in the wire's slot order.
type CharInfo struct {
	At           location.Location
	BoatObjectID int32
	ObjectID     int32
	Name         string
	Race         int32
	Sex          int32
	// VisibleClassID is the class the player looks like; ClassID is the one
	// it plays.
	VisibleClassID int32

	PaperdollTemplateIDs  [CharInfoPaperdollSlots]int32
	RightHandAugmentation int32
	LeftHandAugmentation  int32

	PvPFlag, Karma   int32
	MAtkSpd, PAtkSpd int32

	RunSpd, WalkSpd, SwimSpd int32
	// FlyRunSpd and FlyWalkSpd are zero on the ground.
	FlyRunSpd, FlyWalkSpd int32

	MoveMultiplier, AtkSpdMultiplier float64
	CollisionRadius, CollisionHeight float64

	HairStyle, HairColor, Face int32
	Title                      string
	ClanID, ClanCrestID        int32
	AllyID, AllyCrestID        int32

	Standing, Running, InCombat, AlikeDead bool
	// Hidden tells the viewer to draw the player invisible.
	Hidden                 bool
	MountType, OperateType uint8
	CubicIDs               []int
	PartyRoom              bool
	AbnormalEffect         int32
	RecommendationsLeft    uint8
	RecommendationsHave    uint16
	ClassID                int32
	MaxCP, CurCP           int32
	EnchantEffect          uint8
	Team                   uint8
	ClanCrestLargeID       int32
	Noble, Hero            bool
	Fishing                bool
	Bait                   location.Location
	NameColor              int32
	Heading                int32
	PledgeClass            int32
	PledgeType             int32
	TitleColor             int32
	// CursedWeaponStage is 0 without a cursed weapon.
	CursedWeaponStage int32
}

// EncodeCharInfo writes a CharInfo payload. CubicIDs must number at most
// math.MaxUint16.
func EncodeCharInfo(w *wire.Writer, p *CharInfo) {
	w.WriteUint8(opcode.GameServerCharInfo)
	writeLocation(w, p.At)
	w.WriteInt32(p.BoatObjectID)
	w.WriteInt32(p.ObjectID)
	w.WriteString(p.Name)
	w.WriteInt32(p.Race)
	w.WriteInt32(p.Sex)
	w.WriteInt32(p.VisibleClassID)
	for _, id := range p.PaperdollTemplateIDs {
		w.WriteInt32(id)
	}
	for range 4 {
		w.WriteUint16(0)
	}
	writeHandAugmentations(w, p.RightHandAugmentation, p.LeftHandAugmentation)
	w.WriteInt32(p.PvPFlag)
	w.WriteInt32(p.Karma)
	w.WriteInt32(p.MAtkSpd)
	w.WriteInt32(p.PAtkSpd)
	w.WriteInt32(p.PvPFlag)
	w.WriteInt32(p.Karma)
	w.WriteInt32(p.RunSpd)
	w.WriteInt32(p.WalkSpd)
	w.WriteInt32(p.SwimSpd)
	w.WriteInt32(p.SwimSpd)
	w.WriteInt32(p.RunSpd)
	w.WriteInt32(p.WalkSpd)
	w.WriteInt32(p.FlyRunSpd)
	w.WriteInt32(p.FlyWalkSpd)
	w.WriteFloat64(p.MoveMultiplier)
	w.WriteFloat64(p.AtkSpdMultiplier)
	w.WriteFloat64(p.CollisionRadius)
	w.WriteFloat64(p.CollisionHeight)
	w.WriteInt32(p.HairStyle)
	w.WriteInt32(p.HairColor)
	w.WriteInt32(p.Face)
	w.WriteString(p.Title)
	w.WriteInt32(p.ClanID)
	w.WriteInt32(p.ClanCrestID)
	w.WriteInt32(p.AllyID)
	w.WriteInt32(p.AllyCrestID)
	w.WriteInt32(0) // relation flags
	writeByteFlag(w, p.Standing)
	writeByteFlag(w, p.Running)
	writeByteFlag(w, p.InCombat)
	writeByteFlag(w, p.AlikeDead)
	writeByteFlag(w, p.Hidden)
	w.WriteUint8(p.MountType)
	w.WriteUint8(p.OperateType)
	writeCubicIDs(w, p.CubicIDs)
	writeByteFlag(w, p.PartyRoom)
	w.WriteInt32(p.AbnormalEffect)
	w.WriteUint8(p.RecommendationsLeft)
	w.WriteUint16(p.RecommendationsHave)
	w.WriteInt32(p.ClassID)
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
	w.WriteInt32(p.Heading)
	w.WriteInt32(p.PledgeClass)
	w.WriteInt32(p.PledgeType)
	w.WriteInt32(p.TitleColor)
	w.WriteInt32(p.CursedWeaponStage)
}

// DecodeCharInfo parses a CharInfo payload.
func DecodeCharInfo(payload []byte) (CharInfo, error) {
	r := newReader("CharInfo", opcode.GameServerCharInfo, payload)
	p := CharInfo{
		At: r.location(), BoatObjectID: r.ReadInt32(), ObjectID: r.ReadInt32(), Name: r.ReadString(),
		Race: r.ReadInt32(), Sex: r.ReadInt32(), VisibleClassID: r.ReadInt32(),
	}
	for i := range p.PaperdollTemplateIDs {
		p.PaperdollTemplateIDs[i] = r.ReadInt32()
	}
	r.zeros16(4)
	p.RightHandAugmentation, p.LeftHandAugmentation = r.handAugmentations()
	p.PvPFlag, p.Karma = r.ReadInt32(), r.ReadInt32()
	p.MAtkSpd, p.PAtkSpd = r.ReadInt32(), r.ReadInt32()
	r.fixed(p.PvPFlag)
	r.fixed(p.Karma)
	p.RunSpd, p.WalkSpd, p.SwimSpd = r.ReadInt32(), r.ReadInt32(), r.ReadInt32()
	r.fixed(p.SwimSpd)
	r.fixed(p.RunSpd)
	r.fixed(p.WalkSpd)
	p.FlyRunSpd, p.FlyWalkSpd = r.ReadInt32(), r.ReadInt32()
	p.MoveMultiplier, p.AtkSpdMultiplier = r.ReadFloat64(), r.ReadFloat64()
	p.CollisionRadius, p.CollisionHeight = r.ReadFloat64(), r.ReadFloat64()
	p.HairStyle, p.HairColor, p.Face = r.ReadInt32(), r.ReadInt32(), r.ReadInt32()
	p.Title = r.ReadString()
	p.ClanID, p.ClanCrestID = r.ReadInt32(), r.ReadInt32()
	p.AllyID, p.AllyCrestID = r.ReadInt32(), r.ReadInt32()
	r.fixed(0)
	p.Standing, p.Running, p.InCombat, p.AlikeDead = r.byteFlag(), r.byteFlag(), r.byteFlag(), r.byteFlag()
	p.Hidden = r.byteFlag()
	p.MountType, p.OperateType = r.ReadUint8(), r.ReadUint8()
	p.CubicIDs = r.cubicIDs()
	p.PartyRoom = r.byteFlag()
	p.AbnormalEffect = r.ReadInt32()
	p.RecommendationsLeft = r.ReadUint8()
	p.RecommendationsHave = r.ReadUint16()
	p.ClassID = r.ReadInt32()
	p.MaxCP, p.CurCP = r.ReadInt32(), r.ReadInt32()
	p.EnchantEffect, p.Team = r.ReadUint8(), r.ReadUint8()
	p.ClanCrestLargeID = r.ReadInt32()
	p.Noble, p.Hero, p.Fishing = r.byteFlag(), r.byteFlag(), r.byteFlag()
	p.Bait = r.location()
	p.NameColor, p.Heading = r.ReadInt32(), r.ReadInt32()
	p.PledgeClass, p.PledgeType = r.ReadInt32(), r.ReadInt32()
	p.TitleColor, p.CursedWeaponStage = r.ReadInt32(), r.ReadInt32()
	return decoded(&r, p)
}
