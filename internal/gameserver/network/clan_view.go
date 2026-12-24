package network

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/clan"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/playerinfo"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// clanFields is live's clan as UserInfo and CharInfo show it: the one it is
// a member of, or, while the items it wears are checked on its way out, the
// one it is leaving (departure).
//
// body is live's state for the same packet, read before the call. A member
// already off its clan's roster whose own queue has yet to clear its clan
// state is out of it (offRoster): body is shown in no clan, and out reports
// so.
func (l *GameClientLink) clanFields(live *livePlayer, body *playerinfo.Body) (fields serverpackets.ClanFields, out bool) {
	if l == nil || l.clans == nil {
		return serverpackets.ClanFields{}, false
	}
	var (
		cl *clan.Clan
		m  clan.Member
	)
	if gone := live.leaving.Load(); gone != nil {
		cl, m = gone.cl, gone.m
	} else {
		var ok bool
		if cl, ok = l.clans.ClanOf(live.Character); !ok {
			if body.ClanID == 0 {
				return serverpackets.ClanFields{}, false
			}
			body.ClanID, body.Title = 0, ""
			body.PledgeClass = l.clans.PledgeClassOf(live.Character)
			return serverpackets.ClanFields{}, true
		}
		m, _ = cl.Member(live.ObjectID())
	}
	info := cl.Info()
	// A clan in no alliance shows no alliance crest, whatever its row
	// still holds.
	if info.AllyID == 0 {
		info.AllyCrestID = 0
	}
	return serverpackets.ClanFields{
		CrestID: info.CrestID, CrestLargeID: info.CrestLarge,
		AllyID: info.AllyID, AllyCrestID: info.AllyCrestID,
		Leader:     info.LeaderID == live.ObjectID(),
		Privileges: cl.PrivilegesAt(live.ObjectID(), m.PowerGrade),
		PledgeType: int32(m.PledgeType),
	}, false
}

// offRoster reports whether c still carries the id of a clan it is no longer
// a member of: its removal, run on another player's queue, has taken it off
// the roster and its own queue has yet to apply the leave. A member on its way
// out whose items are being checked is off the roster too, and is told apart
// by its departure.
func (l *GameClientLink) offRoster(c *player.Character) bool {
	if l.clans == nil || c.ClanID() == 0 {
		return false
	}
	_, ok := l.clans.ClanOf(c)
	return !ok
}

// liveMemberRow is a roster row read off live player c, the way a
// member-list update about a player is built.
func liveMemberRow(c *player.Character, m clan.Member) serverpackets.PledgeMemberListMember {
	return serverpackets.PledgeMemberListMember{
		Name: c.CharacterName(), Level: int32(c.Level()), ClassID: int32(c.ClassID()),
		Sex: int32(c.Sex()), Race: int32(c.Race), OnlineObjectID: c.ObjectID(),
		PledgeType: int32(m.PledgeType), HasSponsor: m.Sponsor != 0 || m.Apprentice != 0,
	}
}

// memberRow is m's roster row: an online member's values are read off its
// live character, an offline member's are the stored ones. self, when not
// nil, is a member still entering the world, not yet found there. A member
// whose connection dropped while it lingers in the world is listed offline
// with its live values.
func (l *GameClientLink) memberRow(m clan.Member, self ...*livePlayer) serverpackets.PledgeMemberListMember {
	if m.Online {
		for _, s := range self {
			if s != nil && s.ObjectID() == m.ObjectID {
				return liveMemberRow(s.Character, m)
			}
		}
		if live, ok := l.livePlayerByID(m.ObjectID); ok {
			row := liveMemberRow(live.Character, m)
			if live.clientDetached() {
				row.OnlineObjectID = 0
			}
			return row
		}
	}
	return serverpackets.PledgeMemberListMember{
		Name: m.Name, Level: int32(m.Level), ClassID: int32(m.ClassID),
		Sex: int32(m.Sex), Race: int32(m.Race), PledgeType: int32(m.PledgeType),
		HasSponsor: m.Sponsor != 0 || m.Apprentice != 0,
	}
}

// memberUpdateRow is the row a member-list update built from a roster
// entry carries: an offline member shows sex and race 0.
func (l *GameClientLink) memberUpdateRow(m clan.Member) serverpackets.PledgeMemberListMember {
	row := l.memberRow(m)
	if row.OnlineObjectID == 0 {
		row.Sex, row.Race = 0, 0
	}
	return row
}

// framePledgeMemberList builds cl's main-clan roster with its header; see
// memberRow for self.
func (l *GameClientLink) framePledgeMemberList(cl *clan.Clan, self ...*livePlayer) wire.Frame {
	return l.framePledgeUnitList(cl, clan.SubunitMain, self...)
}

