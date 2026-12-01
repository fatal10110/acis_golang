package network

import (
	"errors"

	"github.com/fatal10110/acis_golang/internal/commons/wire"
	"github.com/fatal10110/acis_golang/internal/gameserver/clan"
	skillhandler "github.com/fatal10110/acis_golang/internal/gameserver/handler/skill"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/zone"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameserver/siege"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
)

// buildHeadquartersSkillID is Build Headquarters, the skill a refusal to
// put up any siege headquarters names.
const buildHeadquartersSkillID = 247

// errSiegeFlagRefused ends a SIEGE_FLAG cast its headquarters check
// refused; the refusal is already told.
var errSiegeFlagRefused = errors.New("siege flag refused")

// headquartersCheck runs the siege headquarters check for live putting one
// up where it stands.
func (l *GameClientLink) headquartersCheck(live *livePlayer) siege.HeadquartersRefusal {
	x, y, z := live.Position()
	site := siege.HeadquartersSite{
		X: x, Y: y, Z: z,
		ClanID:               live.ClanID(),
		Leader:               live.IsClanLeader(),
		OnHeadquartersGround: live.zoneActor != nil && live.zoneActor.ZoneFlags().Has(zone.FlagHQ),
		NearHeadquarters:     func() bool { return l.headquartersNear(live) },
		HallAttacker: func() bool {
			s, ok := l.halls.ActiveSiegeAt(x, y, z)
			return ok && s.Registered(live.ClanID())
		},
	}
	if cl, ok := l.clanService().ClanOf(live.Character); ok {
		_, site.HasHeadquarters = cl.Headquarters()
	}
	return l.sieges.CheckHeadquarters(site)
}

// headquartersNear reports a siege headquarters within
// siege.HeadquartersRange of live.
func (l *GameClientLink) headquartersNear(live *livePlayer) bool {
	if l.world == nil {
		return false
	}
	near := false
	l.world.ForEachKnownInRadius(live, siege.HeadquartersRange, func(o world.Tracked) {
		if f, ok := o.(*npc.Folk); ok && f.SiegeFlag() {
			near = true
		}
	})
	return near
}

// headquartersRefusalFrame is the message telling why a headquarters may
// not be put up.
func headquartersRefusalFrame(r siege.HeadquartersRefusal) wire.Frame {
	switch r {
	case siege.HeadquartersNotLeader:
		return serverpackets.FrameSystemMessage(serverpackets.SystemMessageOnlyClanLeaderCanIssueCommands)
	case siege.HeadquartersAlreadyUp:
		return serverpackets.FrameSystemMessage(serverpackets.SystemMessageNotAnotherHeadquarters)
	case siege.HeadquartersNotHere:
		return serverpackets.FrameSystemMessage(serverpackets.SystemMessageNotSetUpBaseHere)
	case siege.HeadquartersTooClose:
		return serverpackets.FrameSystemMessage(serverpackets.SystemMessageHeadquartersTooClose)
	default:
		return serverpackets.FrameSystemMessageSkillName(serverpackets.SystemMessageS1CannotBeUsed, buildHeadquartersSkillID, 1)
	}
}

// siegeFlagAfterCanCast is the headquarters check a SIEGE_FLAG cast runs
// once its can-cast checks passed; a refusal answers the reason alone.
func (l *GameClientLink) siegeFlagAfterCanCast(live *livePlayer) func() error {
	return func() error {
		if r := l.headquartersCheck(live); r != siege.HeadquartersAllowed {
			live.SendFrame(headquartersRefusalFrame(r))
			return errSiegeFlagRefused
		}
		return nil
	}
}

// siegeFlagClan is the SIEGE_FLAG handler's landing check: for a player
// in the world, the headquarters check again, told to no one when it
// fails, then its clan.
func (l *GameClientLink) siegeFlagClan(caster skillhandler.Actor) (*clan.Clan, bool) {
	live, ok := l.livePlayerByID(caster.ObjectID())
	if !ok || l.headquartersCheck(live) != siege.HeadquartersAllowed {
		return nil, false
	}
	return l.clanService().ClanOf(live.Character)
}

// placeSiegeFlag puts up a siege headquarters of cl, an advanced one when
// advanced is set, at (x, y, z) facing heading.
func (l *GameClientLink) placeSiegeFlag(cl *clan.Clan, advanced bool, x, y, z, heading int) (skillhandler.SiegeFlag, bool) {
	npcs := l.npcSpawns.Load()
	if npcs == nil {
		l.log.Warn().Int32("clan_id", cl.ID()).Msg("siege flag: no npc population to place it in")
		return nil, false
	}
	flag, err := npcs.SpawnFixedFolk(npc.SiegeFlagTemplate(cl.Name(), advanced), x, y, z, heading)
	if err != nil {
		l.log.Error().Err(err).Int32("clan_id", cl.ID()).Msg("siege flag: cannot place it")
		return nil, false
	}
	return flag, true
}

// headquartersInSiege reports whether hq, the headquarters clanID holds,
// stands on the battlefield of a siege in progress it fights for
// (clanhall.Halls.HeadquartersInSiege).
func (l *GameClientLink) headquartersInSiege(clanID int32, hq clan.Headquarters, registered bool) bool {
	return l.halls.HeadquartersInSiege(l.sieges, clanID, hq, registered)
}

// warnHeadquartersAttacked tells the members of the clan the siege
// headquarters f stands for that their base is under attack.
func (l *GameClientLink) warnHeadquartersAttacked(f *npc.Folk) {
	cl, ok := f.HeadquartersClan()
	if !ok {
		return
	}
	l.broadcastToClanQueued(cl, nil, func() wire.Frame {
		return serverpackets.FrameSystemMessage(serverpackets.SystemMessageBaseUnderAttack)
	})
}
