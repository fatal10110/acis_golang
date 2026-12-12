package serverpackets

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npcinfo"
	"github.com/fatal10110/acis_golang/shared/model/location"
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeNPCInfo is the wire opcode for a visible NPC entering sight.
const OpcodeNPCInfo = opcode.GameServerNPCInfo

// OpcodeServerObjectInfo is the wire opcode for a stationary NPC update.
const OpcodeServerObjectInfo = opcode.GameServerServerObjectInfo

// NPCInfoSnapshot is everything NPCInfo needs for one visible NPC.
type NPCInfoSnapshot = npcinfo.Snapshot

// FrameNPCInfo builds the NPC info packet sent when a live NPC enters a
// player's visible region.
func FrameNPCInfo(s NPCInfoSnapshot) wire.Frame {
	w := newWriter()
	layout.EncodeNPCInfo(w, &layout.NPCInfo{
		ObjectID:         s.ObjectID,
		TemplateID:       int32(s.TemplateID + 1000000),
		Attackable:       s.Attackable,
		At:               location.Location{X: s.X, Y: s.Y, Z: s.Z},
		Heading:          int32(s.Heading),
		MAtkSpd:          int32(s.MAtkSpd),
		PAtkSpd:          int32(s.PAtkSpd),
		RunSpd:           int32(s.RunSpd),
		WalkSpd:          int32(s.WalkSpd),
		SwimRunSpd:       int32(s.RunSpd),
		SwimWalkSpd:      int32(s.WalkSpd),
		MoveMultiplier:   s.MoveMultiplier,
		AtkSpdMultiplier: s.AtkSpdMultiplier,
		CollisionRadius:  s.CollisionRadius,
		CollisionHeight:  s.CollisionHeight,
		RightHand:        int32(s.RightHand),
		Chest:            int32(s.Chest),
		LeftHand:         int32(s.LeftHand),
		Running:          s.Running,
		InCombat:         s.InCombat,
		AlikeDead:        s.AlikeDead,
		SummonAnimation:  uint8(s.SummonAnimation),
		Name:             s.Name,
		Title:            s.Title,
		Summon:           s.Summon,
		PvPFlag:          int32(s.PvpFlag),
		Karma:            int32(s.Karma),
		AbnormalEffect:   int32(s.AbnormalEffect),
		ClanID:           int32(s.ClanID),
		ClanCrestID:      int32(s.ClanCrest),
		AllyID:           int32(s.AllyID),
		AllyCrestID:      int32(s.AllyCrest),
		MoveType:         uint8(s.MoveType),
		Team:             uint8(s.Team),
		EnchantEffect:    int32(s.EnchantEffect),
		Flying:           s.Flying,
	})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameServerObjectInfo builds the stationary-NPC update packet. The HP
// pair is shown only to a viewer the NPC is attackable by; any other sees 0.
func FrameServerObjectInfo(s NPCInfoSnapshot) wire.Frame {
	p := layout.ServerObjectInfo{
		ObjectID:        s.ObjectID,
		TemplateID:      int32(s.TemplateID + 1000000),
		Name:            s.Name,
		Attackable:      s.Attackable,
		At:              location.Location{X: s.X, Y: s.Y, Z: s.Z},
		Heading:         int32(s.Heading),
		CollisionRadius: s.CollisionRadius,
		CollisionHeight: s.CollisionHeight,
	}
	if s.Attackable {
		p.CurHP, p.MaxHP = int32(s.CurrentHP), int32(s.MaxHP)
	}
	w := newWriter()
	layout.EncodeServerObjectInfo(w, p)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
