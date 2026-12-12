package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// NPCInfo is a visible NPC, and also a player shown in an NPC form.
type NPCInfo struct {
	ObjectID int32
	// TemplateID is the template id as the client knows it, offset by
	// 1000000.
	TemplateID int32
	Attackable bool
	At         location.Location
	Heading    int32

	MAtkSpd, PAtkSpd int32
	// RunSpd and WalkSpd are written three times: alone, and again as the
	// flying-mount and flying pairs.
	RunSpd, WalkSpd         int32
	SwimRunSpd, SwimWalkSpd int32

	MoveMultiplier, AtkSpdMultiplier float64
	// CollisionRadius and CollisionHeight are written twice.
	CollisionRadius, CollisionHeight float64

	RightHand, Chest, LeftHand   int32
	Running, InCombat, AlikeDead bool
	SummonAnimation              uint8
	Name, Title                  string
	Summon                       bool
	PvPFlag, Karma               int32
	AbnormalEffect               int32
	ClanID, ClanCrestID          int32
	AllyID, AllyCrestID          int32
	MoveType, Team               uint8
	EnchantEffect                int32
	Flying                       bool
}

// EncodeNPCInfo writes an NPCInfo payload.
func EncodeNPCInfo(w *wire.Writer, p *NPCInfo) {
	w.WriteUint8(opcode.GameServerNPCInfo)
	w.WriteInt32(p.ObjectID)
	w.WriteInt32(p.TemplateID)
	writeFlag(w, p.Attackable)
	writeLocation(w, p.At)
	w.WriteInt32(p.Heading)
	w.WriteInt32(0)
	w.WriteInt32(p.MAtkSpd)
	w.WriteInt32(p.PAtkSpd)
	w.WriteInt32(p.RunSpd)
	w.WriteInt32(p.WalkSpd)
	w.WriteInt32(p.SwimRunSpd)
	w.WriteInt32(p.SwimWalkSpd)
	w.WriteInt32(p.RunSpd)
	w.WriteInt32(p.WalkSpd)
	w.WriteInt32(p.RunSpd)
	w.WriteInt32(p.WalkSpd)
	w.WriteFloat64(p.MoveMultiplier)
	w.WriteFloat64(p.AtkSpdMultiplier)
	w.WriteFloat64(p.CollisionRadius)
	w.WriteFloat64(p.CollisionHeight)
	w.WriteInt32(p.RightHand)
	w.WriteInt32(p.Chest)
	w.WriteInt32(p.LeftHand)
	w.WriteUint8(1)
	writeByteFlag(w, p.Running)
	writeByteFlag(w, p.InCombat)
	writeByteFlag(w, p.AlikeDead)
	w.WriteUint8(p.SummonAnimation)
	w.WriteString(p.Name)
	w.WriteString(p.Title)
	writeFlag(w, p.Summon)
	w.WriteInt32(p.PvPFlag)
	w.WriteInt32(p.Karma)
	w.WriteInt32(p.AbnormalEffect)
	w.WriteInt32(p.ClanID)
	w.WriteInt32(p.ClanCrestID)
	w.WriteInt32(p.AllyID)
	w.WriteInt32(p.AllyCrestID)
	w.WriteUint8(p.MoveType)
	w.WriteUint8(p.Team)
	w.WriteFloat64(p.CollisionRadius)
	w.WriteFloat64(p.CollisionHeight)
	w.WriteInt32(p.EnchantEffect)
	writeFlag(w, p.Flying)
}

