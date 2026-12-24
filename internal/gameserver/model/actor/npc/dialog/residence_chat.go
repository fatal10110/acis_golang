package dialog

import (
	"strconv"
	"strings"

	"github.com/fatal10110/acis_golang/internal/gameserver/clan"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/sevensigns"
)

// ResidenceTalk is what the chat window of an NPC serving a castle or a
// clan hall reads: that residence, its owner and its siege, and the
// talker's place in the clan it belongs to.
type ResidenceTalk struct {
	// CastleID is the castle the NPC serves and HallID the clan hall; both
	// are 0 for an NPC serving neither. Siegable marks a siegable hall, and
	// HallName names the hall, CastleName the castle.
	CastleID, HallID int
	Siegable         bool
	HallName         string
	CastleName       string
	// OwnerID is the clan owning the residence, 0 for none. OwnerName names
	// it, and OwnerLeader its leader, empty when the clan has none.
	OwnerID     int32
	OwnerName   string
	OwnerLeader string
	// SiegeInProgress is set while the castle's siege, or the siegable
	// hall's, is under way; BattlefieldActive while the castle's
	// battlefield is.
	SiegeInProgress   bool
	BattlefieldActive bool
	// LifeTowers is the number of the castle's life control towers still
	// standing.
	LifeTowers int
	// ClanID is the talker's clan, 0 for none; ClanLeader is set when the
	// talker leads it.
	ClanID     int32
	ClanLeader bool
	// HasPrivilege asks whether the talker holds a privilege in its clan.
	// It reads the clan each time it is called, so that a gate judges the
	// right as it stands at the moment of the action; nil for a talker of
	// no clan.
	HasPrivilege func(clan.Privilege) bool
	// StrifeOwner is the cabal owning the Seal of Strife, and
	// SealValidation is set during the seal validation period.
	StrifeOwner    sevensigns.Cabal
	SealValidation bool
	// Flying is set while the talker flies a wyvern.
	Flying bool
}

// owns reports whether the talker's clan owns the residence.
func (r ResidenceTalk) owns() bool { return r.ClanID != 0 && r.ClanID == r.OwnerID }

// Holds reports whether the talker holds privilege p in its clan now.
func (r ResidenceTalk) Holds(p clan.Privilege) bool {
	return r.HasPrivilege != nil && r.HasPrivilege(p)
}

// castleTalk is how a castle NPC answers the talker: as a stranger, while
// its castle's siege runs, or as a member of the clan owning it.
type castleTalk int

const (
	talkStranger castleTalk = iota
	talkUnderSiege
	talkOwner
)

// castleTalkCond is the talker's standing at a castle NPC. Only a clan
// member at an NPC of a castle is answered as more than a stranger: while
// busy reports a siege, as under siege; as the owner when its clan owns the
// castle and, when need is not PrivNone, holds that privilege.
func (r ResidenceTalk) castleTalkCond(busy bool, need clan.Privilege) castleTalk {
	if r.CastleID == 0 || r.ClanID == 0 {
		return talkStranger
	}
	if busy {
		return talkUnderSiege
	}
	if r.owns() && (need == clan.PrivNone || r.Holds(need)) {
		return talkOwner
	}
	return talkStranger
}

