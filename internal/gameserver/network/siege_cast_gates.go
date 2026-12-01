package network

import (
	"errors"

	skillhandler "github.com/fatal10110/acis_golang/internal/gameserver/handler/skill"
	skilltarget "github.com/fatal10110/acis_golang/internal/gameserver/handler/target"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/door"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/door/doorhit"
	modelskill "github.com/fatal10110/acis_golang/internal/gameserver/model/skill"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameserver/siege"
)

// errSiegeCastRefused ends a cast a siege rule refused once its can-cast
// checks passed; the refusal is already told.
var errSiegeCastRefused = errors.New("siege cast refused")

// siegeCastAfterCanCast is the siege or summon-friend rule a player's cast
// of def runs once its can-cast checks passed, nil for a skill type no such
// rule covers; target resolves the cast's final target. A refusal answers
// the reason alone, before the cast pays anything.
func (l *GameClientLink) siegeCastAfterCanCast(live *livePlayer, def modelskill.Definition, target func() skilltarget.Actor) func() error {
	switch def.SkillType {
	case modelskill.SkillTypeResurrect:
		return func() error {
			if msg := l.siegeResurrectRefusal(live); msg != 0 {
				live.SendFrame(serverpackets.FrameSystemMessage(msg))
				return errSiegeCastRefused
			}
			return nil
		}
	case modelskill.SkillTypeSummonFriend:
		// SUMMON_PARTY has no such gate: its refusals come from the
		// handler, once the cast paid.
		return func() error {
			r := skillhandler.SummonFriendCastRefusal(live.Character, target())
			if !r.Refused() {
				return nil
			}
			sendSummonRefusal(sendFrameTo, live, r)
			return errSiegeCastRefused
		}
	case modelskill.SkillTypeStriderSiegeAssault:
		return func() error {
			if _, ok := l.siegeAssaultDoor(live, target(), def); !ok {
				return errSiegeCastRefused
			}
			return nil
		}
	}
	return nil
}

// siegeResurrectRefusal is the system message refusing live a resurrection
// cast while it stands on the battlefield of a siege in progress
// (siege.Engine.CheckResurrect), 0 when the cast may go on. An attacker's
// base camp is its clan's headquarters standing on a siege in progress
// (headquartersInSiege).
func (l *GameClientLink) siegeResurrectRefusal(live *livePlayer) int {
	x, y, z := live.Position()
	cl, inClan := l.clanService().ClanOf(live.Character)
	site := siege.ResurrectSite{
		X: x, Y: y, Z: z,
		ClanID: live.ClanID(),
		InClan: inClan,
		BaseCamp: func() bool {
			hq, held := cl.Headquarters()
			return held && l.headquartersInSiege(cl.ID(), hq, false)
		},
	}
	switch l.sieges.CheckResurrect(site) {
	case siege.ResurrectDuringSiege:
		return serverpackets.SystemMessageCannotBeResurrectedDuringSiege
	case siege.ResurrectTowerDestroyed:
		return serverpackets.SystemMessageTowerDestroyedNoResurrection
	case siege.ResurrectNoBaseCamp:
		return serverpackets.SystemMessageNoResurrectionWithoutBaseCamp
	}
	return 0
}

// siegeAssaultDoor runs the siege check (siege.Engine.CheckAssault) of the
// STRIDER_SIEGE_ASSAULT skill def live casts on target, telling live a
// refusal, and returns the door it strikes.
func (l *GameClientLink) siegeAssaultDoor(live *livePlayer, target skilltarget.Actor, def modelskill.Definition) (*door.Object, bool) {
	var d *door.Object
	switch t := target.(type) {
	case *door.Object:
		d = t
	case doorhit.Target:
		d = t.Object
	}
	x, y, z := live.Position()
	r := l.sieges.CheckAssault(siege.AssaultSite{
		X: x, Y: y, Z: z,
		ClanID: live.ClanID(),
		Riding: live.Riding(),
		Door:   d != nil,
	})
	if r != siege.CastAllowed {
		live.SendFrame(siegeCastRefusalFrame(r, def))
		return nil, false
	}
	return d, true
}

// siegeAssaultCheck is the STRIDER_SIEGE_ASSAULT handler's landing check:
// the cast-time check again, for a caster still in the world.
func (l *GameClientLink) siegeAssaultCheck(caster, target skillhandler.Actor, def modelskill.Definition) (*door.Object, bool) {
	live, ok := l.livePlayerByID(caster.ObjectID())
	if !ok {
		return nil, false
	}
	t, _ := target.(skilltarget.Actor)
	return l.siegeAssaultDoor(live, t, def)
}
