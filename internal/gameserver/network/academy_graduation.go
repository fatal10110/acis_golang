package network

import (
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/clan"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// graduateFromAcademy graduates live from its clan's academy as it takes
// classID, when classID is a second occupation and live joined the
// academy; it runs on live's queue, before the occupation changes. The
// clan earns the graduation's reputation, shown to every member live
// included; every member hears of the graduation; live is told its
// membership ended and that it withdrew; the rest see its row deleted and
// its withdrawal; live leaves the clan, with no join penalty, and picks up
// the Academy Circlet.
func (l *GameClientLink) graduateFromAcademy(live *livePlayer, classID int) {
	g, ok := l.clanService().Graduate(live.Character, classID, time.Now())
	if !ok {
		return
	}
	cl, name, points := g.Clan, live.CharacterName(), g.Points
	// The members are told from this queue, ahead of what leaving and the
	// occupation change show them of live. A score that crossed 0 posted
	// skill changes to their queues: these notices, and all live broadcasts
	// after them, follow those there (clanBacklog).
	members := l.onlineClanMembers(cl, 0)
	tellMembers := func(send func(frameReceiver)) {
		for _, member := range members {
			send(backlogReceiver{live: live, mate: member})
		}
	}
	broadcastFrame(func() wire.Frame {
		return serverpackets.FrameSystemMessageStringNumber(serverpackets.SystemMessageClanMemberGraduatedFromAcademy, name, int32(points))
	}, func(send func(frameReceiver)) {
		send(live)
		tellMembers(send)
	})
	live.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageAcademyMembershipTerminated))
	live.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageYouHaveWithdrawnFromClan))
	broadcastFrame(func() wire.Frame { return serverpackets.FramePledgeShowMemberListDelete(name) }, tellMembers)
	broadcastFrame(func() wire.Frame {
		return serverpackets.FrameSystemMessageString(serverpackets.SystemMessageS1HasWithdrawnFromTheClan, name)
	}, tellMembers)
	l.leaveClan(live, cl, g.Member, live.ConditionActor(), func() { l.clanService().ApplyGraduated(live.Character, g.Member) })
	clan.GiveGraduateCirclet(live.Character, l.nextObjectID)
}
