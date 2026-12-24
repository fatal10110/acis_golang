package dialog

import (
	"strconv"
	"strings"
	"time"

	"github.com/fatal10110/acis_golang/internal/commons/utf16"
	"github.com/fatal10110/acis_golang/internal/gameserver/classmaster"
	"github.com/fatal10110/acis_golang/internal/gameserver/derby"
	"github.com/fatal10110/acis_golang/internal/gameserver/festival"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/schemebuffer"
	"github.com/fatal10110/acis_golang/internal/gameserver/sevensigns"
)

// BypassOutcome is what a civilian NPC's dialog command answers with.
type BypassOutcome int

const (
	// BypassUnported names a command of a system not in place yet (quests,
	// observation, castles and the like), or one no dialog handles. It
	// answers nothing of its own.
	BypassUnported BypassOutcome = iota
	// BypassChatWindow opens HTML, then releases the client with
	// ActionFailed.
	BypassChatWindow
	// BypassKarmaRefused opens HTML as BypassChatWindow does: the karma
	// gate's refusal page, shown as read rather than set as the window's
	// file.
	BypassKarmaRefused
	// BypassPage opens HTML alone.
	BypassPage
	// BypassRefused answers nothing: a Link naming a path that climbs out of
	// the page tree, a shop command naming no buylist, or a merchant's
	// multisell command naming no list.
	BypassRefused
	// BypassAborted is a command so malformed its handling stops outright:
	// nothing is sent, not even the dispatcher's closing ActionFailed.
	BypassAborted
	// BypassSellList opens the merchant's sell window on the talker's
	// sellable items. With none to offer, HTML, when set, is shown instead.
	BypassSellList
	// BypassBuyList opens the buy window of buylist ListID.
	BypassBuyList
	// BypassWearList opens the try-on window of buylist ListID.
	BypassWearList
	// BypassHennaDraw opens the symbol maker's draw window.
	BypassHennaDraw
	// BypassHennaRemoveList opens the symbol maker's deletion window, or
	// says the talker wears no symbol.
	BypassHennaRemoveList
	// BypassMultisell opens the multisell list Multisell names, in its
	// inventory-only form when InventoryOnly is set.
	BypassMultisell
	// BypassWarehouse runs the warehouse keeper's storage command
	// Warehouse.
	BypassWarehouse
	// BypassSkillList opens this trainer's list of skills to learn.
	BypassSkillList
	// BypassEnchantSkillList opens this trainer's list of skills to enchant.
	BypassEnchantSkillList
	// BypassFishSkillList opens the fishing skills list.
	BypassFishSkillList
	// BypassAugmentMake opens the augmentation window.
	BypassAugmentMake
	// BypassAugmentCancel opens the augmentation removal window.
	BypassAugmentCancel
	// BypassReleased answers ActionFailed of the command's own, ahead of
	// the dispatcher's.
	BypassReleased
	// BypassTeleportList opens the list of this NPC's standard
	// destinations.
	BypassTeleportList
	// BypassTeleport takes the talker to destination Index of this NPC's
	// list.
	BypassTeleport
	// BypassInstantTeleport takes the talker to instant destination Index
	// of this NPC's list.
	BypassInstantTeleport
	// BypassQuestInfo opens the client's quest information window.
	BypassQuestInfo
	// BypassQuest opens the quest windows the "Quest [name]" command asks
	// for.
	BypassQuest
	// BypassSubclass runs a village master's subclass command; see
	// ParseSubclassCommand.
	BypassSubclass
	// BypassCPRecovery runs an arena manager's paid CP restore; see
	// Folk.CPRecovery.
	BypassCPRecovery
	// BypassClan runs a village master's clan command; see
	// VillageMasterClanCommand.
	BypassClan
	// BypassClassMaster runs a class manager's own command; see
	// classmaster.ParseCommand.
	BypassClassMaster
	// BypassSchemeBuffer runs a scheme buffer's own command; see
	// schemebuffer.Command.
	BypassSchemeBuffer
	// BypassWedding runs any command on a wedding manager, whose own
	// dialog answers every command.
	BypassWedding
	// BypassLottery runs a lottery seller's "Loto <n>" command; see
	// lottery.Command.
	BypassLottery
	// BypassDerby runs a race manager's own command; see derby.Command.
	BypassDerby
	// BypassObserveGroup lists the viewpoints of group Index.
	BypassObserveGroup
	// BypassObserve takes the talker to watch from viewpoint Index.
	BypassObserve
	// BypassFishingChampionship opens a fisherman's fishing championship
	// winners page.
	BypassFishingChampionship
	// BypassFishingReward claims a fishing championship prize at a
	// fisherman.
	BypassFishingReward
	// BypassHeroList shows the heroes of the running era.
	BypassHeroList
	// BypassHeroClaim has an elected hero claim the hero status.
	BypassHeroClaim
	// BypassAuction runs any command on an auctioneer, whose own dialog
	// answers every command.
	BypassAuction
	// BypassOlympiadNoble runs an Olympiad manager's "OlympiadNoble <n>"
	// service Index for a talker its gates let through: 1 leaves the
	// waiting list, 2 shows its size, 3 the talker's points, 4 and 5 register
	// for non-classed and classed matches, 6 offers the points' trade for
	// passes, 7 opens the passes' multisell and 10 makes the trade; any
	// other answers nothing.
	BypassOlympiadNoble
	// BypassClassRanking shows the month's ranking of class Index.
	BypassClassRanking
	// BypassOlympiadStadiums lists the Olympiad stadiums, each a link to
	// watch it.
	BypassOlympiadStadiums
	// BypassSevenSigns runs a Seven Signs priest's or Mammon NPC's
	// "SevenSigns <n> ..." command for a talker who selected it; see
	// signspriest.Service.Command. DawnPriest names a Priest of Dawn.
	BypassSevenSigns
	// BypassSignsChat answers a Seven Signs priest's or Mammon NPC's Chat
	// command the way its chat window answers an interact: Chat says how,
	// and HTML is the page.
	BypassSignsChat
	// BypassTerritoryStatus shows the territory status of this NPC's
	// castle.
	BypassTerritoryStatus
	// BypassClanHallManager runs any command on a clan hall manager, whose
	// own dialog answers every command.
	BypassClanHallManager
	// BypassDungeonEnter takes the talker down into the Seven Signs dungeon
	// behind a dungeon gatekeeper: its instant destination 0, then the
	// dungeon membership.
	BypassDungeonEnter
	// BypassDungeonExit takes the talker out of a Seven Signs dungeon: the
	// gatekeeper's instant destination 0, then the membership cleared.
	BypassDungeonExit
	// BypassDungeonRefused turns the talker away from a Seven Signs dungeon:
	// the message DungeonOnly names, when set, then HTML alone.
	BypassDungeonRefused
	// BypassChatAs opens HTML the way Chat says, as a chat window opens on
	// an interact.
	BypassChatAs
	// BypassDoors opens the doors of DoorScope when OpenDoors is set, else
	// closes them: each of DoorIDs in turn, or every gate of the clan hall.
	// HTML, when set, follows alone. A malformed door list stops the
	// handling once the doors before the fault are done.
	BypassDoors
	// BypassDoorsBusy refuses a doorman's gates during a siege: HTML, then
	// ActionFailed, then the message saying so.
	BypassDoorsBusy
	// BypassClanGate sends the talker to its clan leader's portal: HTML, the
	// page saying there is none, opens with ActionFailed when the leader is
	// online without one.
	BypassClanGate
	// BypassMassTeleport arms the mass gatekeeper's teleport of its
	// defenders Delay from now, unless one is pending, then opens HTML alone.
	BypassMassTeleport
	// BypassMercenaryHire opens the untaxed buy window of buylist ListID,
	// then HTML alone; a list this NPC may not sell answers nothing.
	BypassMercenaryHire
	// BypassWyvernNoStrider tells a talker on no strider it may ride a
	// wyvern only from one, then opens HTML and releases the client with
	// ActionFailed.
	BypassWyvernNoStrider
	// BypassAlreadyTrading tells a talker tied up in a trade that it is,
	// and does nothing else.
	BypassAlreadyTrading
	// BypassChamberlain runs Chamberlain, one of the castle chamberlain
	// dialog's own commands, for a talker of Standing.
	BypassChamberlain
	// BypassWyvernRide takes Count B-grade crystals from the talker, which
	// leaves its strider for a wyvern, then opens HTML and releases the
	// client with ActionFailed; a talker holding too few gets ShortHTML
	// instead, keeping its strider.
	BypassWyvernRide
	// BypassFestival runs Festival, a festival guide's or witch's
	// "Festival <n>" or "FestivalDesc <n>" command; see
	// festival.Manager.Command and Description.
	BypassFestival
)

