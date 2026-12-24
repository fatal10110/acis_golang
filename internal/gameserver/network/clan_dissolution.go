package network

import (
	"slices"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/clan"
	invops "github.com/fatal10110/acis_golang/internal/gameserver/inventory"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// dissolveClan runs live's request to dissolve its clan. Granted, the clan
// is either marked for dissolution, which its members see in a refreshed
// clan header, or, with no delay configured, destroyed at once; either way
// the leader then loses a full death's experience.
func (l *GameClientLink) dissolveClan(live *livePlayer) {
	// A clan destroyed at once destroys its warehouse's items, so a
	// warehouse no one has used yet is read off the queue first.
	if cl, ok := l.clanService().ClanOf(live.Character); ok && !l.clanWarehouseReady(live, cl.ID(), func() { l.dissolveClan(live) }) {
		return
	}
	cl, result := l.clanService().RequestDissolve(live.Character, time.Now(), l.sieges)
	var msg int
	switch result {
	case clan.DissolveNotLeader:
		msg = serverpackets.SystemMessageNotAuthorizedToDoThat
	case clan.DissolveInAlliance:
		msg = serverpackets.SystemMessageCannotDisperseClansInAlly
	case clan.DissolveAtWar:
		msg = serverpackets.SystemMessageCannotDissolveWhileInWar
	case clan.DissolveOwnsResidence:
		msg = serverpackets.SystemMessageCannotDissolveOwningResidence
	case clan.DissolveSiegeRegistered:
		msg = serverpackets.SystemMessageCannotDissolveSiegeRegistered
	case clan.DissolveInSiege:
		msg = serverpackets.SystemMessageCannotDissolveWhileInSiege
	case clan.DissolveInProgress:
		msg = serverpackets.SystemMessageDissolutionInProgress
	case clan.DissolveScheduled:
		l.broadcastToClan(cl, 0, func() wire.Frame { return framePledgeShowInfoUpdate(cl) })
	case clan.DissolveNow:
		l.destroyClan(cl, live, false)
	}
	if msg != 0 {
		live.SendFrame(serverpackets.FrameSystemMessage(msg))
		return
	}
	live.Character.ApplyDeathPenalty()
}

// recoverClan runs live's request to call off its clan's dissolution; the
// members see the clan header refreshed.
func (l *GameClientLink) recoverClan(live *livePlayer) {
	cl, result := l.clanService().RecoverClan(live.Character)
	switch result {
	case clan.RecoverNotLeader:
		live.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageNotAuthorizedToDoThat))
	case clan.RecoverNothing:
		live.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageNoRequestsToDisperse))
	case clan.Recovered:
		l.broadcastToClan(cl, 0, func() wire.Frame { return framePledgeShowInfoUpdate(cl) })
	}
}

// DissolveDue destroys cl, whose scheduled dissolution came due, unless it
// was called off meanwhile. It runs on the clan dissolution queue.
func (l *GameClientLink) DissolveDue(cl *clan.Clan) {
	l.destroyClan(cl, nil, true)
}

// destroyClan destroys cl (clan.Service.Destroy; due as there): the clan
// leaves every siege it was registered on, its siege headquarters leaves the
// world and a castle it still owned stands ownerless (releaseDestroyedCastle);
// every member in the world is told the clan dispersed, then, when a
// siegable hall the clan owned is freed (clanhall.Halls.ForgetClan), sent the
// clan header without the hall, then leaves the clan as a member who
// withdrew does, its siege state cleared and its clan tab cleared, the leader losing its
// siege skills; the clan warehouse's items are destroyed. An offline
// member of a clan holding a castle has its circlets put back in its
// inventory (unequipAbsentLeaver). A member in the world is judged as still
// in the clan, which has already left the table (ConditionActorIn): it keeps
// its castle's circlet, and only a non-leader's Lord's Crown or a siegable
// hall's item comes off. The members leave one after another, so no leave's
// frames land among another's: first actor, the player whose queue the caller
// runs on, nil for none, inline; then each other member on its own queue,
// which hands on to the next (leaveThen).
func (l *GameClientLink) destroyClan(cl *clan.Clan, actor *livePlayer, due bool) {
	now := time.Now()
	out, ok := l.clanService().Destroy(cl, due, l.onlineCharacter, now)
	if !ok {
		return
	}
	l.sieges.Forget(cl.ID())
	// Parity exception (#5145): the headquarters and the castle do not
	// outlive the clan.
	cl.DropHeadquarters()
	l.releaseDestroyedCastle(cl)
	type leaver struct {
		live *livePlayer
		m    clan.Member
	}
	var leavers []leaver
	for _, m := range out.Members {
		live, ok := l.livePlayerByID(m.ObjectID)
		if !m.Online || !ok {
			l.unequipAbsentLeaver(cl, m)
			continue
		}
		leavers = append(leavers, leaver{live, m})
	}
	dispersed := func() wire.Frame {
		return serverpackets.FrameSystemMessage(serverpackets.SystemMessageClanHasDispersed)
	}
	tellLeavers := func(build func() wire.Frame) {
		broadcastFrame(build, func(send func(frameReceiver)) {
			for _, lv := range leavers {
				send(lv.live)
			}
		})
	}
	tellLeavers(dispersed)
	if l.halls.ForgetClan(cl) {
		info := cl.Info()
		info.AtWar = out.AtWar
		tellLeavers(func() wire.Frame { return framePledgeHeader(info) })
	}
	standing := player.ClanStanding{CastleID: cl.CastleID(), HallID: cl.HallID()}
	l.destroyClanWarehouse(cl.ID())
	leave := func(lv leaver) {
		leader := lv.m.ObjectID == out.LeaderID
		as := standing
		as.Leader = leader
		l.leaveClan(lv.live, cl, lv.m, lv.live.ConditionActorIn(as), func() {
			l.clanService().ApplyDispersed(lv.live.Character, lv.m, leader, now)
			if leader {
				l.takeSiegeSkills(lv.live)
			}
		})
	}
	var leaveNext func()
	leaveNext = func() {
		if len(leavers) == 0 {
			return
		}
		lv := leavers[0]
		leavers = leavers[1:]
		leaveThen(lv.live, func() { leave(lv) }, leaveNext)
	}
	// Deferred, so the others leave even when actor's own leave panics.
	defer leaveNext()
	if i := slices.IndexFunc(leavers, func(lv leaver) bool { return lv.live == actor }); i >= 0 {
		lv := leavers[i]
		leavers = slices.Delete(leavers, i, i+1)
		leave(lv)
	}
}

// destroyClanWarehouse destroys every item in the warehouse of the
// dissolved clan clanID, restoring it first when no member opened it, and
// deletes their rows; the warehouse is forgotten inside the same item
// operation, so a member's deposit or withdrawal waiting on that operation
// finds it gone (storeStillOpen).
func (l *GameClientLink) destroyClanWarehouse(clanID int32) {
	defer l.clanWarehouses.Forget(clanID)
	wh, err := l.clanWarehouse(clanID)
	if err != nil {
		l.log.Error().Err(err).Int32("clan_id", clanID).Msg("warehouse: restore dissolved clan warehouse")
		return
	}
	end := l.belongings.itemInstances.BeginOperation(clanID)
	defer end()
	var persist []invops.Persist
	for _, inst := range wh.Items() {
		objectID := inst.ObjectID
		if wh.DestroyAll(inst) != nil {
			persist = append(persist, invops.Delete(clanID, objectID))
		}
	}
	l.applyPersistActions(persist)
	l.clanWarehouses.Forget(clanID)
	end()
	wh.ReleasePersistence()
}
