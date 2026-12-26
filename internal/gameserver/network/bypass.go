package network

import (
	"strconv"
	"strings"
	"sync"

	"github.com/fatal10110/acis_golang/internal/gameserver/gatekeeper"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc/dialog"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/model/travel"
	"github.com/fatal10110/acis_golang/shared/network/clientpackets"
)

// bypassWhitelist holds the bypass commands of the last validated HTML
// page a player was sent. A validated npc_, admin_ or Quest command must
// be one of them: equal to a link's command, or starting with the part before the
// '$' of a link that takes an edit-box value.
type bypassWhitelist struct {
	mu     sync.Mutex
	exact  []string
	prefix []string
}

// record replaces the whitelist with the bypass links of html, the page
// exactly as sent. A link reads "bypass [-h ]<command>" inside double
// quotes; the three characters after "bypass " are skipped when they begin
// with "-h". An empty prefix would admit every command and is not kept.
func (w *bypassWhitelist) record(html string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.exact, w.prefix = w.exact[:0], w.prefix[:0]
	const marker = `"bypass `
	for i := 0; i < len(html); {
		start := strings.Index(html[i:], marker)
		if start < 0 {
			break
		}
		start += i
		end := strings.IndexByte(html[start+1:], '"')
		if end < 0 {
			break
		}
		end += start + 1
		start += len(marker)
		if strings.HasPrefix(html[start:], "-h") {
			start += 3
		}
		i = end + 1
		if start > end {
			continue
		}
		if dollar := strings.IndexByte(html[start:end], '$'); dollar >= 0 {
			// Deliberate parity exception (#4976, porting-playbook): a
			// link with nothing before its '$' is dropped rather than
			// kept as an empty prefix admitting every command. Pinned by
			// TestBypassEmptyPrefixLinkIsDropped (tests/npcs).
			if p := strings.TrimFunc(html[start:start+dollar], isCtrlOrSpace); p != "" {
				w.prefix = append(w.prefix, p)
			}
			continue
		}
		w.exact = append(w.exact, strings.TrimFunc(html[start:end], isCtrlOrSpace))
	}
}

// allows reports whether command is one of the recorded bypasses.
func (w *bypassWhitelist) allows(command string) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	for _, bp := range w.exact {
		if bp == command {
			return true
		}
	}
	for _, bp := range w.prefix {
		if strings.HasPrefix(command, bp) {
			return true
		}
	}
	return false
}

// isCtrlOrSpace is the set trimmed around a bypass command: every character up
// to and including the space.
func isCtrlOrSpace(r rune) bool { return r <= ' ' }

// sendValidatedHTML opens an HTML window on live showing html, a page sent
// as loaded or built, with the page limit applied to it, and makes its
// bypass links the ones live may send back. A page whose placeholders are
// filled after it is loaded goes through sendFilledHTML instead.
func sendValidatedHTML(live *livePlayer, objectID int32, html string, itemID int32) {
	sendFilledHTML(live, objectID, serverpackets.NpcHtmlBody(html), itemID)
}

// bypassRoute sends the bypass commands starting with one of prefixes to
// handle.
type bypassRoute struct {
	prefixes []string
	handle   func(l *GameClientLink, live *livePlayer, command string)
}

// bypassRoutes are the bypass command families, tried in order.
var bypassRoutes = []bypassRoute{
	{[]string{"admin_"}, (*GameClientLink).bypassAdmin},
	{[]string{"player_help "}, (*GameClientLink).bypassPlayerHelp},
	{[]string{"npc_"}, (*GameClientLink).bypassNpc},
	{[]string{"manor_menu_select?"}, (*GameClientLink).bypassManorMenu},
	{[]string{"bbs_", "_bbs", "_friend", "_mail", "_block"}, (*GameClientLink).boardCommand},
	{[]string{"Quest "}, (*GameClientLink).bypassQuest},
	{[]string{"_match"}, (*GameClientLink).bypassHeroFights},
	{[]string{"_diary"}, (*GameClientLink).bypassHeroDiary},
	{[]string{"arenachange"}, (*GameClientLink).bypassArenaChange},
}

// requestBypassToServer routes a clicked HTML link to its command family.
// A command no family claims is dropped, as specified.
func (l *GameClientLink) requestBypassToServer(live *livePlayer, req clientpackets.RequestBypassToServer) {
	if live == nil || req.Command == "" {
		return
	}
	for _, route := range bypassRoutes {
		for _, prefix := range route.prefixes {
			if strings.HasPrefix(req.Command, prefix) {
				route.handle(l, live, req.Command)
				return
			}
		}
	}
}

func (l *GameClientLink) bypassPlayerHelp(live *livePlayer, command string) {
	l.sendPlayerHelp(live, strings.TrimPrefix(command, "player_help "))
}