// Talker is what a dialog command reads of the player sending it.
type Talker struct {
	Karma int
	Level int
	// LowLevelNewbie is a level 6 to 25 player who has made at most the
	// first occupation change.
	LowLevelNewbie bool
	// InactiveHero is a player elected hero who has not claimed the status
	// yet.
	InactiveHero bool
	// Noble and Hero are the talker's noble and hero status.
	Noble, Hero bool
	// CursedWeapon is set while the talker holds a cursed weapon.
	CursedWeapon bool
	// SubclassActive is set while the talker plays one of its subclasses.
	SubclassActive bool
	// ThirdClass is set when the talker's class is a third occupation.
	ThirdClass bool
	// Trading is set while the talker is tied up in a trade.
	Trading bool
	// CurrentFolk is set when the NPC is the one the talker last selected.
	CurrentFolk bool
	// MountNPCID is the mount the talker rides, 0 on foot, and MountLevel
	// its level.
	MountNPCID int32
	MountLevel int
	// SevenSigns reads the talker's Record of Seven Signs; nil reads an
	// empty record.
	SevenSigns func() sevensigns.Record
	// Residence reads the talker's standing at the castle or clan hall the
	// NPC serves; nil reads a residence of no one.
	Residence func() ResidenceTalk
	// FestivalNotice reads the festival guides' line on when the next
	// festival begins; nil reads an empty line.
	FestivalNotice func() string
}

