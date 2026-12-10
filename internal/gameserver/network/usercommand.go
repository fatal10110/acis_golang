package network

import (
	"fmt"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	modelskill "github.com/fatal10110/acis_golang/internal/gameserver/model/skill"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/zone"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameserver/party"
	"github.com/fatal10110/acis_golang/internal/gameserver/unstuck"
)

// User command ids, as the client numbers the slash commands it resolves.
const (
	userCommandLoc               = 0
	userCommandEscape            = 52
	userCommandMount             = 61
	userCommandDismount          = 62
	userCommandTime              = 77
	userCommandPartyInfo         = 81
	userCommandAttackList        = 88
	userCommandUnderAttackList   = 89
	userCommandWarList           = 90
	userCommandChannelDelete     = 93
	userCommandChannelLeave      = 96
	userCommandChannelListUpdate = 97
	userCommandSiegeStatus       = 99
	userCommandClanPenalty       = 100
	userCommandOlympiadStat      = 109
)

// escapeSound is the voice line /unstuck plays before its long cast.
const escapeSound = "systemmsg_e.809"

// userCommands maps each user command id to its handler.
var userCommands = map[int32]func(l *GameClientLink, live *livePlayer, id int32){
	userCommandLoc:               (*GameClientLink).userCommandLoc,
	userCommandEscape:            (*GameClientLink).userCommandEscape,
	userCommandMount:             (*GameClientLink).userCommandMount,
	userCommandDismount:          (*GameClientLink).userCommandDismount,
	userCommandTime:              (*GameClientLink).userCommandTime,
	userCommandPartyInfo:         (*GameClientLink).userCommandPartyInfo,
	userCommandAttackList:        (*GameClientLink).userCommandClanWarsList,
	userCommandUnderAttackList:   (*GameClientLink).userCommandClanWarsList,
	userCommandWarList:           (*GameClientLink).userCommandClanWarsList,
	userCommandChannelDelete:     (*GameClientLink).userCommandChannelDelete,
	userCommandChannelLeave:      (*GameClientLink).userCommandChannelLeave,
	userCommandChannelListUpdate: (*GameClientLink).userCommandChannelListUpdate,
	userCommandSiegeStatus:       (*GameClientLink).userCommandSiegeStatus,
	userCommandClanPenalty:       (*GameClientLink).userCommandClanPenalty,
	userCommandOlympiadStat:      (*GameClientLink).userCommandOlympiadStat,
}

// requestUserCommand runs user command id for live.
//
// A command id no handler claims is ignored, as specified, and so are the
// commands' own silent branches documented below: a user command leaves no
// client action pending, so silence locks nothing.
func (l *GameClientLink) requestUserCommand(live *livePlayer, id int32) {
	if handle, ok := userCommands[id]; ok {
		handle(l, live, id)
	}
}

// userCommandLoc (/loc) tells live where it stands, in the message naming
// the region its restart point covers. With no restart point resolved
// nothing is said.
func (l *GameClientLink) userCommandLoc(live *livePlayer, _ int32) {
	if l.restarts == nil {
		return
	}
	at := live.CurrentLocation()
	point, ok := l.restarts.CalculatedPoint(at, live.ActiveClassRace(), live.Race)
	if !ok {
		return
	}
	live.SendFrame(serverpackets.FrameSystemMessageParams(point.LocName,
		serverpackets.NumberParam(int32(at.X)), serverpackets.NumberParam(int32(at.Y)), serverpackets.NumberParam(int32(at.Z))))
}

// userCommandEscape (/unstuck) casts the escape back to town live is granted,
// after the voice line and notice of the five-minute one, or tells it to
// petition when it is granted none. The cast's end recalls live to its nearest
// town.
func (l *GameClientLink) userCommandEscape(live *livePlayer, _ int32) {
	escape, allowed := unstuck.Decide(live.accessLevel(), unstuck.State{
		OlympiadMode:        live.OlympiadMode(),
		Observing:           live.ObserverMode(),
		FestivalParticipant: live.FestivalParticipant(),
		Jailed:              live.Jailed(),
		InBossZone:          live.zoneActor != nil && live.zoneActor.ZoneFlags().Has(zone.FlagBoss),
	})
	if !allowed {
		live.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageNoUnstuckPleaseSendPetition))
		return
	}
	if escape.Timed {
		live.SendFrame(serverpackets.FramePlaySound(escapeSound))
		live.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageStuckTransportInFiveMinutes))
	}
	def, ok := l.skills.Definition(escape.Skill)
	if !ok {
		return
	}
	l.castItemSkills(live, live.Inventory(), nil, []*modelskill.Definition{def}, false, false)
}

