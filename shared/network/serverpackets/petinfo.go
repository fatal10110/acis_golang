package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// PetStatusUpdate refreshes the owner's status of a pet or servitor.
type PetStatusUpdate struct {
	SummonType      int32
	ObjectID        int32
	At              location.Location
	Title           string
	CurFed, MaxFed  int32
	CurHP, MaxHP    int32
	CurMP, MaxMP    int32
	Level           int32
	Exp             int64
	ExpForThisLevel int64
	ExpForNextLevel int64
}

// EncodePetStatusUpdate writes a PetStatusUpdate payload.
func EncodePetStatusUpdate(w *wire.Writer, p PetStatusUpdate) {
	w.WriteUint8(opcode.GameServerPetStatusUpdate)
	w.WriteInt32(p.SummonType)
	w.WriteInt32(p.ObjectID)
	writeLocation(w, p.At)
	w.WriteString(p.Title)
	w.WriteInt32(p.CurFed)
	w.WriteInt32(p.MaxFed)
	w.WriteInt32(p.CurHP)
	w.WriteInt32(p.MaxHP)
	w.WriteInt32(p.CurMP)
	w.WriteInt32(p.MaxMP)
	w.WriteInt32(p.Level)
	w.WriteInt64(p.Exp)
	w.WriteInt64(p.ExpForThisLevel)
	w.WriteInt64(p.ExpForNextLevel)
}

// DecodePetStatusUpdate parses a PetStatusUpdate payload.
func DecodePetStatusUpdate(payload []byte) (PetStatusUpdate, error) {
	r := newReader("PetStatusUpdate", opcode.GameServerPetStatusUpdate, payload)
	return decoded(&r, PetStatusUpdate{
		SummonType:      r.ReadInt32(),
		ObjectID:        r.ReadInt32(),
		At:              r.location(),
		Title:           r.ReadString(),
		CurFed:          r.ReadInt32(),
		MaxFed:          r.ReadInt32(),
		CurHP:           r.ReadInt32(),
		MaxHP:           r.ReadInt32(),
		CurMP:           r.ReadInt32(),
		MaxMP:           r.ReadInt32(),
		Level:           r.ReadInt32(),
		Exp:             r.ReadInt64(),
		ExpForThisLevel: r.ReadInt64(),
		ExpForNextLevel: r.ReadInt64(),
	})
}

// PetInfo is the pet or servitor window, sent only to its owner. The wire
// repeats RunSpd and WalkSpd four times, and PAtkSpd and MAtkSpd again near
// the end.
type PetInfo struct {
	SummonType int32
	ObjectID   int32
	// TemplateID is the summon's template id as the client knows it,
	// offset by 1000000.
	TemplateID       int32
	At               location.Location
	Heading          int32
	MAtkSpd, PAtkSpd int32
	RunSpd, WalkSpd  int32
	MoveMultiplier   float64
	AtkSpdMultiplier float64
	CollisionRadius  float64
	CollisionHeight  float64
	// Weapon and Armor are the item ids a pet wears in its right hand and
	// on its chest, 0 for none and for a servitor.
	Weapon, Armor   int32
	InCombat        bool
	AlikeDead       bool
	Name, Title     string
	PvpFlag         int32
	Karma           int32
	CurFed, MaxFed  int32
	CurHP, MaxHP    int32
	CurMP, MaxMP    int32
	SP              int32
	Level           int32
	Exp             int64
	ExpForThisLevel int64
	ExpForNextLevel int64
	TotalWeight     int32
	WeightLimit     int32
	PAtk, PDef      int32
	MAtk, MDef      int32
	Accuracy        int32
	EvasionRate     int32
	CriticalHit     int32
	MoveSpeed       int32
	AbnormalEffect  int32
	Mountable       bool
	// MoveType is the summon's move type id: 1 while it swims, else 0.
	MoveType          uint8
	Team              uint8
	SoulShotsPerHit   int32
	SpiritShotsPerHit int32
}

// The fixed values of PetInfo: a summon always has its owner online and was
// always summoned with the animation.
const (
	petOwnerPresent   = 1
	petSummonAnimated = 2
)

// petSpeedRepeats is how often PetInfo writes the run and walk speed pair.
const petSpeedRepeats = 4