// BypassReply is a civilian NPC's answer to one dialog command.
type BypassReply struct {
	Outcome BypassOutcome
	// HTML is the page BypassChatWindow and BypassPage open, or the page
	// BypassSellList shows when there is nothing to sell.
	HTML string
	// LeadingActionFailed releases the client before anything else: a
	// dungeon gatekeeper does so for every command.
	LeadingActionFailed bool
	// CancelEnchant drops the talker's enchant scroll selection before the
	// command runs: a warehouse keeper does so for every command its karma
	// gate lets through and that finds the talker in no trade.
	CancelEnchant bool
	// ListID is the buylist BypassBuyList and BypassWearList name.
	ListID int
	// Multisell is the list name BypassMultisell opens.
	Multisell string
	// InventoryOnly opens the list on the talker's unworn armor and
	// weapons: only the entries taking one of them, one set per item.
	InventoryOnly bool
	// Warehouse is the storage command BypassWarehouse runs, and
	// FreightTarget the text after the command's last '_', which names the
	// character a FreightCharacter command opens.
	Warehouse     WarehouseCommand
	FreightTarget string
	// Index is the destination BypassTeleport and BypassInstantTeleport
	// name, the viewpoint group BypassObserveGroup names, or the viewpoint
	// BypassObserve names.
	Index int
	// Chat is how BypassSignsChat answers.
	Chat ChatOutcome
	// DawnPriest is set when BypassSevenSigns runs at a Priest of Dawn.
	DawnPriest bool
	// DungeonOnly is the cabal BypassDungeonRefused says alone may enter,
	// NoCabal when the refusal gives no reason.
	DungeonOnly sevensigns.Cabal
	// DoorScope and OpenDoors are the door command BypassDoors runs, and
	// doorCommand its text; see DoorIDs.
	DoorScope   DoorScope
	OpenDoors   bool
	doorCommand string
	// Delay is how long BypassMassTeleport's teleport waits.
	Delay time.Duration
	// Count is the crystal count BypassWyvernRide takes, and ShortHTML the
	// page it opens when the talker holds fewer, set from the datapack file
	// ShortFile.
	Count     int
	ShortHTML string
	ShortFile string
	// Chamberlain is the command BypassChamberlain runs, and Standing the
	// talker's standing at the dialog.
	Chamberlain ChamberlainCommand
	Standing    ChamberlainStanding
	// Festival is the command BypassFestival runs.
	Festival festival.GuideCommand
}