// DecodeNPCInfo parses an NPCInfo payload.
func DecodeNPCInfo(payload []byte) (NPCInfo, error) {
	r := newReader("NPCInfo", opcode.GameServerNPCInfo, payload)
	p := NPCInfo{ObjectID: r.ReadInt32(), TemplateID: r.ReadInt32(), Attackable: r.flag(), At: r.location(), Heading: r.ReadInt32()}
	r.fixed(0)
	p.MAtkSpd, p.PAtkSpd = r.ReadInt32(), r.ReadInt32()
	p.RunSpd, p.WalkSpd = r.ReadInt32(), r.ReadInt32()
	p.SwimRunSpd, p.SwimWalkSpd = r.ReadInt32(), r.ReadInt32()
	for range 2 {
		r.fixed(p.RunSpd)
		r.fixed(p.WalkSpd)
	}
	p.MoveMultiplier, p.AtkSpdMultiplier = r.ReadFloat64(), r.ReadFloat64()
	p.CollisionRadius, p.CollisionHeight = r.ReadFloat64(), r.ReadFloat64()
	p.RightHand, p.Chest, p.LeftHand = r.ReadInt32(), r.ReadInt32(), r.ReadInt32()
	r.fixedByte(1)
	p.Running, p.InCombat, p.AlikeDead = r.byteFlag(), r.byteFlag(), r.byteFlag()
	p.SummonAnimation = r.ReadUint8()
	p.Name, p.Title = r.ReadString(), r.ReadString()
	p.Summon = r.flag()
	p.PvPFlag, p.Karma = r.ReadInt32(), r.ReadInt32()
	p.AbnormalEffect = r.ReadInt32()
	p.ClanID, p.ClanCrestID = r.ReadInt32(), r.ReadInt32()
	p.AllyID, p.AllyCrestID = r.ReadInt32(), r.ReadInt32()
	p.MoveType, p.Team = r.ReadUint8(), r.ReadUint8()
	r.fixedFloat(p.CollisionRadius)
	r.fixedFloat(p.CollisionHeight)
	p.EnchantEffect = r.ReadInt32()
	p.Flying = r.flag()
	return decoded(&r, p)
}

// ServerObjectInfo is an NPC that does not move. CurHP and MaxHP are zero
// for a viewer it is not attackable by.
type ServerObjectInfo struct {
	ObjectID int32
	// TemplateID is the template id as the client knows it, offset by
	// 1000000.
	TemplateID int32
	Name       string
	Attackable bool
	At         location.Location
	Heading    int32

	CollisionRadius, CollisionHeight float64
	CurHP, MaxHP                     int32
}

// EncodeServerObjectInfo writes a ServerObjectInfo payload.
func EncodeServerObjectInfo(w *wire.Writer, p ServerObjectInfo) {
	w.WriteUint8(opcode.GameServerServerObjectInfo)
	w.WriteInt32(p.ObjectID)
	w.WriteInt32(p.TemplateID)
	w.WriteString(p.Name)
	writeFlag(w, p.Attackable)
	writeLocation(w, p.At)
	w.WriteInt32(p.Heading)
	w.WriteFloat64(1) // movement speed multiplier
	w.WriteFloat64(1) // attack speed multiplier
	w.WriteFloat64(p.CollisionRadius)
	w.WriteFloat64(p.CollisionHeight)
	w.WriteInt32(p.CurHP)
	w.WriteInt32(p.MaxHP)
	w.WriteInt32(1)
	w.WriteInt32(0)
}

// DecodeServerObjectInfo parses a ServerObjectInfo payload.
func DecodeServerObjectInfo(payload []byte) (ServerObjectInfo, error) {
	r := newReader("ServerObjectInfo", opcode.GameServerServerObjectInfo, payload)
	p := ServerObjectInfo{ObjectID: r.ReadInt32(), TemplateID: r.ReadInt32(), Name: r.ReadString(), Attackable: r.flag(), At: r.location(), Heading: r.ReadInt32()}
	r.fixedFloat(1)
	r.fixedFloat(1)
	p.CollisionRadius, p.CollisionHeight = r.ReadFloat64(), r.ReadFloat64()
	p.CurHP, p.MaxHP = r.ReadInt32(), r.ReadInt32()
	r.fixed(1)
	r.fixed(0)
	return decoded(&r, p)
}