// EncodePetInfo writes a PetInfo payload.
func EncodePetInfo(w *wire.Writer, p PetInfo) {
	w.WriteUint8(opcode.GameServerPetInfo)
	w.WriteInt32(p.SummonType)
	w.WriteInt32(p.ObjectID)
	w.WriteInt32(p.TemplateID)
	w.WriteInt32(0) // attackable: a summon never is

	writeLocation(w, p.At)
	w.WriteInt32(p.Heading)
	w.WriteInt32(0)
	w.WriteInt32(p.MAtkSpd)
	w.WriteInt32(p.PAtkSpd)
	for range petSpeedRepeats {
		w.WriteInt32(p.RunSpd)
		w.WriteInt32(p.WalkSpd)
	}
	w.WriteFloat64(p.MoveMultiplier)
	w.WriteFloat64(p.AtkSpdMultiplier)
	w.WriteFloat64(p.CollisionRadius)
	w.WriteFloat64(p.CollisionHeight)
	w.WriteInt32(p.Weapon)
	w.WriteInt32(p.Armor)
	w.WriteInt32(0)
	w.WriteUint8(petOwnerPresent)
	w.WriteUint8(1)
	writeByteFlag(w, p.InCombat)
	writeByteFlag(w, p.AlikeDead)
	w.WriteUint8(petSummonAnimated)
	w.WriteString(p.Name)
	w.WriteString(p.Title)
	w.WriteInt32(1)
	w.WriteInt32(p.PvpFlag)
	w.WriteInt32(p.Karma)
	w.WriteInt32(p.CurFed)
	w.WriteInt32(p.MaxFed)
	w.WriteInt32(p.CurHP)
	w.WriteInt32(p.MaxHP)
	w.WriteInt32(p.CurMP)
	w.WriteInt32(p.MaxMP)
	w.WriteInt32(p.SP)
	w.WriteInt32(p.Level)
	w.WriteInt64(p.Exp)
	w.WriteInt64(p.ExpForThisLevel)
	w.WriteInt64(p.ExpForNextLevel)
	w.WriteInt32(p.TotalWeight)
	w.WriteInt32(p.WeightLimit)
	w.WriteInt32(p.PAtk)
	w.WriteInt32(p.PDef)
	w.WriteInt32(p.MAtk)
	w.WriteInt32(p.MDef)
	w.WriteInt32(p.Accuracy)
	w.WriteInt32(p.EvasionRate)
	w.WriteInt32(p.CriticalHit)
	w.WriteInt32(p.MoveSpeed)
	w.WriteInt32(p.PAtkSpd)
	w.WriteInt32(p.MAtkSpd)

	w.WriteInt32(p.AbnormalEffect)
	w.WriteUint16(uint16(wire.BoolInt32(p.Mountable)))
	w.WriteUint8(p.MoveType)

	w.WriteUint16(0)
	w.WriteUint8(p.Team)
	w.WriteInt32(p.SoulShotsPerHit)
	w.WriteInt32(p.SpiritShotsPerHit)
}

// DecodePetInfo parses a PetInfo payload.
func DecodePetInfo(payload []byte) (PetInfo, error) {
	r := newReader("PetInfo", opcode.GameServerPetInfo, payload)
	p := PetInfo{SummonType: r.ReadInt32(), ObjectID: r.ReadInt32(), TemplateID: r.ReadInt32()}
	r.fixed(0)
	p.At = r.location()
	p.Heading = r.ReadInt32()
	r.fixed(0)
	p.MAtkSpd = r.ReadInt32()
	p.PAtkSpd = r.ReadInt32()
	p.RunSpd = r.ReadInt32()
	p.WalkSpd = r.ReadInt32()
	for range petSpeedRepeats - 1 {
		r.fixed(p.RunSpd)
		r.fixed(p.WalkSpd)
	}
	p.MoveMultiplier = r.ReadFloat64()
	p.AtkSpdMultiplier = r.ReadFloat64()
	p.CollisionRadius = r.ReadFloat64()
	p.CollisionHeight = r.ReadFloat64()
	p.Weapon = r.ReadInt32()
	p.Armor = r.ReadInt32()
	r.fixed(0)
	r.fixedByte(petOwnerPresent)
	r.fixedByte(1)
	p.InCombat = r.byteFlag()
	p.AlikeDead = r.byteFlag()
	r.fixedByte(petSummonAnimated)
	p.Name = r.ReadString()
	p.Title = r.ReadString()
	r.fixed(1)
	p.PvpFlag = r.ReadInt32()
	p.Karma = r.ReadInt32()
	p.CurFed = r.ReadInt32()
	p.MaxFed = r.ReadInt32()
	p.CurHP = r.ReadInt32()
	p.MaxHP = r.ReadInt32()
	p.CurMP = r.ReadInt32()
	p.MaxMP = r.ReadInt32()
	p.SP = r.ReadInt32()
	p.Level = r.ReadInt32()
	p.Exp = r.ReadInt64()
	p.ExpForThisLevel = r.ReadInt64()
	p.ExpForNextLevel = r.ReadInt64()
	p.TotalWeight = r.ReadInt32()
	p.WeightLimit = r.ReadInt32()
	p.PAtk = r.ReadInt32()
	p.PDef = r.ReadInt32()
	p.MAtk = r.ReadInt32()
	p.MDef = r.ReadInt32()
	p.Accuracy = r.ReadInt32()
	p.EvasionRate = r.ReadInt32()
	p.CriticalHit = r.ReadInt32()
	p.MoveSpeed = r.ReadInt32()
	r.fixed(p.PAtkSpd)
	r.fixed(p.MAtkSpd)

	p.AbnormalEffect = r.ReadInt32()
	mountable := r.ReadUint16()
	if mountable > 1 {
		r.fail("mountable flag holds %d, want 0 or 1", mountable)
	}
	p.Mountable = mountable == 1
	p.MoveType = r.ReadUint8()

	r.fixed16(0)
	p.Team = r.ReadUint8()
	p.SoulShotsPerHit = r.ReadInt32()
	p.SpiritShotsPerHit = r.ReadInt32()
	return decoded(&r, p)
}