// Bypass answers command, the part of an npc_<objectId>_<command> dialog
// link after the object id, sent by talker. A dungeon gatekeeper first
// answers its own necro, cata and exit; see dungeonGatekeeperCommand. A
// shop, fisherman, gatekeeper or warehouse keeper first applies its karma
// gate to every command,
// answering with its refusal page when that page exists. A fisherman's
// FishSkillList opens the fishing skills list, and its FishingChampionship
// and FishingReward go to the fishing championship. A symbol maker's Draw and
// RemoveList open its windows. A merchant or fisherman then answers its
// sell, multisell and shop commands, and a warehouse keeper its storage
// commands. The trainer commands follow: SkillList and EnchantSkillList
// open the skills to learn and to enchant, after an adventurer guildsman's
// raidInfo and questlist. Then the generic ones: Chat <n> opens chat page n
// (page 0 when n does not parse), Link <path> opens data/html/<path>,
// Loto <n> runs the lottery dialog, multisell <list> and exc_multisell
// <list> open a multisell list, Augment 1 and Augment 2 open the
// augmentation and removal windows,
// observe_group <id> lists a viewpoint group and observe <id> sends the
// talker to watch from a viewpoint,
// teleport_request opens the destination list, and teleport <index> and
// instant_teleport <index> take the talker to a destination, and
// CPRecovery has an arena manager restore the talker's CP for a fee and
// answers nothing at any other NPC. A village master's Subclass commands go
// to the subclass dialog, a class manager's own commands to its dialog,
// a scheme buffer's own commands to its dialog, a race manager's own
// commands to the race track, and every command on a wedding manager to
// its dialog, as does every command on an auctioneer or a clan hall
// manager. A Seven Signs priest's and a Mammon NPC's own commands go to
// signsPriestBypass, and a festival guide's or witch's to
// festivalGuideBypass. A castle or clan hall NPC answers its own commands
// before the generic ones (see residenceCommand), a castle warehouse keeper
// and a clan hall doorman their residence's chat pages, and a castle or
// clan hall doorman lets only its owners teleport. A siege messenger has no
// command of its own: every command it gets is a generic one (#4975).
// Every other command belongs to a system not in place yet.
func (s Speaker) Bypass(pages Pages, rules ChatRules, talker Talker, command string) BypassReply {
	karma := talker.Karma
	kind := s.kind()
	reply := BypassReply{LeadingActionFailed: kind == npc.KindDungeonGatekeeper}
	if out, ok := s.dungeonGatekeeperCommand(pages, kind, talker, command, reply); ok {
		return out
	}
	if kind == npc.KindWeddingManagerNpc {
		reply.Outcome = BypassWedding
		return reply
	}
	if kind == npc.KindAuctioneer {
		reply.Outcome = BypassAuction
		return reply
	}
	if kind == npc.KindClanHallManagerNpc {
		reply.Outcome = BypassClanHallManager
		return reply
	}
	if out, ok := s.residenceCommand(pages, kind, rules, talker, command, reply); ok {
		return out
	}
	if kind == npc.KindOlympiadManagerNpc {
		switch {
		case strings.HasPrefix(command, "OlympiadNoble"):
			return s.olympiadNobleCommand(pages, talker, command, reply)
		case strings.HasPrefix(command, "Olympiad"):
			return s.olympiadCommand(pages, talker, command, reply)
		}
	}
	if out, ok := s.signsPriestBypass(pages, kind, talker, command, reply); ok {
		return out
	}
	if out, ok := s.festivalGuideBypass(pages, kind, talker, command, reply); ok {
		return out
	}
	if _, ok := classmaster.ParseCommand(command); kind == npc.KindClassMaster && ok {
		reply.Outcome = BypassClassMaster
		return reply
	}
	if s.roles.VillageMaster() && strings.HasPrefix(command, "Subclass") {
		reply.Outcome = BypassSubclass
		return reply
	}
	if s.roles.VillageMaster() && villageMasterClanCommand(command) {
		reply.Outcome = BypassClan
		return reply
	}
	if kind == npc.KindSchemeBuffer && schemebuffer.Command(command) {
		reply.Outcome = BypassSchemeBuffer
		return reply
	}
	if kind == npc.KindDerbyTrackManagerNpc && derby.Command(command) {
		reply.Outcome = BypassDerby
		return reply
	}
	chat := folkChats[kind]
	if page, refused := s.pkRefusal(pages, chat, rules, karma); refused {
		reply.Outcome, reply.HTML = BypassKarmaRefused, page
		return reply
	}
	if kind == npc.KindFisherman {
		if strings.HasPrefix(command, "FishSkillList") {
			reply.Outcome = BypassFishSkillList
			return reply
		}
		// The championship commands run before the merchant karma gate the
		// fisherman inherits.
		if strings.HasPrefix(command, "FishingChampionship") {
			reply.Outcome = BypassFishingChampionship
			return reply
		}
		if strings.HasPrefix(command, "FishingReward") {
			reply.Outcome = BypassFishingReward
			return reply
		}
		if page, refused := s.pkRefusal(pages, folkChats[npc.KindMerchant], rules, karma); refused {
			reply.Outcome, reply.HTML = BypassKarmaRefused, page
			return reply
		}
	}
	// A merchant or fisherman keeps its sale's empty page in its own folder.
	if merchantKind(kind) && strings.EqualFold(firstToken(command), "Sell") {
		reply.Outcome = BypassSellList
		if page, ok := pages.Get("data/html/" + chat.dir + "/" + strconv.Itoa(s.npcID()) + "-empty.htm"); ok {
			reply.HTML = strings.ReplaceAll(page, "%objectId%", strconv.Itoa(int(s.objectID())))
		}
		return reply
	}
	if kind == npc.KindSymbolMaker {
		switch command {
		case "Draw":
			reply.Outcome = BypassHennaDraw
			return reply
		case "RemoveList":
			reply.Outcome = BypassHennaRemoveList
			return reply
		}
	}
	if (kind == npc.KindWarehouseKeeper || kind == npc.KindCastleWarehouseKeeper) && talker.Trading {
		reply.Outcome = BypassAlreadyTrading
		return reply
	}
	reply.CancelEnchant = kind == npc.KindWarehouseKeeper || kind == npc.KindCastleWarehouseKeeper
	if reply.CancelEnchant {
		if cmd := warehouseCommand(command); cmd != WarehouseNoCommand {
			reply.Outcome, reply.Warehouse = BypassWarehouse, cmd
			reply.FreightTarget = command[strings.LastIndexByte(command, '_')+1:]
			return reply
		}
	}
	if merchantKind(kind) {
		if out, ok := s.merchantMultisell(pages, talker, command, reply); ok {
			return out
		}
		if shop, ok := merchantCommand(reply, rules, command); ok {
			return shop
		}
	}
	if kind == npc.KindAdventurer {
		if out, ok := s.adventurerCommand(pages, command, reply); ok {
			return out
		}
	}
	switch {
	case strings.HasPrefix(command, "SkillList"):
		reply.Outcome = BypassSkillList
		return reply
	case strings.HasPrefix(command, "EnchantSkillList"):
		reply.Outcome = BypassEnchantSkillList
		return reply
	}
	if out, ok := s.genericCommand(pages, kind, chat, talker, command, reply); ok {
		return out
	}
	switch {
	case strings.HasPrefix(command, "Loto"):
		reply.Outcome = BypassLottery
		return reply
	case strings.HasPrefix(command, "observe_group"):
		return observeCommand(reply, BypassObserveGroup, command)
	case strings.HasPrefix(command, "observe"):
		return observeCommand(reply, BypassObserve, command)
	case strings.HasPrefix(command, "multisell"):
		reply.Outcome, reply.Multisell = BypassMultisell, strings.TrimFunc(command[len("multisell"):], isCtrlOrSpace)
		return reply
	case strings.HasPrefix(command, "exc_multisell"):
		reply.Outcome, reply.Multisell, reply.InventoryOnly = BypassMultisell, strings.TrimFunc(command[len("exc_multisell"):], isCtrlOrSpace), true
		return reply
	case strings.HasPrefix(command, "Augment"):
		// The choice is the one character after "Augment ": a command too
		// short to hold it, or one that is no digit, stops the handling.
		arg, ok := commandChars(command, 8, 9)
		if !ok {
			reply.Outcome = BypassAborted
			return reply
		}
		choice, err := strconv.Atoi(strings.TrimFunc(arg, isCtrlOrSpace))
		if err != nil {
			reply.Outcome = BypassAborted
			return reply
		}
		switch choice {
		case 1:
			reply.Outcome = BypassAugmentMake
		case 2:
			reply.Outcome = BypassAugmentCancel
		default:
			reply.Outcome = BypassRefused
		}
		return reply
	case command == "teleport_request":
		reply.Outcome = BypassTeleportList
		return reply
	case strings.HasPrefix(command, "teleport"):
		return gateTeleport(teleportCommand(reply, BypassTeleport, command), kind, talker)
	case strings.HasPrefix(command, "instant_teleport"):
		return gateTeleport(teleportCommand(reply, BypassInstantTeleport, command), kind, talker)
	}
	if strings.HasPrefix(command, "CPRecovery") {
		reply.Outcome = BypassRefused
		if npc.ArenaManager(s.npcID()) {
			reply.Outcome = BypassCPRecovery
		}
	}
	return reply
}

