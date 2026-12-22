package network

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/castle"
	"github.com/fatal10110/acis_golang/internal/gameserver/clan"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
)

// leaverCastle returns the castle cl owns, whose items a member leaving cl
// is checked for, reporting false when cl owns none: a clan without a
// castle checks nothing, so a leaver keeps its rank and clan hall items on.
func (l *GameClientLink) leaverCastle(cl *clan.Clan) (*castle.Castle, bool) {
	id := cl.CastleID()
	if id <= 0 {
		return nil, false
	}
	return l.castles.Get(int(id))
}

// checkLeaverItems has live, leaving cl, take off what it may no longer wear
// when cl owns a castle; it runs on live's queue, before live's clan state is
// cleared. The check therefore still sees live in cl, so the castle's circlet
// and the rank items stay on and only an item already failing its conditions
// comes off.
func (l *GameClientLink) checkLeaverItems(live *livePlayer, cl *clan.Clan) {
	if _, ok := l.leaverCastle(cl); ok {
		l.unequipRestrictedItems(live)
	}
}

// leaveCheck says whether a member leaving its clan in the world is first
// checked for what it may no longer wear.
type leaveCheck bool

const (
	checkWorn leaveCheck = true
	// keepWorn is for a clan that has already left the table: a check against
	// it would wrongly take the castle's circlet off.
	keepWorn leaveCheck = false
)

// leaveClan takes live, a member in the world, out of cl; it runs on live's
// queue and is the one sequence every way out of a clan goes through. With
// checkWorn, what live may no longer wear comes off first, while it is still
// in cl (checkLeaverItems). apply then clears live's clan state, along with
// whatever else its way out takes. Last, live sees itself out: its open
// warehouse closed, cl's skills taken, its skill list, its status and its
// clan window closed. unequipAbsentLeaver is the counterpart for a member not
// in the world.
func (l *GameClientLink) leaveClan(live *livePlayer, cl *clan.Clan, check leaveCheck, apply func()) {
	sim.AssertOwner(live.Queue())
	if check == checkWorn {
		l.checkLeaverItems(live, cl)
	}
	apply()
	// Leaving closes whatever warehouse live had open, its own included.
	live.storage.active = activeStore{}
	l.takeClanSkills(live, cl)
	live.SendFrame(serverpackets.FrameSkillList(skillListEntries(live.Character, l.skills)))
	l.broadcastCharacterInfo(live)
	live.SendFrame(serverpackets.FramePledgeShowMemberListDeleteAll())
}

// unequipAbsentLeaver moves the equipped circlet of cl's castle and the
// Lord's Crown of m, a member leaving cl out of the world, back to its
// inventory, on its persistence lane behind its removal row. A clan without a
// castle moves nothing. A member whose selection already loaded what it wears
// keeps it, and takes the leave as it enters the world. So does one still
// listed online but out of the world on its way out: its last inventory save,
// already queued, stored it worn, and the leave was handed to it
// (clan.Service.Leave) unless its removal row was written while it was still
// in the world.
func (l *GameClientLink) unequipAbsentLeaver(cl *clan.Clan, m clan.Member) {
	if m.Online || m.Entering {
		return
	}
	if c, ok := l.leaverCastle(cl); ok {
		l.castles.UnequipCirclets(c, m.ObjectID)
	}
}