// residenceChat resolves the first chat page of an NPC serving a castle or
// a clan hall; ok is false for any other type.
func (s Speaker) residenceChat(pages Pages, kind npc.InstanceKind, rules ChatRules, state ChatState) (page string, outcome ChatOutcome, ok bool) {
	switch kind {
	case npc.KindCastleBlacksmith, npc.KindCastleChamberlain, npc.KindCastleDoorman, npc.KindCastleGatekeeper, npc.KindCastleMagician, npc.KindCastleWarehouseKeeper,
		npc.KindClanHallDoorman, npc.KindClanHallManagerNpc, npc.KindDoorman, npc.KindManorManagerNpc, npc.KindMercenaryManagerNpc, npc.KindWyvernManagerNpc:
	default:
		return "", ChatShown, false
	}
	if kind == npc.KindDoorman {
		return s.page(pages, "data/html/doormen/"+strconv.Itoa(s.npcID())+".htm"), ChatShown, true
	}
	r := state.Residence()
	switch kind {
	case npc.KindCastleBlacksmith:
		page, outcome = s.blacksmithChat(pages, rules, r)
	case npc.KindCastleChamberlain:
		page, outcome = s.castlePage(pages, r.castleTalkCond(r.SiegeInProgress, clan.PrivNone), "data/html/chamberlain/", "no.htm", "busy.htm", "chamberlain.htm"), ChatShownReleased
	case npc.KindCastleDoorman:
		page, outcome = s.castleDoormanChat(pages, r), ChatShown
	case npc.KindCastleGatekeeper:
		page, outcome = s.massGatekeeperChat(pages, r)
	case npc.KindCastleMagician:
		page, outcome = s.castlePage(pages, r.castleTalkCond(r.BattlefieldActive, clan.PrivNone), "data/html/castlemagician/", "magician-no.htm", "magician-busy.htm", "magician.htm"), ChatShownReleased
	case npc.KindCastleWarehouseKeeper:
		page = s.castlePage(pages, r.castleTalkCond(r.SiegeInProgress, clan.PrivNone), "data/html/castlewarehouse/", "castlewarehouse-no.htm", "castlewarehouse-busy.htm", "castlewarehouse.htm")
		page, outcome = strings.ReplaceAll(page, "%npcname%", s.inst.Name()), ChatShownReleased
	case npc.KindClanHallDoorman:
		page, outcome = s.hallDoormanChat(pages, r)
	case npc.KindClanHallManagerNpc:
		file := "chamberlain-no.htm"
		if r.HallID != 0 && r.owns() {
			file = "chamberlain.htm"
		}
		page, outcome = s.page(pages, "data/html/clanHallManager/"+file), ChatShownReleased
	case npc.KindManorManagerNpc:
		page, outcome = s.manorManagerChat(pages, rules, r), ChatShown
	case npc.KindMercenaryManagerNpc:
		page, outcome = s.mercenaryManagerChat(pages, r), ChatPageOnly
	case npc.KindWyvernManagerNpc:
		page, outcome = s.wyvernManagerChat(pages, rules, r), ChatShown
	}
	return page, outcome, true
}

// castlePage is the page of dir a castle NPC opens for a talker of
// standing cond: stranger, underSiege or owner.
func (s Speaker) castlePage(pages Pages, cond castleTalk, dir, stranger, underSiege, owner string) string {
	file := stranger
	switch cond {
	case talkUnderSiege:
		file = underSiege
	case talkOwner:
		file = owner
	case talkStranger:
	}
	return s.page(pages, dir+file)
}

// blacksmithChat is a castle blacksmith's chat window, sent alone: the
// generic page while the manor is off; otherwise castleblacksmith.htm for a
// member of the owning clan allowed to run the manor, the busy page while
// the siege runs, and the refusal page for anyone else. A blacksmith of no
// castle opens nothing.
func (s Speaker) blacksmithChat(pages Pages, rules ChatRules, r ResidenceTalk) (string, ChatOutcome) {
	if !rules.AllowManor {
		return strings.ReplaceAll(s.page(pages, "data/html/npcdefault.htm"), "%npcname%", s.inst.Name()), ChatPageOnly
	}
	if r.CastleID == 0 {
		return "", ChatSilent
	}
	page := s.castlePage(pages, r.castleTalkCond(r.SiegeInProgress, clan.PrivCastleManor), "data/html/castleblacksmith/",
		"castleblacksmith-no.htm", "castleblacksmith-busy.htm", "castleblacksmith.htm")
	page = strings.ReplaceAll(page, "%npcname%", s.inst.Name())
	return strings.ReplaceAll(page, "%castleid%", strconv.Itoa(r.CastleID)), ChatPageOnly
}