// genericCommand answers the generic dialog commands; see
// ParseGeneric. A residence NPC's or an Olympiad manager's chat page
// comes from its own pages, any other from chat. ok is false for every
// other command.
func (s Speaker) genericCommand(pages Pages, kind npc.InstanceKind, chat folkChat, talker Talker, command string, reply BypassReply) (BypassReply, bool) {
	generic := ParseGeneric(command)
	switch generic.Command {
	case GenericTerritoryStatus:
		reply.Outcome = BypassTerritoryStatus
	case GenericQuest:
		reply.Outcome = BypassQuest
	case GenericChat:
		if page, how, ok := s.residenceChatPage(pages, kind, talker.residence(), generic.Val); ok {
			reply.Outcome, reply.HTML, reply.Chat = BypassChatAs, page, how
			return reply, true
		}
		reply.Outcome = BypassChatWindow
		if kind == npc.KindOlympiadManagerNpc {
			reply.HTML = s.olympiadChat(pages, generic.Val, talker.Noble, talker.Hero, talker.InactiveHero)
		} else {
			reply.HTML = s.chatPage(pages, chat, generic.Val)
		}
	case GenericLink:
		reply.Outcome, reply.HTML = BypassPage, s.page(pages, generic.Path)
	case GenericRefused:
		reply.Outcome = BypassRefused
	case GenericAborted:
		reply.Outcome = BypassAborted
	default:
		return reply, false
	}
	return reply, true
}

