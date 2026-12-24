package network

import (
	"strconv"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/event"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/zone"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameserver/punish"
)

// Pages a player is shown entering and leaving jail.
const (
	jailInPage  = "data/html/jail_in.htm"
	jailOutPage = "data/html/jail_out.htm"
)

// Sounds of a chat ban starting and ending.
const (
	chatBanStartSound = "systemmsg_e.346"
	chatBanEndSound   = "systemmsg_e.345"
)

var _ punish.Player = (*livePlayer)(nil)

// PunishmentTerm is the running timer of the punishment p serves; p's queue
// owns it.
func (p *livePlayer) PunishmentTerm() *punish.Term { return &p.punishTerm }

// InJail reports whether p stands in a jail.
func (p *livePlayer) InJail() bool {
	return p.zoneActor != nil && p.zoneActor.ZoneFlags().Has(zone.FlagJail)
}

// emitPunishmentEvent handles the steps of a chat ban or a jail term
// (punish.Service), which come in the order p's client gets them.
func (p *livePlayer) emitPunishmentEvent(ev event.Event) bool {
	l, live := p.link, p
	switch e := ev.(type) {
	case event.ChatBanStarted:
		live.SendFrame(serverpackets.FrameEtcStatusUpdate(etcStatus(live.Character)))
		if e.Minutes > 0 {
			sendText(live, "Chatting has been suspended for "+strconv.Itoa(int(e.Minutes))+" minute(s).")
		} else {
			sendText(live, "Chatting has been suspended.")
		}
		live.SendFrame(serverpackets.FramePlaySound(chatBanStartSound))
	case event.ChatBanLifted:
		live.SendFrame(serverpackets.FrameEtcStatusUpdate(etcStatus(live.Character)))
		sendText(live, "Chatting is now available.")
		live.SendFrame(serverpackets.FramePlaySound(chatBanEndSound))
	case event.JailTermStarted:
		sendText(live, "You are jailed for "+strconv.Itoa(int(e.Minutes))+" minutes.")
	case event.JailEntered:
		l.sendPunishmentPage(live, jailInPage)
	case event.JailLeft:
		l.sendPunishmentPage(live, jailOutPage)
	case event.PunishmentResumed:
		sendText(live, "You are still "+e.Punishment+" for "+strconv.Itoa(int(e.MinutesLeft))+" minutes.")
	case event.ObservationInterrupted:
		l.endObservationInPlace(live)
	case event.JailMoveRequested:
		l.punishTeleportLivePlayer(live, e.Dest, e.Radius, func() bool { return punish.MoveDue(live, e.Release) })
	default:
		return false
	}
	return true
}

// sendPunishmentPage opens the page file for live.
func (l *GameClientLink) sendPunishmentPage(live *livePlayer, file string) {
	l.sendValidatedFile(live, 0, file, l.rawPage(file), 0)
}
