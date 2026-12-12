package network

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/castle"
	"github.com/fatal10110/acis_golang/internal/gameserver/clan"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// siegeVictoryMusic is the music a clan's members hear when it takes a
// castle.
const siegeVictoryMusic = "Siege_Victory"

// setCastleOwner gives c to cl, reporting false when cl already owns a
// castle, and tells of it (seizeCastle). A siege under way at the castle
// then turns to its new owner (siege.Siege.MidVictory). actor is the
// player whose queue the caller runs on.
func (l *GameClientLink) setCastleOwner(actor *livePlayer, c *castle.Castle, cl *clan.Clan) bool {
	told, ok := l.seizeCastle(actor, c, cl)
	if !ok {
		return false
	}
	told()
	l.castleMidVictory(c)
	return true
}

// seizeCastle gives c to cl, reporting false when cl already owns a castle,
// and returns the telling of it. The clan that held c loses it; its leader,
// riding a wyvern, is dismounted. cl's members in the world then see its
// clan header refreshed and hear the siege victory music, each on its own
// queue, behind what was posted there before. actor is the player whose
// queue the telling runs on; it gets them inline, ahead of what the caller
// sends it next. The engraving passes nil, since the engraver must hear the
// engraving notice it posted to its own queue first, and gives the castle
// under the siege's lock: the castle changes hands here, the telling waits
// for the returned call.
func (l *GameClientLink) seizeCastle(actor *livePlayer, c *castle.Castle, cl *clan.Clan) (told func(), ok bool) {
	former, ok := l.castles.SetOwner(c, cl)
	if !ok {
		return nil, false
	}
	return func() {
		if former != nil {
			if leader, online := l.livePlayerByID(former.LeaderID()); online {
				onMemberQueue(actor, leader, func() {
					if leader.MountType() == player.MountTypeWyvern {
						leader.Character.Dismount()
					}
				})
			}
		}
		l.broadcastToClanQueued(cl, actor,
			func() wire.Frame { return framePledgeShowInfoUpdate(cl) },
			func() wire.Frame {
				return serverpackets.FramePlaySoundAt(serverpackets.Sound{Type: wireconst.PlaySoundTypeMusic, File: siegeVictoryMusic})
			})
	}, true
}

// castleMidVictory turns a siege under way at c to the castle's owner
// (siege.Siege.MidVictory).
func (l *GameClientLink) castleMidVictory(c *castle.Castle) {
	if s, ok := l.castleSiege(int32(c.ID)); ok && s.InProgress() {
		s.MidVictory()
	}
}

// removeCastleOwner takes c from the clan owning it, reporting false when c
// has none. The castle's manor lists, both periods', are emptied. The
// clan's members in the world see its clan header refreshed and the clan
// leaves c's siege, where it was registered as the owner. The castle then
// stands ownerless (castleOwnerGone); unless a siege is under way there,
// the clan's members take off the items of c (checkCastleItems). actor is
// the player whose queue the caller runs on. An owner id naming no clan is
// cleared the same way, with no clan to tell.
func (l *GameClientLink) removeCastleOwner(actor *livePlayer, c *castle.Castle) bool {
	cl, ok := l.castles.RemoveOwner(c)
	if !ok {
		return false
	}
	l.castleManor.Reset(c.ID)
	if cl != nil {
		l.broadcastToClan(cl, 0, func() wire.Frame { return framePledgeShowInfoUpdate(cl) })
		if s, hasSiege := l.castleSiege(int32(c.ID)); hasSiege {
			s.DropOwner(cl.ID())
		}
	}
	if l.castleOwnerGone(c) || cl == nil {
		return true
	}
	l.checkCastleItems(actor, c, cl)
	return true
}

// releaseDestroyedCastle takes the castle cl, a clan just destroyed, still
// owns from it, as removeCastleOwner does with no clan left to tell: a
// clan owning a castle may not ask to dissolve, but one may take a castle
// while its dissolution is pending, and none is left owning it once the
// dissolution comes due. Parity exception (#5145): the castle does not keep
// the destroyed clan's id as its owner.
func (l *GameClientLink) releaseDestroyedCastle(cl *clan.Clan) {
	c, ok := l.leaverCastle(cl)
	if !ok || !l.castles.ReleaseOwner(c, cl.ID()) {
		return
	}
	l.castleManor.Reset(c.ID)
	l.castleOwnerGone(c)
}

// castleOwnerGone is c's turn to standing ownerless: the mercenary tickets
// on its grounds leave the world and the mercenaries its siege hired die,
// then a siege under way there turns to the castle having no owner
// (siege.Siege.MidVictory), which it reports.
func (l *GameClientLink) castleOwnerGone(c *castle.Castle) (inSiege bool) {
	l.decayDroppedTickets(c)
	l.killMercenaries(c)
	if s, ok := l.castleSiege(int32(c.ID)); ok && s.InProgress() {
		s.MidVictory()
		return true
	}
	return false
}

// checkCastleItems has each member of cl in the world take off what it may
// no longer wear, while an offline member's equipped circlet of c and
// Lord's Crown go back to its inventory. actor is the player whose queue
// the caller runs on, nil for none.
func (l *GameClientLink) checkCastleItems(actor *livePlayer, c *castle.Castle, cl *clan.Clan) {
	for _, m := range cl.Members() {
		if live, online := l.livePlayerByID(m.ObjectID); online {
			onMemberQueue(actor, live, func() { l.unequipRestrictedItems(live) })
			continue
		}
		l.castles.UnequipCirclets(c, m.ObjectID)
	}
}
