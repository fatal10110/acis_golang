package network

import (
	"strconv"
	"strings"

	handleradmin "github.com/fatal10110/acis_golang/internal/gameserver/handler/admin"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/admin"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/clientpackets"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
)

// adminCommand runs one administrator command for gm on gm's queue. line
// is the whole command, its admin_ word first.
type adminCommand func(l *GameClientLink, gm *livePlayer, line string)

// adminCommands maps every admin_ command word with a handler, matched
// exactly, to that handler. A word the command table defines but no entry
// here claims, such as an operator-added command row, has no handler.
var adminCommands = map[string]adminCommand{
	"admin_admin":        (*GameClientLink).adminMainPage,
	"admin_camera":       (*GameClientLink).adminCamera,
	"admin_polymorph":    (*GameClientLink).adminPolymorph,
	"admin_gmlist":       (*GameClientLink).adminToggleGMList,
	"admin_link":         (*GameClientLink).adminLink,
	"admin_msg":          (*GameClientLink).adminSystemMessage,
	"admin_tele":         (*GameClientLink).adminTeleport,
	"admin_teleport":     (*GameClientLink).adminTeleport,
	"admin_teleportto":   (*GameClientLink).adminTeleport,
	"admin_recall":       (*GameClientLink).adminTeleport,
	"admin_sendhome":     (*GameClientLink).adminTeleport,
	"admin_instant_move": (*GameClientLink).adminTeleport,
	"admin_kick":         (*GameClientLink).adminKick,
	"admin_enchant":      (*GameClientLink).adminEnchant,
	"admin_set":          (*GameClientLink).adminSet,
	"admin_gmoff":        (*GameClientLink).adminGMOff,
	"admin_ban":          (*GameClientLink).adminBan,
	"admin_unban":        (*GameClientLink).adminUnban,
	"admin_jail":         (*GameClientLink).adminJail,
	"admin_unjail":       (*GameClientLink).adminUnjail,
	"admin_atmosphere":   (*GameClientLink).adminAtmosphere,
	"admin_hide":         (*GameClientLink).adminHide,
	"admin_invul":        (*GameClientLink).adminInvul,
	"admin_para":         (*GameClientLink).adminPara,
	"admin_skill":        (*GameClientLink).adminSkill,
	"admin_clan_skill":   (*GameClientLink).adminClanSkill,
	"admin_pledge":       (*GameClientLink).adminPledge,
	"admin_help":         (*GameClientLink).adminHelp,

	// Spawns; see admin_spawn.go and admin_spawn_all.go.
	"admin_spawn":       (*GameClientLink).adminSpawn,
	"admin_delete":      (*GameClientLink).adminDelete,
	"admin_list_spawns": (*GameClientLink).adminListSpawns,
	"admin_unspawnall":  (*GameClientLink).adminUnspawnAll,
	"admin_respawnall":  (*GameClientLink).adminRespawnAll,

	// Data reloads; see admin_reload.go.
	"admin_reload": (*GameClientLink).adminReload,

	// Cursed weapons; see admin_cursed.go.
	"admin_cw": (*GameClientLink).adminCursedWeapons,

	// Mounts and summons; see admin_summon.go.
	"admin_ride":     (*GameClientLink).adminRide,
	"admin_unride":   (*GameClientLink).adminUnride,
	"admin_unsummon": (*GameClientLink).adminUnsummon,
	"admin_summon":   (*GameClientLink).adminSummon,

	// Fences; see admin_fence.go.
	"admin_spawnfence":  (*GameClientLink).adminSpawnFence,
	"admin_deletefence": (*GameClientLink).adminDeleteFence,
	"admin_listfence":   (*GameClientLink).adminListFence,

	// Petitions; see admin_petition.go.
	"admin_petition":      (*GameClientLink).adminPetition,
	"admin_force_peti":    (*GameClientLink).adminForcePetition,
	"admin_add_peti_chat": (*GameClientLink).adminPetitionChat,

	// Character pages and edits; see admin_editchar.go and admin_set.go.
	"admin_debug":      (*GameClientLink).adminDebug,
	"admin_info":       (*GameClientLink).adminInfo,
	"admin_party_info": (*GameClientLink).adminPartyInfo,
	"admin_remove":     (*GameClientLink).adminRemove,

	// Castles and sieges; see admin_castle.go and admin_siege.go.
	"admin_castle": (*GameClientLink).adminCastle,
	"admin_siege":  (*GameClientLink).adminSiege,

	// Clan halls; see admin_clanhall.go.
	"admin_ch": (*GameClientLink).adminClanHall,

	// Manor; see admin_manor.go.
	"admin_manor": (*GameClientLink).adminManor,

	// GM shop and item creation; see admin_buy.go and admin_item.go.
	"admin_buy":  (*GameClientLink).adminBuy,
	"admin_item": (*GameClientLink).adminItem,
	"admin_give": (*GameClientLink).adminGive,

	// Zone panel and debug drawings; see admin_zone.go and admin_show.go.
	"admin_show": (*GameClientLink).adminShow,
	"admin_zone": (*GameClientLink).adminZone,

	// Geodata and path finding probes; see admin_geo.go.
	"admin_geo":  (*GameClientLink).adminGeo,
	"admin_path": (*GameClientLink).adminPath,

	// Npcmakers and their territories; see admin_maker.go.
	"admin_maker":         (*GameClientLink).adminMaker,
	"admin_terr":          (*GameClientLink).adminTerritory,
	"admin_spawn_event":   (*GameClientLink).adminSpawnEvent,
	"admin_despawn_event": (*GameClientLink).adminDespawnEvent,

	// Creature vitals, doors and remote targeting; see admin_manage.go,
	// admin_door.go and admin_target.go.
	"admin_cancel": (*GameClientLink).adminCancel,
	"admin_heal":   (*GameClientLink).adminHeal,
	"admin_kill":   (*GameClientLink).adminKill,
	"admin_res":    (*GameClientLink).adminRes,
	"admin_open":   (*GameClientLink).adminOpen,
	"admin_close":  (*GameClientLink).adminClose,
	"admin_target": (*GameClientLink).adminTarget,

	// Effects and sounds; see admin_effects.go and admin_effect_page.go.
	"admin_abnormal":   (*GameClientLink).adminAbnormal,
	"admin_earthquake": (*GameClientLink).adminEarthquake,
	"admin_effect":     (*GameClientLink).adminEffect,
	"admin_gmspeed":    (*GameClientLink).adminGMSpeed,
	"admin_jukebox":    (*GameClientLink).adminJukebox,
	"admin_play_sound": (*GameClientLink).adminPlaySound,
	"admin_social":     (*GameClientLink).adminSocial,
	"admin_undying":    (*GameClientLink).adminUndying,

	// Olympiad and heroes; see admin_olympiad.go.
	"admin_endoly":  (*GameClientLink).adminEndOlympiad,
	"admin_sethero": (*GameClientLink).adminSetHero,

	// Announcements; see admin_announce.go.
	"admin_announce": (*GameClientLink).adminAnnounce,
	"admin_ann":      (*GameClientLink).adminAnnounceText,
	"admin_say":      (*GameClientLink).adminAnnounceText,
	"admin_gmchat":   (*GameClientLink).adminGMChat,

	// Server maintenance; see admin_server.go.
	"admin_server": (*GameClientLink).adminServer,

	// Lookups and tools; see admin_find.go, admin_knownlist.go,
	// admin_bookmark.go, admin_movie.go and admin_testcmd.go.
	"admin_find":      (*GameClientLink).adminFind,
	"admin_knownlist": (*GameClientLink).adminKnownlist,
	"admin_bk":        (*GameClientLink).adminBookmark,
	"admin_delbk":     (*GameClientLink).adminDeleteBookmark,
	"admin_movie":     (*GameClientLink).adminMovie,
	"admin_sequence":  (*GameClientLink).adminSequence,
	"admin_test":      (*GameClientLink).adminTest,
}

