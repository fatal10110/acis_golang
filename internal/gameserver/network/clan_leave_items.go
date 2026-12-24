package network

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/castle"
	"github.com/fatal10110/acis_golang/internal/gameserver/clan"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
	"github.com/fatal10110/acis_golang/shared/skill/conditions"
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
// cleared. as is live as a member of cl, so the check still sees it there: the
// castle's circlet and the rank items stay on and only an item already
// failing its conditions comes off.
func (l *GameClientLink) checkLeaverItems(live *livePlayer, cl *clan.Clan, as conditions.Actor) {
	if _, ok := l.leaverCastle(cl); ok {
		l.unequipRestrictedItemsAs(live, as)
	}
}

// departure is the clan a member is leaving and the roster entry it held
// there, which the roster no longer lists.
type departure struct {
	cl *clan.Clan
	m  clan.Member
}

// leaveClan takes live, a member in the world whose roster entry m is
// already gone, out of cl; it runs on live's queue and is the one sequence
// every way out of a clan goes through. What live may no longer wear comes off
// first, judged as, live still in cl (checkLeaverItems): its ConditionActor
// while the clan registry holds cl, ConditionActorIn for a dispersed one. What
// that check refreshes still shows live in cl: its clan fields, its relation
// (departure) and its alliance. apply then clears live's clan state, along with
// whatever else its way out takes. Last, live sees itself out: its open
// warehouse closed, cl's skills taken, its skill list, its status and its clan
// window closed. unequipAbsentLeaver is the counterpart for a member not in
// the world.
func (l *GameClientLink) leaveClan(live *livePlayer, cl *clan.Clan, m clan.Member, as conditions.Actor, apply func()) {
	sim.AssertOwner(live.Queue())
	live.leaving.Store(&departure{cl: cl, m: m})
	live.SetLeavingAlly(cl.AllyID())
	l.checkLeaverItems(live, cl, as)
	live.SetLeavingAlly(0)
	live.leaving.Store(nil)
	apply()
	// Leaving closes whatever warehouse live had open, its own included.
	live.storage.active = activeStore{}
	l.takeClanSkills(live, cl)
	live.SendFrame(serverpackets.FrameSkillList(skillListEntries(live.Character, l.skills)))
	l.broadcastCharacterInfo(live)
	live.SendFrame(serverpackets.FramePledgeShowMemberListDeleteAll())
}

// leaveThen posts leave, which takes member out of its clan (leaveClan), to
// member's queue and runs after behind it there: what after sends follows
// every frame of the leave, and no queue waits for another. after runs even
// when leave panics, and at once, on the calling queue, when member's queue
// takes no more tasks: member is leaving the world, its removal already
// stored, and its leave is dropped with it.
func leaveThen(member *livePlayer, leave, after func()) {
	if !postLive(member, func() {
		defer after()
		leave()
	}) {
		after()
	}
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