// merchantKind reports whether kind answers the merchant's shop commands: a
// merchant, a fisherman, a manor manager, and a castle chamberlain or a
// wyvern manager past their own dialogs.
func merchantKind(kind npc.InstanceKind) bool {
	switch kind {
	case npc.KindMerchant, npc.KindFisherman, npc.KindManorManagerNpc, npc.KindCastleChamberlain, npc.KindWyvernManagerNpc:
		return true
	}
	return false
}

// gateTeleport refuses a parsed teleport the NPC of kind does not let the
// talker take; see teleportAllowed.
func gateTeleport(reply BypassReply, kind npc.InstanceKind, talker Talker) BypassReply {
	if (reply.Outcome == BypassTeleport || reply.Outcome == BypassInstantTeleport) && !teleportAllowed(kind, talker) {
		reply.Outcome = BypassRefused
	}
	return reply
}

// observeCommand answers "<command> <id>", split on whitespace: outcome
// names group or viewpoint id. A command without an id, or whose id does
// not parse, aborts.
func observeCommand(reply BypassReply, outcome BypassOutcome, command string) BypassReply {
	words := strings.FieldsFunc(command, func(r rune) bool {
		return r == ' ' || r == '\t' || r == '\n' || r == '\r' || r == '\f'
	})
	if len(words) < 2 {
		reply.Outcome = BypassAborted
		return reply
	}
	id, err := strconv.ParseInt(words[1], 10, 32)
	if err != nil {
		reply.Outcome = BypassAborted
		return reply
	}
	reply.Outcome, reply.Index = outcome, int(id)
	return reply
}