// framePledgeUnitList builds the roster of cl's sub-unit pledgeType (the
// main clan for 0) with the clan's header, its members in roster table
// order; see memberRow for self.
func (l *GameClientLink) framePledgeUnitList(cl *clan.Clan, pledgeType int, self ...*livePlayer) wire.Frame {
	info := cl.Info()
	name := info.Name
	if pledgeType != clan.SubunitMain {
		unit, _ := cl.Subunit(pledgeType)
		name = unit.Name
	}
	members := cl.MembersInTableOrder()
	rows := make([]serverpackets.PledgeMemberListMember, 0, len(members))
	for _, m := range members {
		if m.PledgeType == pledgeType {
			rows = append(rows, l.memberRow(m, self...))
		}
	}
	return serverpackets.FramePledgeShowMemberListAll(serverpackets.PledgeMemberList{
		ClanID: info.ID, PledgeType: int32(pledgeType), PledgeName: name, LeaderName: cl.SubunitLeaderName(pledgeType),
		CrestID: info.CrestID, Level: int32(info.Level), CastleID: info.CastleID, ClanHallID: info.HallID,
		Rank: int32(info.Rank), Reputation: int32(info.Reputation), Dissolving: info.DissolvingExpiry > 0,
		AllyID: info.AllyID, AllyName: info.AllyName, AllyCrestID: info.AllyCrestID, AtWar: info.AtWar,
		Members: rows,
	})
}

// pledgeListFrames builds cl's rosters, the main clan's then each
// sub-unit's; see memberRow for self.
func (l *GameClientLink) pledgeListFrames(cl *clan.Clan, self ...*livePlayer) []wire.Frame {
	units := cl.Subunits()
	frames := make([]wire.Frame, 0, 1+len(units))
	frames = append(frames, l.framePledgeMemberList(cl, self...))
	for _, unit := range units {
		frames = append(frames, l.framePledgeUnitList(cl, unit.ID, self...))
	}
	return frames
}

// sendPledgeLists sends live cl's rosters, the main clan's then each
// sub-unit's.
func (l *GameClientLink) sendPledgeLists(live *livePlayer, cl *clan.Clan) {
	for _, frame := range l.pledgeListFrames(cl) {
		live.SendFrame(frame)
	}
}

// framePledgeShowInfoUpdate builds cl's header refresh.
func framePledgeShowInfoUpdate(cl *clan.Clan) wire.Frame {
	return framePledgeHeader(cl.Info())
}

// framePledgeHeader builds the header refresh of the clan info describes.
func framePledgeHeader(info clan.Info) wire.Frame {
	return serverpackets.FramePledgeShowInfoUpdate(serverpackets.PledgeHeader{
		ClanID: info.ID, CrestID: info.CrestID, Level: int32(info.Level),
		CastleID: info.CastleID, ClanHallID: info.HallID, Rank: int32(info.Rank),
		Reputation: int32(info.Reputation), Dissolving: info.DissolvingExpiry > 0,
		AllyID: info.AllyID, AllyName: info.AllyName, AllyCrestID: info.AllyCrestID, AtWar: info.AtWar,
	})
}

// onlineClanMembers returns cl's members in the world, except exceptID,
// leaving out a member whose connection dropped while it lingers there.
func (l *GameClientLink) onlineClanMembers(cl *clan.Clan, exceptID int32) []*livePlayer {
	return l.connectedPlayers(cl.OnlineMemberIDs(), exceptID)
}

// connectedPlayers returns those of ids, exceptID left out, in the world with
// their client.
func (l *GameClientLink) connectedPlayers(ids []int32, exceptID int32) []*livePlayer {
	var out []*livePlayer
	for _, id := range ids {
		if id == exceptID {
			continue
		}
		if live, ok := l.livePlayerByID(id); ok && !live.clientDetached() {
			out = append(out, live)
		}
	}
	return out
}

// clanMemberConnected reports whether the member objectID, listed online,
// is in the world with its client: false once its connection dropped while
// it lingers there.
func (l *GameClientLink) clanMemberConnected(objectID int32) bool {
	live, ok := l.livePlayerByID(objectID)
	return ok && !live.clientDetached()
}

// broadcastToClan sends each built packet, in order, to every member of cl
// in the world except exceptID (0 excepts nobody). Each packet is built
// once and every member gets its own copy.
func (l *GameClientLink) broadcastToClan(cl *clan.Clan, exceptID int32, builds ...func() wire.Frame) {
	recipients := l.onlineClanMembers(cl, exceptID)
	for _, build := range builds {
		broadcastFrame(build, func(send func(frameReceiver)) {
			for _, live := range recipients {
				send(live)
			}
		})
	}
}

// broadcastClanStatus refreshes every online member's clan window and
// status: the rosters cleared and resent, then UserInfo.
func (l *GameClientLink) broadcastClanStatus(cl *clan.Clan) {
	for _, live := range l.onlineClanMembers(cl, 0) {
		live.SendFrame(serverpackets.FramePledgeShowMemberListDeleteAll())
		l.sendPledgeLists(live, cl)
		live.SendFrame(serverpackets.FrameUserInfo(l.userInfoSnapshot(live)))
	}
}

// clanService is the link's clan service; a link built without one runs
// with no clan at all.
func (l *GameClientLink) clanService() *clan.Service {
	if l.clans == nil {
		return clan.NewService(nil, nil, nil, nil, clan.DefaultConfig(), nil, l.log)
	}
	return l.clans
}
