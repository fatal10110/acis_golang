package network

import (
	"errors"

	"github.com/fatal10110/acis_golang/internal/commons/wire"
	"github.com/fatal10110/acis_golang/internal/gameserver/clan"
	skillhandler "github.com/fatal10110/acis_golang/internal/gameserver/handler/skill"
	skilltarget "github.com/fatal10110/acis_golang/internal/gameserver/handler/target"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	modelskill "github.com/fatal10110/acis_golang/internal/gameserver/model/skill"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/zone"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameserver/siege"
)

// errTakeCastleRefused ends a TAKE_CASTLE cast its castle check refused;
// the refusal is already told.
var errTakeCastleRefused = errors.New("take castle refused")

// siegeCastRefusalFrame is the message telling why a siege rule refused a
// cast of def.
func siegeCastRefusalFrame(r siege.CastRefusal, def modelskill.Definition) wire.Frame {
	switch r {
	case siege.CastInvalidTarget:
		return serverpackets.FrameSystemMessage(serverpackets.SystemMessageInvalidTarget)
	case siege.CastTooFar:
		return serverpackets.FrameSystemMessage(serverpackets.SystemMessageDistTooFarCastingStopped)
	default:
		return serverpackets.FrameSystemMessageSkillName(serverpackets.SystemMessageS1CannotBeUsed, int32(def.ID), int32(def.Level))
	}
}

// takeCastleSiege runs the castle check (siege.Engine.CheckEngrave) of the
// TAKE_CASTLE skill def live casts on target, telling live a refusal, and
// returns the siege of the castle the cast would take. When announce is
// set, a check that passes tells the owner and the defenders the opponents
// started engraving.
func (l *GameClientLink) takeCastleSiege(live *livePlayer, target *npc.Folk, def modelskill.Definition, announce bool) (*siege.Siege, bool) {
	x, y, z := live.Position()
	site := siege.EngraveSite{
		X: x, Y: y, Z: z,
		ClanID:           live.ClanID(),
		OnArtifactGround: live.zoneActor != nil && live.zoneActor.ZoneFlags().Has(zone.FlagCastOnArtifact),
	}
	if target != nil && target.HolyThing() {
		site.Artifact, site.ArtifactNpcID = true, target.NpcID()
		site.ArtifactX, site.ArtifactY, site.ArtifactZ = target.Position()
	}
	s, r := l.sieges.CheckEngrave(site)
	if r != siege.CastAllowed {
		live.SendFrame(siegeCastRefusalFrame(r, def))
		return nil, false
	}
	if announce {
		s.Tell(siege.Message{ID: siege.MsgOpponentStartedEngraving}, siege.SideDefender)
	}
	return s, true
}

// takeCastleAfterCanCast is the castle check a TAKE_CASTLE cast on target
// runs once its can-cast checks passed, the opponents told it started; a
// refusal answers the reason alone.
func (l *GameClientLink) takeCastleAfterCanCast(live *livePlayer, def modelskill.Definition, target skilltarget.Actor) func() error {
	return func() error {
		artifact, _ := target.(*npc.Folk)
		if _, ok := l.takeCastleSiege(live, artifact, def, true); !ok {
			return errTakeCastleRefused
		}
		return nil
	}
}

// takeCastleLanding is the TAKE_CASTLE handler's landing check: for a clan
// leader in the world, the castle check again, telling it a refusal, then
// its clan.
func (l *GameClientLink) takeCastleLanding(caster, target skillhandler.Actor, def modelskill.Definition) (*siege.Siege, *clan.Clan, bool) {
	live, ok := l.livePlayerByID(caster.ObjectID())
	if !ok || !live.IsClanLeader() {
		return nil, nil, false
	}
	artifact, _ := target.(*npc.Folk)
	s, ok := l.takeCastleSiege(live, artifact, def, false)
	if !ok {
		return nil, nil, false
	}
	cl, member := l.clanService().ClanOf(live.Character)
	if !member {
		return nil, nil, false
	}
	return s, cl, true
}