// bypassNpc handles npc_<objectId>_<command>: a command on the last page
// sent reaches the named NPC when the player can interact with it, and
// the client is then released with ActionFailed. A command not on that
// page, or an object id that does not parse, is dropped silently, as
// specified; the link click leaves no client action pending.
func (l *GameClientLink) bypassNpc(live *livePlayer, command string) {
	if !live.bypasses.allows(command) {
		return
	}
	end := -1
	if len(command) > 5 {
		if i := strings.IndexByte(command[5:], '_'); i >= 0 {
			end = i + 5
		}
	}
	idText := command[4:]
	if end > 0 {
		idText = command[4:end]
	}
	id, err := strconv.ParseInt(idText, 10, 32)
	if err != nil {
		return
	}
	if end > 0 && l.world != nil {
		if obj, ok := l.world.Object(int32(id)); ok {
			switch target := obj.(type) {
			case *npc.Folk:
				if l.playerCanDoInteract(live, target) && !l.folkBypass(live, target, command[end+1:]) {
					return
				}
			case *npc.Hostile:
				if l.playerCanDoInteract(live, target) && !l.hostileBypass(live, target, command[end+1:]) {
					return
				}
			default:
				l.log.Debug().Int32("object_id", obj.ObjectID()).Str("command", command).Msg("bypass: dialog of a non-civilian NPC not modeled")
			}
		}
	}
	// The closing ActionFailed follows whatever a deferred lookup sends.
	live.afterLookups(func() { live.SendFrame(serverpackets.FrameActionFailed()) })
}

// folkBypass runs command on f for live. It reports false when the command
// aborted, so that nothing more is sent.
func (l *GameClientLink) folkBypass(live *livePlayer, f *npc.Folk, command string) bool {
	reply, file := l.folkReply(live, f, command)
	return l.runFolkReply(live, f, command, reply, file)
}

// folkReply is f's answer to command, sent by live, and the datapack file
// its page is set from, empty for a page built.
func (l *GameClientLink) folkReply(live *livePlayer, f *npc.Folk, command string) (dialog.BypassReply, string) {
	rules := l.chatRules()
	rules.AllowWear = l.merchant.Config().AllowWear
	talker := dialog.Talker{Karma: live.Karma(), Level: live.Level(), LowLevelNewbie: live.LowLevelNewbie()}
	talker.InactiveHero = l.heroes != nil && l.heroes.IsInactive(live.ObjectID())
	talker.Noble, talker.Hero, talker.CursedWeapon = live.IsNoble(), live.IsHero(), live.CursedWeaponEquipped()
	talker.SubclassActive = live.ClassIndex() != 0
	classLevel, _ := player.ClassLevel(live.ClassID())
	talker.ThirdClass = classLevel >= 3
	talker.CurrentFolk = live.currentFolk.Load() == f
	talker.Trading = l.trades != nil && l.trades.ProcessingTransaction(live.ObjectID())
	talker.MountNPCID, talker.MountLevel = live.MountNPCID(), live.MountLevel()
	talker.SevenSigns = folkChatState{l: l, live: live, f: f}.SevenSigns
	talker.Residence = folkChatState{l: l, live: live, f: f}.Residence
	talker.FestivalNotice = folkChatState{l: l, live: live, f: f}.FestivalNotice
	pages := l.pages()
	reply := speaker(f).Bypass(pages, rules, talker, command)
	return reply, pages.file
}

