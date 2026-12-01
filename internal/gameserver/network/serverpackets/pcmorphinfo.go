package serverpackets

import (
	"github.com/fatal10110/acis_golang/internal/commons/wire"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/playerinfo"
)

// polymorphTitle is the title a polymorphed character reads on itself.
const polymorphTitle = "Morphed"

// FramePcMorphInfo builds the NPCInfo other players get for a player shown
// in its NPC form: the NPC id, held items and body are the form's, the
// speeds, stance and visual effects the player's own. It always reads as attackable, names no name,
// title or clan, and shows no summon animation.
func FramePcMorphInfo(m playerinfo.Morph) wire.Frame {
	w := newFrameWriter(OpcodeNPCInfo)
	runSpd, walkSpd, swimSpd := int32(m.RunSpd), int32(m.WalkSpd), int32(m.SwimSpd)
	w.WriteInt32(m.ObjectID)
	w.WriteInt32(m.NPCID + 1000000)
	w.WriteInt32(1)
	w.WriteInt32(int32(m.X))
	w.WriteInt32(int32(m.Y))
	w.WriteInt32(int32(m.Z))
	w.WriteInt32(int32(m.Heading))
	w.WriteInt32(0)
	w.WriteInt32(int32(m.MAtkSpd))
	w.WriteInt32(int32(m.PAtkSpd))
	w.WriteInt32(runSpd)
	w.WriteInt32(walkSpd)
	w.WriteInt32(swimSpd)
	w.WriteInt32(swimSpd)
	w.WriteInt32(runSpd)
	w.WriteInt32(walkSpd)
	w.WriteInt32(runSpd)
	w.WriteInt32(walkSpd)
	w.WriteFloat64(float64(m.MoveMultiplier))
	w.WriteFloat64(float64(m.AtkSpdMultiplier))
	w.WriteFloat64(m.CollisionRadius)
	w.WriteFloat64(m.CollisionHeight)
	w.WriteInt32(m.RightHand)
	w.WriteInt32(0)
	w.WriteInt32(m.LeftHand)
	w.WriteUint8(1)
	w.WriteUint8(boolUint8(m.Running))
	w.WriteUint8(boolUint8(m.InCombat))
	w.WriteUint8(boolUint8(m.AlikeDead))
	w.WriteUint8(0)
	w.WriteString("")
	w.WriteString("")
	w.WriteInt32(0)
	w.WriteInt32(0)
	w.WriteInt32(0)
	w.WriteInt32(int32(m.AbnormalEffect))
	w.WriteInt32(0)
	w.WriteInt32(0)
	w.WriteInt32(0)
	w.WriteInt32(0)
	w.WriteUint8(uint8(m.MoveType))
	w.WriteUint8(0)
	w.WriteFloat64(m.CollisionRadius)
	w.WriteFloat64(m.CollisionHeight)
	w.WriteInt32(0)
	w.WriteInt32(0)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
