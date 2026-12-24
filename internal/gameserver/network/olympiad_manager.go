package network

import (
	"context"
	"strconv"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameserver/olympiad"
)

// classRankingTimeout bounds the read of a class's ranking.
const classRankingTimeout = 5 * time.Second

// passesMultisell is the multisell list the Olympiad manager sells for
// Noblesse Gate Passes.
const passesMultisell = "102"

// olympiadNobleBypass runs an Olympiad manager's "OlympiadNoble <choice>"
// service for live; see dialog.BypassOlympiadNoble.
func (l *GameClientLink) olympiadNobleBypass(live *livePlayer, f *npc.Folk, choice int) {
	o := l.olympiad
	if o == nil {
		l.log.Debug().Int("choice", choice).Msg("bypass: olympiad manager without an Olympiad")
		return
	}
	pages := l.pages()
	id := live.ObjectID()
	switch choice {
	case 1:
		l.sendUnregisterResult(live, o.Unregister(id, live.IsNoble()))
	case 2:
		classed, nonClassed := o.WaitingList()
		page := speaker(f).OlympiadPage(pages, "noble_registered.htm",
			"%listClassed%", strconv.Itoa(classed), "%listNonClassed%", strconv.Itoa(nonClassed))
		l.sendFilePage(live, f.ObjectID(), pages.file, page, 0)
	case 3:
		page := speaker(f).OlympiadPage(pages, "noble_points1.htm", "%points%", strconv.Itoa(o.Points(id)))
		l.sendFilePage(live, f.ObjectID(), pages.file, page, 0)
	case 4, 5:
		kind := olympiad.NonClassed
		if choice == 5 {
			kind = olympiad.Classed
		}
		l.registerOlympiad(live, f, kind)
	case 6:
		page := "noble_nopoints2.htm"
		if o.Points(id) >= 50 || l.olympiadHero(live) {
			page = "noble_settle.htm"
		}
		l.sendFilePage(live, f.ObjectID(), pages.file, speaker(f).OlympiadPage(pages, page), 0)
	case 7:
		l.openMultisell(live, f, passesMultisell, false)
	case 10:
		// The claim is stored before the passes exist (Passes), so their row
		// can never land ahead of it. One that cannot be stored pays nothing
		// and stays open; like a claim paying nothing, it answers nothing.
		// The store runs off the queue (deferLookup); the passes are made
		// back on it.
		hero := l.olympiadHero(live)
		live.deferLookup(func(ctx context.Context) {
			ctx, cancel := context.WithTimeout(ctx, olympiad.TaskTimeout)
			passes, err := o.Passes(ctx, id, hero)
			cancel()
			if err != nil {
				l.log.Error().Err(err).Int32("object_id", id).Msg("olympiad: store the noblesse pass claim")
				return
			}
			if passes > 0 {
				onLive(live, func() { live.AddCreatedItem(olympiad.NoblesseGatePass, passes, l.nextObjectID) })
			}
		})
	}
}

// olympiadHero reports whether live counts as a hero at the Olympiad
// manager: a hero, or one elected who has not claimed the status yet.
func (l *GameClientLink) olympiadHero(live *livePlayer) bool {
	return live.IsHero() || (l.heroes != nil && l.heroes.IsInactive(live.ObjectID()))
}

// registerOlympiad asks for live's registration for matches of kind at
// Olympiad manager f and tells live the answer: a record without points
// gets f's page saying so, everything else a system message.
func (l *GameClientLink) registerOlympiad(live *livePlayer, f *npc.Folk, kind olympiad.GameType) {
	cursedWeapon := live.CursedWeaponID()
	result := l.olympiad.Register(olympiad.Applicant{
		ObjectID: live.ObjectID(), Name: live.CharacterName(), BaseClass: live.BaseClassID(), Noble: live.IsNoble(),
		SubclassActive: live.ClassIndex() != 0, CursedWeaponID: cursedWeapon, Overweight: live.Overweight(),
	}, kind)
	var msg int
	switch result {
	case olympiad.Registered:
		msg = serverpackets.SystemMessageRegisteredInNoClassGamesWaitingList
		if kind == olympiad.Classed {
			msg = serverpackets.SystemMessageRegisteredInClassifiedGamesWaitingList
		}
	case olympiad.RegisterNotInProgress:
		msg = serverpackets.SystemMessageOlympiadGameNotInProgress
	case olympiad.RegisterClosing:
		msg = serverpackets.SystemMessageGameRequestCannotBeMade
	case olympiad.RegisterNotNoble:
		msg = serverpackets.SystemMessageOnlyNoblessCanParticipateInOlympiad
	case olympiad.RegisterSubclass:
		msg = serverpackets.SystemMessageCantJoinOlympiadWithSubJob
	case olympiad.RegisterCursedWeapon:
		live.SendFrame(serverpackets.FrameSystemMessageItemName(serverpackets.SystemMessageCannotJoinOlympiadPossessingS1, cursedWeapon))
		return
	case olympiad.RegisterOverweight:
		msg = serverpackets.SystemMessageInventoryTooFullForOlympiad
	case olympiad.RegisterAlreadyNonClassed:
		msg = serverpackets.SystemMessageAlreadyOnAllClassesWaitingList
	case olympiad.RegisterAlreadyClassed:
		msg = serverpackets.SystemMessageAlreadyOnClassWaitingList
	case olympiad.RegisterInMatch:
		msg = serverpackets.SystemMessageAlreadyRegisteredInEventWaitingList
	case olympiad.RegisterNoPoints:
		pages := l.pages()
		l.sendFilePage(live, f.ObjectID(), pages.file, speaker(f).OlympiadPage(pages, "noble_nopoints1.htm"), 0)
		return
	}
	live.SendFrame(serverpackets.FrameSystemMessage(msg))
}