// adminEntry is one of the two ways a command reaches the server; they
// differ only in the refusal they answer and log.
type adminEntry struct {
	refusal string
	logText string
}

var (
	// adminBypassEntry is a clicked admin_ link.
	adminBypassEntry = adminEntry{
		refusal: "You don't have the access rights to use this command.",
		logText: "tried to use an admin command without proper access level",
	}
	// adminChatEntry is a "//command" typed in chat.
	adminChatEntry = adminEntry{
		refusal: "You don't have the access right to use this command.",
		logText: "tried to use an admin command without access to it",
	}
)

// bypassAdmin runs a clicked admin_ link. Its word is the command up to
// its first space. Like an npc_ link, it must be one the last validated
// page offered: any other is dropped silently, so a link planted in text
// a player wrote, or a forged packet, runs nothing. A "//command" typed in
// chat takes no page.
func (l *GameClientLink) bypassAdmin(live *livePlayer, command string) {
	if !live.bypasses.allows(command) {
		return
	}
	word, _, _ := strings.Cut(command, " ")
	l.runAdminCommand(live, adminBypassEntry, word, command, command)
}

// sendBypassBuildCmd runs a "//command" typed in chat: the text is trimmed,
// its first word prefixed with admin_ names the command, and the handler
// gets the whole text so prefixed.
func (l *GameClientLink) sendBypassBuildCmd(live *livePlayer, req clientpackets.SendBypassBuildCmd) {
	if live == nil {
		return
	}
	text := strings.TrimFunc(req.Command, isCtrlOrSpace)
	word, _, _ := strings.Cut(text, " ")
	l.runAdminCommand(live, adminChatEntry, "admin_"+word, "admin_"+text, text)
}