// teleportCommand answers "<command> <index>", split on spaces: outcome
// names destination index. A command without an index, or whose index
// does not parse, is only released.
func teleportCommand(reply BypassReply, outcome BypassOutcome, command string) BypassReply {
	words := strings.FieldsFunc(command, func(r rune) bool { return r == ' ' })
	if len(words) < 2 {
		reply.Outcome = BypassReleased
		return reply
	}
	index, err := strconv.ParseInt(words[1], 10, 32)
	if err != nil {
		reply.Outcome = BypassReleased
		return reply
	}
	reply.Outcome, reply.Index = outcome, int(index)
	return reply
}

// adventurerCommand answers an adventurer guildsman's own commands:
// raidInfo <level> opens the raid boss page of that level, the overview
// for level 0, and questlist, in any case, opens the quest information
// window. The level is read from the tenth character on: a command too
// short to hold one, or whose level does not parse, aborts. ok is false
// for every other command.
func (s Speaker) adventurerCommand(pages Pages, command string, reply BypassReply) (BypassReply, bool) {
	switch {
	case strings.HasPrefix(command, "raidInfo"):
		arg, ok := commandChars(command, 9, -1)
		if !ok {
			reply.Outcome = BypassAborted
			return reply, true
		}
		level, err := strconv.ParseInt(strings.TrimFunc(arg, isCtrlOrSpace), 10, 32)
		if err != nil {
			reply.Outcome = BypassAborted
			return reply, true
		}
		path := "data/html/adventurer_guildsman/raid_info/info.htm"
		if level != 0 {
			path = "data/html/adventurer_guildsman/raid_info/level" + strconv.FormatInt(level, 10) + ".htm"
		}
		reply.Outcome, reply.HTML = BypassChatWindow, s.page(pages, path)
		return reply, true
	case strings.EqualFold(command, "questlist"):
		reply.Outcome = BypassQuestInfo
		return reply, true
	}
	return reply, false
}

// merchantCommand answers a merchant's shop commands, split on spaces with
// the command name matched in any case: Buy <listId> opens a buy window
// and, while the server allows it, Wear <listId> a try-on window. A shop
// command naming no list answers nothing of its own, and one whose list id
// does not parse aborts. It reports false for any other command.
func merchantCommand(reply BypassReply, rules ChatRules, command string) (BypassReply, bool) {
	tokens := strings.FieldsFunc(command, func(r rune) bool { return r == ' ' })
	if len(tokens) == 0 {
		return reply, false
	}
	switch {
	case strings.EqualFold(tokens[0], "Buy"):
		reply.Outcome = BypassBuyList
	case strings.EqualFold(tokens[0], "Wear") && rules.AllowWear:
		reply.Outcome = BypassWearList
	default:
		return reply, false
	}
	if len(tokens) < 2 {
		reply.Outcome = BypassRefused
		return reply, true
	}
	id, err := strconv.ParseInt(tokens[1], 10, 32)
	if err != nil {
		reply.Outcome = BypassAborted
		return reply, true
	}
	reply.ListID = int(id)
	return reply, true
}

