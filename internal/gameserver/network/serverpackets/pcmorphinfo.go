package serverpackets

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/playerinfo"
	"github.com/fatal10110/acis_golang/shared/model/location"
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// polymorphTitle is the title a polymorphed character reads on itself.
const polymorphTitle = "Morphed"

// FramePcMorphInfo builds the NPCInfo other players get for a player shown
// in its NPC form: the NPC id, held items and body are the form's, the
// speeds, stance and visual effects the player's own. It always reads as attackable, names no name,
// title or clan, and shows no summon animation.
func FramePcMorphInfo(m playerinfo.Morph) wire.Frame {
	w := newWriter()
	layout.EncodeNPCInfo(w, &layout.NPCInfo{
		ObjectID:         m.ObjectID,
		TemplateID:       m.NPCID + 1000000,
		Attackable:       true,
		At:               location.Location{X: m.X, Y: m.Y, Z: m.Z},
		Heading:          int32(m.Heading),
		MAtkSpd:          int32(m.MAtkSpd),
		PAtkSpd:          int32(m.PAtkSpd),
		RunSpd:           int32(m.RunSpd),
		WalkSpd:          int32(m.WalkSpd),
		SwimRunSpd:       int32(m.SwimSpd),
		SwimWalkSpd:      int32(m.SwimSpd),
		MoveMultiplier:   float64(m.MoveMultiplier),
		AtkSpdMultiplier: float64(m.AtkSpdMultiplier),
		CollisionRadius:  m.CollisionRadius,
		CollisionHeight:  m.CollisionHeight,
		RightHand:        m.RightHand,
		LeftHand:         m.LeftHand,
		Running:          m.Running,
		InCombat:         m.InCombat,
		AlikeDead:        m.AlikeDead,
		AbnormalEffect:   int32(m.AbnormalEffect),
		MoveType:         uint8(m.MoveType),
	})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
