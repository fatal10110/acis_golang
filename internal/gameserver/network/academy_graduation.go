package network

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/event"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// showGraduation tells live and its clan of its graduation from the clan's
// academy: every member hears of the graduation; live is told its membership
// ended and that it withdrew; the rest see its row deleted and its withdrawal.
//
// The members are told from live's queue, ahead of what leaving and the
// occupation change show them of live. A score that crossed 0 posted skill
// changes to their queues: these notices, and all live broadcasts after them,
// follow those there (clanBacklog).
func (l *GameClientLink) showGraduation(live *livePlayer, e event.AcademyGraduated) {
	name := live.CharacterName()
	members := l.connectedPlayers(e.MemberIDs, 0)
	tellMembers := func(send func(frameReceiver)) {
		for _, member := range members {
			send(backlogReceiver{live: live, mate: member})
		}
	}
	broadcastFrame(func() wire.Frame {
		return serverpackets.FrameSystemMessageStringNumber(serverpackets.SystemMessageClanMemberGraduatedFromAcademy, name, int32(e.Points))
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
}