// runAdminCommand runs the command word names for gm, line being the whole
// command and audited the text the audit log records.
//
// A word no handler claims and the command table does not define is unknown:
// a game master is told so, anyone else gets nothing, and neither leaves a
// client action pending. A known command checks gm's access level first,
// then is audited, then runs.
func (l *GameClientLink) runAdminCommand(gm *livePlayer, entry adminEntry, word, line, audited string) {
	run, ported := adminCommands[word]
	if !ported && !l.admin.Defines(word) {
		if gm.accessLevel().IsGM {
			sendText(gm, "The command "+strings.TrimPrefix(word, "admin_")+" doesn't exist.")
		}
		return
	}
	if !l.adminAllowed(word, line, gm.accessLevel()) {
		if !l.admin.Defines(word) {
			l.log.Warn().Str("command", word).Msg("admin: no rights defined for admin command")
		}
		sendText(gm, entry.refusal)
		l.log.Warn().Str("player", gm.CharacterName()).Str("command", word).Msg("admin: " + entry.logText)
		return
	}
	l.gmAudit.Info().Msgf("%s [%d] used '%s' command on: %s", gm.CharacterName(), gm.ObjectID(), audited, trackedName(gm.Target()))
	if !ported {
		l.log.Warn().Str("command", word).Msg("admin: no handler for admin command")
		gm.SendFrame(serverpackets.FrameActionFailed())
		return
	}
	run(l, gm, line)
}

// adminAllowed reports whether access has the rights to the command word
// names, line being the whole command. //set access answers to its own
// command word, admin_set_access, not to admin_set alone (parity exception
// #5155); see adminSetAccessCommand.
func (l *GameClientLink) adminAllowed(word, line string, access admin.AccessLevel) bool {
	if word == "admin_set" {
		if args := handleradmin.Args(line); len(args) > 0 && args[0] == "access" {
			return l.admin.HasAccessOr(adminSetAccessCommand, word, access)
		}
	}
	return l.admin.HasAccess(word, access)
}

// trackedName names obj for the audit log, "none" without one.
func trackedName(obj world.Tracked) string {
	switch o := obj.(type) {
	case nil:
		return "none"
	case interface{ CharacterName() string }:
		return o.CharacterName()
	default:
		return strconv.Itoa(int(obj.ObjectID()))
	}
}

// sendText sends live a plain-text system message.
func sendText(live *livePlayer, text string) {
	live.SendFrame(serverpackets.FrameSystemMessageString(serverpackets.SystemMessageS1, text))
}

// sendAdminFile opens the admin panel page name, the missing-page notice
// when there is none.
func (l *GameClientLink) sendAdminFile(live *livePlayer, name string) {
	l.sendValidatedFile(live, 0, adminFile(name), l.adminPage(name, false), 0)
}

// adminTargetPlayer resolves the player a command acts on: gm's selected
// player, else gm itself when orSelf is set.
func adminTargetPlayer(gm *livePlayer, orSelf bool) *livePlayer {
	if target, ok := gm.Target().(*livePlayer); ok {
		return target
	}
	if orSelf {
		return gm
	}
	return nil
}

// adminNamedPlayer resolves the online player called name, else what
// adminTargetPlayer resolves.
func (l *GameClientLink) adminNamedPlayer(gm *livePlayer, name string, orSelf bool) *livePlayer {
	if p, ok := l.livePlayerByName(name); ok {
		return p
	}
	return adminTargetPlayer(gm, orSelf)
}

// onPlayer runs fn for target on target's queue: at once when target is gm,
// whose queue the command already runs on, else posted there. It reports
// whether fn was posted: a target that left the world meanwhile drops it.
// A posted fn that finds target leaving the world does not run either, so
// no admin action reaches a departed player; see onPlayerOr.
func onPlayer(gm, target *livePlayer, fn func()) bool {
	return onPlayerOr(gm, target, fn, nil)
}

// onPlayerOr is onPlayer running left, when given, wherever fn does not run
// because target has begun leaving the world: on target's queue, once the
// detach that marked it has queued its saves, or on the calling goroutine
// when target's queue, closed after those saves, refuses the post. A write
// left makes so lands after the character's logout saves, and state fn
// would have released is released.
func onPlayerOr(gm, target *livePlayer, fn, left func()) bool {
	if target == gm {
		fn()
		return true
	}
	posted := postLive(target, func() {
		if target.detached() {
			if left != nil {
				left()
			}
			return
		}
		fn()
	})
	if !posted && left != nil {
		left()
	}
	return posted
}
