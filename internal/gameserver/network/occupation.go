package network

import (
	"context"

	"github.com/fatal10110/acis_golang/internal/gameserver/clan"
	"github.com/fatal10110/acis_golang/internal/gameserver/classchange"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// promoter returns what changes live's occupation and makes it a noble, for a
// class manager, a script or a GM alike. It reports each part of live's view to
// the live it is given as its sink; Emit turns the reports into their packets.
func (l *GameClientLink) promoter(live *livePlayer) classchange.Promoter {
	return classchange.Promoter{
		Skills:    l.skills,
		AutoLearn: l.playerConfig().AutoLearnSkills,
		Clans:     l.clanService(),
		LeaveClan: func(g clan.Graduation, apply func()) {
			l.leaveClan(live, g.Clan, g.Member, live.ConditionActor(), apply)
		},
		NextID:     l.nextObjectID,
		StoreNoble: func() { l.storeNoblesse(live.ObjectID()) },
		Log:        l.log,
	}
}

// showOccupationChange names live's change to an occupation of tier and
// refreshes live's row in its party's and its clan's windows.
func (l *GameClientLink) showOccupationChange(live *livePlayer, tier int) {
	msg := serverpackets.SystemMessageClassTransfer
	if tier == 3 {
		msg = serverpackets.SystemMessageThirdClassTransfer
	}
	live.SendFrame(serverpackets.FrameSystemMessage(msg))
	if l.parties != nil {
		if view, ok := l.parties.View(live.ObjectID()); ok {
			row := partyMemberRow(live)
			broadcastFrame(func() wire.Frame { return serverpackets.FramePartySmallWindowUpdate(row) }, func(send func(frameReceiver)) {
				for _, member := range view.Members {
					send(backlogReceiver{live: live, mate: member})
				}
			})
		}
	}
	if cl, ok := l.clanService().ClanOf(live.Character); ok {
		m, _ := cl.Member(live.ObjectID())
		row := liveMemberRow(live.Character, m)
		l.broadcastToClan(cl, 0, func() wire.Frame { return serverpackets.FramePledgeShowMemberListUpdate(row) })
	}
}

// storeNoblesse queues the write of objectID's noblesse, held as a GM's change
// of the status is, so the two land in order.
func (l *GameClientLink) storeNoblesse(objectID int32) {
	if l.roster == nil {
		return
	}
	saved := l.savedSince(objectID)
	l.holdRowWrite(objectID, "store noblesse", func(ctx context.Context, ownerID int32) error {
		if saved() {
			return nil
		}
		return l.roster.SaveNoble(ctx, ownerID, true)
	})
}
