package dialog

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/clan"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
)

// ChamberlainStanding is how a castle chamberlain, or a wyvern manager
// running the chamberlain's dialog, answers a talker.
type ChamberlainStanding int

const (
	// StandingStranger is a talker of no clan, or of a clan not owning the
	// residence: every command opens the refusal page.
	StandingStranger ChamberlainStanding = iota
	// StandingUnderSiege is a clan member while the castle's siege runs:
	// every command opens the busy page.
	StandingUnderSiege
	// StandingMember is a member of the owning clan who does not lead it.
	StandingMember
	// StandingLord is the leader of the owning clan.
	StandingLord
)

// ChamberlainStanding is the talker's standing at the chamberlain dialog of
// an NPC of kind. A chamberlain answers only a clan member at an NPC of a
// castle as more than a stranger; a wyvern manager answers a member of the
// clan owning its residence. Both answer a clan member as under siege while
// their castle's siege runs: the wyvern manager forwards no chamberlain
// command then either (#5147).
func (r ResidenceTalk) ChamberlainStanding(kind npc.InstanceKind) ChamberlainStanding {
	switch {
	case r.ClanID == 0:
		return StandingStranger
	case kind == npc.KindCastleChamberlain && r.CastleID == 0:
		return StandingStranger
	case r.CastleID != 0 && r.SiegeInProgress:
		return StandingUnderSiege
	case !r.owns():
		return StandingStranger
	case r.ClanLeader:
		return StandingLord
	}
	return StandingMember
}

// ChamberlainRefusal is the page the chamberlain dialog of an NPC of kind
// answers a command with when the talker may not run it, "" when the talker
// may: the busy page while its castle's siege runs, the refusal page for a
// stranger or for a member not holding need.
func (r ResidenceTalk) ChamberlainRefusal(kind npc.InstanceKind, need clan.Privilege) string {
	const dir = "data/html/chamberlain/"
	switch r.ChamberlainStanding(kind) {
	case StandingUnderSiege:
		return dir + "busy.htm"
	case StandingStranger:
		return dir + "noprivs.htm"
	case StandingMember, StandingLord:
	}
	if need != clan.PrivNone && !r.Holds(need) {
		return dir + "noprivs.htm"
	}
	return ""
}

// chamberlainBypass answers a command at the chamberlain dialog of an NPC
// of kind: the busy page or the refusal page, alone, to a talker under
// siege or a stranger; the dialog's own commands for anyone else. ok is
// false for a command left to the merchant's.
func (s Speaker) chamberlainBypass(pages Pages, kind npc.InstanceKind, r ResidenceTalk, command string, reply BypassReply) (BypassReply, bool) {
	if page := r.ChamberlainRefusal(kind, clan.PrivNone); page != "" {
		reply.Outcome, reply.HTML = BypassPage, rawPage(pages, page)
		return reply, true
	}
	cmd := parseChamberlainCommand(command)
	if cmd == nil {
		return reply, false
	}
	reply.Outcome, reply.Chamberlain, reply.Standing = BypassChamberlain, cmd, r.ChamberlainStanding(kind)
	return reply, true
}