// runFolkReply carries out reply, f's answer to command, for live, its page
// set from the datapack file file. It reports false when the command
// aborted, so that nothing more is sent.
func (l *GameClientLink) runFolkReply(live *livePlayer, f *npc.Folk, command string, reply dialog.BypassReply, file string) bool {
	if reply.LeadingActionFailed {
		live.SendFrame(serverpackets.FrameActionFailed())
	}
	if reply.CancelEnchant {
		l.cancelActiveEnchant(live)
	}
	switch reply.Outcome {
	case dialog.BypassChatWindow:
		l.sendFilePage(live, f.ObjectID(), file, reply.HTML, 0)
		live.SendFrame(serverpackets.FrameActionFailed())
	case dialog.BypassKarmaRefused:
		// The refusal page is shown as read, never named as a set file.
		sendFilledHTML(live, f.ObjectID(), reply.HTML, 0)
		live.SendFrame(serverpackets.FrameActionFailed())
	case dialog.BypassPage:
		l.sendFilePage(live, f.ObjectID(), file, reply.HTML, 0)
	case dialog.BypassSellList:
		l.sendSellList(live, f, reply.HTML)
	case dialog.BypassBuyList:
		l.showBuyWindow(live, f, reply.ListID)
	case dialog.BypassWearList:
		l.showWearWindow(live, f, reply.ListID)
	case dialog.BypassHennaDraw:
		l.sendHennaEquipList(live)
	case dialog.BypassHennaRemoveList:
		l.openHennaRemoveList(live)
	case dialog.BypassMultisell:
		l.openMultisell(live, f, reply.Multisell, reply.InventoryOnly)
	case dialog.BypassWarehouse:
		return l.warehouseBypass(live, f, reply)
	case dialog.BypassSkillList:
		l.showSkillList(live, f)
	case dialog.BypassEnchantSkillList:
		l.showEnchantSkillList(live, f)
	case dialog.BypassFishSkillList:
		l.showFishSkillList(live)
	case dialog.BypassAborted:
		return false
	case dialog.BypassAugmentMake:
		live.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageSelectItemToAugment))
		live.SendFrame(serverpackets.FrameExShowVariationMakeWindow())
	case dialog.BypassAugmentCancel:
		live.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageSelectItemToRemoveAugmentation))
		live.SendFrame(serverpackets.FrameExShowVariationCancelWindow())
	case dialog.BypassReleased:
		live.SendFrame(serverpackets.FrameActionFailed())
	case dialog.BypassTeleportList:
		l.showTeleportList(live, f)
	case dialog.BypassTeleport:
		l.departFromNpc(live, l.gatekeeper.Teleport(live.Character, f.NpcID(), reply.Index))
	case dialog.BypassInstantTeleport:
		l.departFromNpc(live, l.gatekeeper.Instant(f.NpcID(), reply.Index))
	case dialog.BypassQuestInfo:
		live.SendFrame(serverpackets.FrameExShowQuestInfo())
	case dialog.BypassSubclass:
		return l.subclassBypass(live, f, command)
	case dialog.BypassCPRecovery:
		cpRecovery(live, f)
	case dialog.BypassClan:
		l.villageMasterClan(live, f, command)
	case dialog.BypassClassMaster:
		return l.classMasterBypass(live, f, command)
	case dialog.BypassSchemeBuffer:
		return l.schemeBufferBypass(live, f, command)
	case dialog.BypassWedding:
		l.weddingBypass(live, f, command)
	case dialog.BypassLottery:
		return l.lotteryBypass(live, f, command)
	case dialog.BypassDerby:
		return l.derbyBypass(live, f, command)
	case dialog.BypassObserveGroup:
		l.observeGroup(live, f, reply.Index)
	case dialog.BypassObserve:
		l.observe(live, reply.Index)
	case dialog.BypassFishingChampionship:
		l.fishermanChampionship(live, f)
	case dialog.BypassFishingReward:
		l.fishermanReward(live, f)
	case dialog.BypassHeroList:
		l.sendHeroList(live)
	case dialog.BypassHeroClaim:
		l.claimHero(live)
	case dialog.BypassAuction:
		l.auctioneerBypass(live, f, command)
	case dialog.BypassClanHallManager:
		return l.clanHallManagerBypass(live, f, command)
	case dialog.BypassOlympiadNoble:
		l.olympiadNobleBypass(live, f, reply.Index)
	case dialog.BypassClassRanking:
		l.showClassRanking(live, f, reply.Index)
	case dialog.BypassOlympiadStadiums:
		l.showOlympiadStadiums(live, f)
	case dialog.BypassSevenSigns:
		return l.sevenSignsBypass(live, f, command, reply.DawnPriest)
	case dialog.BypassSignsChat:
		l.sendFolkChat(live, f, file, reply.HTML, reply.Chat)
	case dialog.BypassTerritoryStatus:
		l.showTerritoryStatus(live, f.ObjectID(), f.Instance)
	case dialog.BypassQuest:
		l.questWindow(live, f, command)
	case dialog.BypassDungeonEnter:
		l.dungeonGate(live, f, true)
	case dialog.BypassDungeonExit:
		l.dungeonGate(live, f, false)
	case dialog.BypassDungeonRefused:
		l.dungeonRefusal(live, f, reply, file)
	case dialog.BypassChatAs:
		l.sendFolkChat(live, f, file, reply.HTML, reply.Chat)
	case dialog.BypassDoors:
		return l.doormanDoors(live, f, reply, file)
	case dialog.BypassDoorsBusy:
		l.doormanBusy(live, f, file, reply.HTML)
	case dialog.BypassClanGate:
		l.clanGate(live, f, file, reply.HTML)
	case dialog.BypassMassTeleport:
		l.massTeleport(live, f, reply, file)
	case dialog.BypassMercenaryHire:
		l.mercenaryHire(live, f, reply, file)
	case dialog.BypassWyvernNoStrider:
		live.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageOnlyRideWyvernFromStrider))
		l.sendFilePage(live, f.ObjectID(), file, reply.HTML, 0)
		live.SendFrame(serverpackets.FrameActionFailed())
	case dialog.BypassWyvernRide:
		l.rideWyvernAtNpc(live, f, reply, file)
	case dialog.BypassAlreadyTrading:
		live.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageAlreadyTrading))
	case dialog.BypassChamberlain:
		return l.chamberlainBypass(live, f, reply.Chamberlain, reply.Standing)
	case dialog.BypassFestival:
		return l.festivalGuideBypass(live, f, reply.Festival)
	case dialog.BypassUnported:
		l.log.Debug().Int("npc_id", f.NpcID()).Str("type", f.Instance.Template.Type).Str("command", command).Msg("bypass: npc dialog command not modeled")
	case dialog.BypassRefused:
	}
	return true
}