// merchantMultisell answers a merchant's own multisell commands, whose
// first word matches in any case: Multisell <list>, Exc_Multisell <list>,
// Newbie_Exc_Multisell <list>, which only a low-level newbie may open and
// others are told off for, and Multisell_Shadow, the shadow weapon page for
// the talker's level. A list command naming no list answers nothing. ok is
// false for every other command.
func (s Speaker) merchantMultisell(pages Pages, talker Talker, command string, reply BypassReply) (BypassReply, bool) {
	words := strings.FieldsFunc(command, func(r rune) bool { return r == ' ' })
	if len(words) == 0 {
		return reply, false
	}
	switch {
	case strings.EqualFold(words[0], "Multisell"), strings.EqualFold(words[0], "Exc_Multisell"), strings.EqualFold(words[0], "Newbie_Exc_Multisell"):
		if len(words) < 2 {
			reply.Outcome = BypassRefused
			return reply, true
		}
		if strings.EqualFold(words[0], "Newbie_Exc_Multisell") && !talker.LowLevelNewbie {
			reply.Outcome, reply.HTML = BypassChatWindow, s.page(pages, "data/html/exchangelvlimit.htm")
			return reply, true
		}
		reply.Outcome, reply.Multisell = BypassMultisell, words[1]
		reply.InventoryOnly = !strings.EqualFold(words[0], "Multisell")
		return reply, true
	case strings.EqualFold(words[0], "Multisell_Shadow"):
		page := "data/html/common/shadow_item_b.htm"
		switch {
		case talker.Level < 40:
			page = "data/html/common/shadow_item-lowlevel.htm"
		case talker.Level < 46:
			page = "data/html/common/shadow_item_mi_c.htm"
		case talker.Level < 52:
			page = "data/html/common/shadow_item_hi_c.htm"
		}
		reply.Outcome, reply.HTML = BypassPage, s.page(pages, page)
		return reply, true
	}
	return reply, false
}

// isCtrlOrSpace is the set trimmed around a command argument: every character
// up to and including the space.
func isCtrlOrSpace(r rune) bool { return r <= ' ' }

// commandChars returns command's characters from begin up to end, or to
// its end when end is negative, counting characters as the client encodes
// them: one per UTF-16 unit, so a character outside the Basic Multilingual
// Plane counts two. ok is false when command is too short for the range. A
// bound that splits such a character leaves its half as U+FFFD, which no
// number reads.
func commandChars(command string, begin, end int) (string, bool) {
	units := utf16.Units(command)
	if end < 0 {
		end = len(units)
	}
	if begin > end || end > len(units) {
		return "", false
	}
	return utf16.String(units[begin:end]), true
}

// olympiadCommand answers an Olympiad manager's "Olympiad <n>" command,
// whose choice is the one character after "Olympiad ": a command too short
// to hold it, or one that is no digit, stops the handling. 2_<class> shows
// the month's ranking of a class from 88 to 118, answering nothing for any
// other, and stops the handling when the class is missing or does not
// parse; 4 shows the heroes; 5 asks an elected hero to confirm its claim
// and 6 claims the status, answering nothing to anyone else; 7 opens the
// Monument of Heroes' main page; 3 lists the stadiums, whose links watch
// one. Any other choice answers nothing.
func (s Speaker) olympiadCommand(pages Pages, talker Talker, command string, reply BypassReply) BypassReply {
	arg, ok := commandChars(command, 9, 10)
	if !ok {
		reply.Outcome = BypassAborted
		return reply
	}
	choice, err := strconv.Atoi(arg)
	if err != nil {
		reply.Outcome = BypassAborted
		return reply
	}
	switch choice {
	case 2:
		return classRankingCommand(reply, command)
	case 3:
		reply.Outcome = BypassOlympiadStadiums
	case 4:
		reply.Outcome = BypassHeroList
	case 5:
		reply.Outcome = BypassRefused
		if talker.InactiveHero {
			reply.Outcome, reply.HTML = BypassPage, s.page(pages, olympiadPages+"hero_confirm.htm")
		}
	case 6:
		reply.Outcome = BypassHeroClaim
	case 7:
		reply.Outcome, reply.HTML = BypassPage, s.heroMainPage(pages, talker.InactiveHero)
	default:
		reply.Outcome = BypassRefused
	}
	return reply
}