// userCommandMount (/mount) mounts live on its rideable pet, or takes it
// off its mount. Neither on a mount nor with a pet to ride, nothing
// happens.
func (l *GameClientLink) userCommandMount(live *livePlayer, _ int32) {
	l.mountPlayer(live)
}

// unsafeDismountHeight reports whether live hangs higher above the ground
// than its class may fall unhurt.
func (l *GameClientLink) unsafeDismountHeight(live *livePlayer) bool {
	if l.geo == nil {
		return false
	}
	at := live.CurrentLocation()
	safe := live.Template().SafeFallHeightFemale
	if live.Sex() == player.SexMale {
		safe = live.Template().SafeFallHeightMale
	}
	drop := at.Z - int(l.geo.Height(at.X, at.Y, at.Z))
	return max(drop, -drop) > safe
}

// userCommandDismount (/dismount) takes live off its mount at once, with
// none of /mount's checks. Off a mount nothing happens.
func (l *GameClientLink) userCommandDismount(live *livePlayer, _ int32) {
	if live.Mounted() {
		live.Character.Dismount()
	}
}

// userCommandTime (/time) tells live the in-game time, day or night.
func (l *GameClientLink) userCommandTime(live *livePlayer, _ int32) {
	if l.gameClock == nil {
		return
	}
	id := serverpackets.SystemMessageTimeS1S2InTheDay
	if l.gameClock.IsNight() {
		id = serverpackets.SystemMessageTimeS1S2InTheNight
	}
	live.SendFrame(serverpackets.FrameSystemMessageParams(id,
		serverpackets.NumberParam(int32(l.gameClock.Hour())), serverpackets.TextParam(fmt.Sprintf("%02d", l.gameClock.Minute()))))
}

// userCommandPartyInfo (/partyinfo) describes live's party: its loot rule,
// its leader and its size. Out of a party nothing is said.
func (l *GameClientLink) userCommandPartyInfo(live *livePlayer, _ int32) {
	view, ok := l.parties.View(live.ObjectID())
	if !ok {
		return
	}
	live.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessagePartyInformation))
	live.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageLooting(int32(view.Loot))))
	live.SendFrame(serverpackets.FrameSystemMessageString(serverpackets.SystemMessagePartyLeaderS1, view.Leader.CharacterName()))
	sendText(live, fmt.Sprintf("Members: %d/%d", len(view.Members), party.MaxMembers))
	live.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageFriendListFooter))
}

// userCommandChannelDelete (/channeldelete) disbands the command channel
// live leads. Anyone else is ignored.
func (l *GameClientLink) userCommandChannelDelete(live *livePlayer, _ int32) {
	l.changeParty(func() []party.Notice { return l.parties.DisbandChannel(live) })
}

// userCommandChannelLeave (/channelleave) takes the party live leads out of
// its command channel. Anyone else is ignored.
func (l *GameClientLink) userCommandChannelLeave(live *livePlayer, _ int32) {
	l.changeParty(func() []party.Notice { return l.parties.LeaveChannel(live) })
}

// userCommandChannelListUpdate (/channellistupdate) shows live the command
// channel its party is in. Out of one nothing is shown.
func (l *GameClientLink) userCommandChannelListUpdate(live *livePlayer, _ int32) {
	view, ok := l.parties.Channel(live.ObjectID())
	if !ok {
		return
	}
	parties := make([]serverpackets.ChannelParty, len(view.Parties))
	for i, p := range view.Parties {
		parties[i] = serverpackets.ChannelParty{LeaderName: p.Leader.CharacterName(), LeaderID: p.Leader.ObjectID(), Members: int32(p.Count)}
	}
	live.SendFrame(serverpackets.FrameExMultiPartyCommandChannelInfo(view.Leader.CharacterName(), int32(view.MembersCount), parties))
}