// sendUnregisterResult tells live the answer to its request to leave the
// Olympiad's waiting list; a player in a running match is told nothing.
func (l *GameClientLink) sendUnregisterResult(live *livePlayer, result olympiad.UnregisterResult) {
	var msg int
	switch result {
	case olympiad.Unregistered:
		msg = serverpackets.SystemMessageDeletedFromGameWaitingList
	case olympiad.UnregisterNotInProgress:
		msg = serverpackets.SystemMessageOlympiadGameNotInProgress
	case olympiad.UnregisterNotNoble:
		msg = serverpackets.SystemMessageNoblesseOnly
	case olympiad.UnregisterNotRegistered:
		msg = serverpackets.SystemMessageNotRegisteredInGameWaitingList
	case olympiad.UnregisterInMatch:
		return
	}
	live.SendFrame(serverpackets.FrameSystemMessage(msg))
}

// olympiadRegistered reports whether live waits for an Olympiad match or
// competes in one.
func (l *GameClientLink) olympiadRegistered(live *livePlayer) bool {
	return l.olympiad != nil && l.olympiad.IsRegisteredInComp(live.ObjectID())
}

// leaveOlympiadOnSubclass drops live's Olympiad registration as a village
// master's subclass command starts, with the answer an unregistration gets.
func (l *GameClientLink) leaveOlympiadOnSubclass(live *livePlayer) {
	if l.olympiadRegistered(live) {
		l.sendUnregisterResult(live, l.olympiad.Unregister(live.ObjectID(), live.IsNoble()))
	}
}

// setLiveBaseClass makes classID, played with tmpl, live's base class. A
// base class that moves takes live off the Olympiad waiting list it is on,
// with the answer an unregistration gets, and has its Olympiad record count
// for the new class (olympiad.ChangeClass, #5116).
func (l *GameClientLink) setLiveBaseClass(live *livePlayer, classID int, tmpl *player.Template) {
	moved := live.BaseClassID() != classID
	live.SetBaseClass(classID, tmpl)
	if moved && l.olympiad != nil && l.olympiad.ChangeClass(live.ObjectID(), classID) {
		l.sendUnregisterResult(live, olympiad.Unregistered)
	}
}

// dropOlympiadCompetitor records, as live leaves the world or is jailed,
// that it left the Olympiad match it competes in, and takes it off the
// Olympiad's waiting list.
func (l *GameClientLink) dropOlympiadCompetitor(live *livePlayer) {
	if l.olympiad != nil {
		l.olympiad.RemoveDisconnectedCompetitor(live.ObjectID(), live.OlympiadGameID())
	}
}

// showClassRanking opens Olympiad manager f's ranking of classID for live:
// the month's ten best of the class, read from the database off the queue
// (see deferLookup). A failed read is logged and shows the ranking empty.
func (l *GameClientLink) showClassRanking(live *livePlayer, f *npc.Folk, classID int) {
	if l.olympiad == nil {
		l.sendClassRanking(live, f, nil)
		return
	}
	o := l.olympiad
	live.deferLookup(func(ctx context.Context) {
		ctx, cancel := context.WithTimeout(ctx, classRankingTimeout)
		defer cancel()
		names, err := o.ClassLeaders(ctx, classID)
		if err != nil {
			l.log.Error().Err(err).Int("class_id", classID).Msg("olympiad class ranking")
			names = nil
		}
		onLive(live, func() { l.sendClassRanking(live, f, names) })
	})
}

// sendClassRanking sends live Olympiad manager f's ranking page naming names.
func (l *GameClientLink) sendClassRanking(live *livePlayer, f *npc.Folk, names []string) {
	pages := l.pages()
	page := speaker(f).OlympiadRankingPage(pages, names)
	l.sendFilePage(live, f.ObjectID(), pages.file, page, 0)
}