// castleDoormanChat is a castle or siegable hall doorman's chat window:
// doormen/<npcId>.htm for a member of the owning clan allowed to open its
// gates, doormen/<npcId>-no.htm for anyone else.
func (s Speaker) castleDoormanChat(pages Pages, r ResidenceTalk) string {
	file := strconv.Itoa(s.npcID()) + "-no.htm"
	if doormanOwner(npc.KindCastleDoorman, r) {
		file = strconv.Itoa(s.npcID()) + ".htm"
	}
	return s.page(pages, "data/html/doormen/"+file)
}

// wyvernHall reports whether the doormen of clan hall id offer the wyvern
// service: Aden's halls do.
func wyvernHall(id int) bool { return id >= 36 && id <= 41 }

// hallDoormanChat is a clan hall doorman's chat window, after
// ActionFailed: its welcome, with the wyvern service at an Aden hall, for
// a member of the owning clan; for anyone else the page naming the owner
// and its leader, or the empty hall's page when no clan with a leader owns
// it. A doorman of no hall only releases the client.
func (s Speaker) hallDoormanChat(pages Pages, r ResidenceTalk) (string, ChatOutcome) {
	if r.HallID == 0 {
		return "", ChatReleasedOnly
	}
	const dir = "data/html/clanHallDoormen/"
	switch {
	case r.owns():
		file := "doormen.htm"
		if wyvernHall(r.HallID) {
			file = "doormen_wyvern.htm"
		}
		return strings.ReplaceAll(s.page(pages, dir+file), "%clanname%", r.OwnerName), ChatShownReleased
	case r.OwnerID != 0 && r.OwnerLeader != "":
		page := strings.ReplaceAll(s.page(pages, dir+"doormen-no.htm"), "%leadername%", r.OwnerLeader)
		return strings.ReplaceAll(page, "%clanname%", r.OwnerName), ChatShownReleased
	default:
		return strings.ReplaceAll(s.page(pages, dir+"emptyowner.htm"), "%hallname%", r.HallName), ChatShownReleased
	}
}

// manorManagerChat is a manor manager's chat window: the generic page
// while the manor is off, manager-lord.htm for the leader of the clan
// owning its castle, manager.htm for anyone else.
func (s Speaker) manorManagerChat(pages Pages, rules ChatRules, r ResidenceTalk) string {
	switch {
	case !rules.AllowManor:
		return s.page(pages, "data/html/npcdefault.htm")
	case r.CastleID != 0 && r.owns() && r.ClanLeader:
		return s.page(pages, "data/html/manormanager/manager-lord.htm")
	default:
		return s.page(pages, "data/html/manormanager/manager.htm")
	}
}

// mercenaryManagerChat is a mercenary manager's chat window: the refusal
// page for a stranger, the busy page while the siege runs, and for a member
// of the owning clan allowed to hire mercenaries the page of the cabal
// owning the Seal of Strife.
func (s Speaker) mercenaryManagerChat(pages Pages, r ResidenceTalk) string {
	const dir = "data/html/mercmanager/"
	owner := "mseller001.htm"
	switch r.StrifeOwner {
	case sevensigns.Dawn:
		owner = "mseller001_dawn.htm"
	case sevensigns.Dusk:
		owner = "mseller001_dusk.htm"
	case sevensigns.NoCabal:
	}
	return s.castlePage(pages, r.castleTalkCond(r.SiegeInProgress, clan.PrivCastleMercenary), dir, "mseller002.htm", "mseller003.htm", owner)
}

// BuyRefused reports whether the dialog opening the NPC's buy lists
// refuses talker r now, so that a purchase sent without it is refused as
// well (#5148): a castle chamberlain refuses whom its products command
// refuses, a mercenary manager whom its hire command does. Any other seller
// refuses no one here.
func (s Speaker) BuyRefused(r ResidenceTalk) bool {
	switch kind := s.kind(); kind {
	case npc.KindCastleChamberlain:
		return r.ChamberlainRefusal(kind, clan.PrivCastleFunctions) != ""
	case npc.KindMercenaryManagerNpc:
		return r.castleTalkCond(r.SiegeInProgress, clan.PrivCastleMercenary) != talkOwner || !r.SealValidation
	}
	return false
}
