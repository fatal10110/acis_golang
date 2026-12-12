package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/model/location"
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodePetInfo is the wire opcode for the owner-only pet/servitor spawn and
// refresh window.
const (
	OpcodePetInfo         = opcode.GameServerPetInfo
	OpcodePetStatusUpdate = opcode.GameServerPetStatusUpdate
)

// PetInfoSnapshot is everything PetInfo needs for one live pet or servitor,
// sent only to its owner (a non-owner observer gets SummonInfo instead,
// tracked separately). AtkSpdMultiplier is npcinfo.AttackSpeedMultiplier of
// PAtkSpd.
type PetInfoSnapshot struct {
	SummonType       int
	ObjectID         int32
	TemplateID       int
	X, Y, Z, Heading int
	MAtkSpd, PAtkSpd int
	RunSpd, WalkSpd  int
	MoveMultiplier   float64
	AtkSpdMultiplier float64
	CollisionRadius  float64
	CollisionHeight  float64
	InCombat         bool
	AlikeDead        bool
	Name, Title      string
	PvpFlag          int
	Karma            int
	CurFed, MaxFed   int
	CurHP, MaxHP     int
	CurMP, MaxMP     int
	SP               int
	Level            int
	Exp              int64
	ExpForThisLevel  int64
	ExpForNextLevel  int64
	TotalWeight      int
	WeightLimit      int
	PAtk, PDef       int
	MAtk, MDef       int
	Accuracy         int
	EvasionRate      int
	CriticalHit      int
	MoveSpeed        int
	AbnormalEffect   int
	Mountable        bool
	// MoveType is the summon's move type id: 1 while it swims, else 0.
	MoveType          int
	Team              int
	SoulShotsPerHit   int
	SpiritShotsPerHit int
	// Weapon and Armor are the item ids a pet wears in its right hand and on
	// its chest, 0 for none and for a servitor.
	Weapon, Armor int
}

// FramePetStatusUpdate builds the owner-only status refresh for a pet or
// servitor after its HP changes.
func FramePetStatusUpdate(s PetInfoSnapshot) wire.Frame {
	w := newWriter()
	layout.EncodePetStatusUpdate(w, layout.PetStatusUpdate{
		SummonType:      int32(s.SummonType),
		ObjectID:        s.ObjectID,
		At:              location.Location{X: s.X, Y: s.Y, Z: s.Z},
		Title:           s.Title,
		CurFed:          int32(s.CurFed),
		MaxFed:          int32(s.MaxFed),
		CurHP:           int32(s.CurHP),
		MaxHP:           int32(s.MaxHP),
		CurMP:           int32(s.CurMP),
		MaxMP:           int32(s.MaxMP),
		Level:           int32(s.Level),
		Exp:             s.Exp,
		ExpForThisLevel: s.ExpForThisLevel,
		ExpForNextLevel: s.ExpForNextLevel,
	})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FramePetInfo builds a PetInfo packet for s, sent to a pet/servitor's owner
// when it spawns or its owner-visible state needs a full refresh.
func FramePetInfo(s PetInfoSnapshot) wire.Frame {
	w := newWriter()
	layout.EncodePetInfo(w, layout.PetInfo{
		SummonType:        int32(s.SummonType),
		ObjectID:          s.ObjectID,
		TemplateID:        int32(s.TemplateID + 1000000),
		At:                location.Location{X: s.X, Y: s.Y, Z: s.Z},
		Heading:           int32(s.Heading),
		MAtkSpd:           int32(s.MAtkSpd),
		PAtkSpd:           int32(s.PAtkSpd),
		RunSpd:            int32(s.RunSpd),
		WalkSpd:           int32(s.WalkSpd),
		MoveMultiplier:    s.MoveMultiplier,
		AtkSpdMultiplier:  s.AtkSpdMultiplier,
		CollisionRadius:   s.CollisionRadius,
		CollisionHeight:   s.CollisionHeight,
		Weapon:            int32(s.Weapon),
		Armor:             int32(s.Armor),
		InCombat:          s.InCombat,
		AlikeDead:         s.AlikeDead,
		Name:              s.Name,
		Title:             s.Title,
		PvpFlag:           int32(s.PvpFlag),
		Karma:             int32(s.Karma),
		CurFed:            int32(s.CurFed),
		MaxFed:            int32(s.MaxFed),
		CurHP:             int32(s.CurHP),
		MaxHP:             int32(s.MaxHP),
		CurMP:             int32(s.CurMP),
		MaxMP:             int32(s.MaxMP),
		SP:                int32(s.SP),
		Level:             int32(s.Level),
		Exp:               s.Exp,
		ExpForThisLevel:   s.ExpForThisLevel,
		ExpForNextLevel:   s.ExpForNextLevel,
		TotalWeight:       int32(s.TotalWeight),
		WeightLimit:       int32(s.WeightLimit),
		PAtk:              int32(s.PAtk),
		PDef:              int32(s.PDef),
		MAtk:              int32(s.MAtk),
		MDef:              int32(s.MDef),
		Accuracy:          int32(s.Accuracy),
		EvasionRate:       int32(s.EvasionRate),
		CriticalHit:       int32(s.CriticalHit),
		MoveSpeed:         int32(s.MoveSpeed),
		AbnormalEffect:    int32(s.AbnormalEffect),
		Mountable:         s.Mountable,
		MoveType:          uint8(s.MoveType),
		Team:              uint8(s.Team),
		SoulShotsPerHit:   int32(s.SoulShotsPerHit),
		SpiritShotsPerHit: int32(s.SpiritShotsPerHit),
	})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