// hostileBypass runs command on the hostile NPC h for live, a town guard or
// a friendly monster in the shipped pages: TerritoryStatus shows its
// castle's territory, Quest opens its quest windows, Chat <n> its chat page
// n and Link <path> a datapack page. The rest of a hostile NPC's dialog is
// not modeled and is logged. It reports false when the command aborted, so
// that nothing more is sent.
func (l *GameClientLink) hostileBypass(live *livePlayer, h *npc.Hostile, command string) bool {
	reply := dialog.ParseGeneric(command)
	switch reply.Command {
	case dialog.GenericTerritoryStatus:
		l.showTerritoryStatus(live, h.ObjectID(), h.Instance)
	case dialog.GenericQuest:
		l.questWindow(live, h, command)
	case dialog.GenericChat:
		l.openHostileChat(live, h, reply.Val)
	case dialog.GenericLink:
		l.sendNPCPage(live, h.ObjectID(), reply.Path)
	case dialog.GenericAborted:
		return false
	case dialog.GenericRefused:
	case dialog.GenericOther:
		l.log.Debug().Int("npc_id", h.NpcID()).Str("command", command).Msg("bypass: dialog of a hostile NPC not modeled")
	}
	return true
}

// cpRecovery has arena manager f restore live's CP for its fee: the fee
// taken, then the notice naming live; the NPC casts the restore on its next
// AI tick. A talker short of the fee is told so, and nothing else happens.
func cpRecovery(live *livePlayer, f *npc.Folk) {
	switch f.CPRecovery(live.Character, live.inventoryService()) {
	case npc.CPRecoveryNotEnoughAdena:
		live.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageYouNotEnoughAdena))
	case npc.CPRecoveryPaid:
		live.SendFrame(serverpackets.FrameSystemMessageNumber(serverpackets.SystemMessageS1DisappearedAdena, npc.CPRecoveryFee))
		live.SendFrame(serverpackets.FrameSystemMessageString(serverpackets.SystemMessageS1CPWillBeRestored, live.CharacterName()))
	case npc.CPRecoveryUnpaid:
	}
}

// showTeleportList opens f's list of standard destinations, priced for
// live. An NPC offering none answers nothing of its own.
func (l *GameClientLink) showTeleportList(live *livePlayer, f *npc.Folk) {
	l.showTeleports(live, f.ObjectID(), f.NpcID(), travel.KindStandard)
}

// showTeleports opens the list of the destinations of kind the NPC
// objectID, of template npcID, offers, priced for live; its links become
// the ones live may send back. An NPC offering none sends nothing.
func (l *GameClientLink) showTeleports(live *livePlayer, objectID int32, npcID int, kind travel.Kind) {
	if page, ok := l.gatekeeper.Window(objectID, npcID, kind, live.ObjectID()); ok {
		sendValidatedHTML(live, objectID, page, 0)
	}
}

// departFromNpc carries out trip, a teleport live asked an NPC for: the payment
// messages, then the move, then the trip's own ActionFailed.
func (l *GameClientLink) departFromNpc(live *livePlayer, trip gatekeeper.Trip) {
	for _, n := range trip.Notices {
		switch n := n.(type) {
		case gatekeeper.CastleBesieged:
			live.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageCannotPortVillageInSiege))
		case gatekeeper.NotEnoughAdena:
			live.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageYouNotEnoughAdena))
		case gatekeeper.AdenaSpent:
			live.SendFrame(serverpackets.FrameSystemMessageNumber(serverpackets.SystemMessageS1DisappearedAdena, int32(n.Count)))
		case gatekeeper.NotEnoughItems:
			live.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageNotEnoughItems))
		case gatekeeper.ItemsSpent:
			if n.Count > 1 {
				live.SendFrame(serverpackets.FrameSystemMessageItemNameItemNumber(serverpackets.SystemMessageS2S1Disappeared, n.ItemID, int32(n.Count)))
			} else {
				live.SendFrame(serverpackets.FrameSystemMessageItemName(serverpackets.SystemMessageS1Disappeared, n.ItemID))
			}
		}
	}
	if trip.Depart {
		l.teleportLivePlayer(live, trip.Destination, gatekeeper.ScatterRadius)
	}
	if trip.Release {
		live.SendFrame(serverpackets.FrameActionFailed())
	}
}
