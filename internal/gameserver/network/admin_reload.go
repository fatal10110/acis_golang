package network

import (
	"context"
	"errors"
	"strings"

	datacache "github.com/fatal10110/acis_golang/internal/gameserver/data/cache"
	"github.com/fatal10110/acis_golang/internal/gameserver/data/manager"
	handleradmin "github.com/fatal10110/acis_golang/internal/gameserver/handler/admin"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/admin"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/buylist"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/door"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/entity"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/item"
	modelmultisell "github.com/fatal10110/acis_golang/internal/gameserver/model/multisell"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/route"
	modelskill "github.com/fatal10110/acis_golang/internal/gameserver/model/skill"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/travel"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/zone"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
)

// DataReloads read anew the data tables //reload names and the spawn list
// //respawnall reloads. Each hook only reads: it returns what its files hold
// now, or an error when they cannot be read, and the link's reload registry
// installs what it read (see newReloadRegistry), so a table that cannot be
// read stays as it was. A nil hook leaves its table as booted, and //reload
// answers its type as having no reload hook.
type DataReloads struct {
	// Admin reads the access levels and admin commands.
	Admin func() (*admin.Data, error)
	// BoatRoutes reads the boat itineraries, which then replace the fleet's.
	BoatRoutes func() ([]route.BoatItinerary, error)
	// Config reads the game server properties files anew into the player
	// settings, which then replace the ones in force. Each read of a
	// setting after the swap sees the reloaded value, the rules of the
	// characters and summons already in the world, the regeneration
	// multipliers every creature's base regeneration takes, the kill reward
	// settings (party loot, the scripts and item creation share their
	// party range and multiple item drop rule, NPC hate randomization
	// their party range), the event settings and quest rates the scripts
	// read, the PvP flag times, the base buff-slot count and drift range
	// of every NPC (those already spawned included), ShowNpcLevel and the
	// enchant, skill, craft and multisell switches included. Every setting
	// outside PlayerConfig keeps its boot value (the calendar systems
	// because they schedule their cycles at boot, the rest, the wyvern ride
	// settings included, because each is read when its service or link is
	// built); the composition root that builds this hook lists them.
	Config func() (PlayerConfig, error)
	// BuyLists reads the buylists, which the merchant then sells from, its
	// limited stock rebuilt from the saved rows.
	BuyLists func() (*buylist.Table, error)
	// Crests reads the crest images of the crest directory dir.
	Crests func(dir string) (*datacache.Crests, error)
	// CursedWeapons reads the cursed weapons, which the link then takes in
	// place of the ones it had.
	CursedWeapons func() (*entity.CursedWeaponTable, error)
	// Doors reads the doors, which then replace the doors in the world.
	Doors func() (*door.Table, error)
	// HTML reads the HTML pages.
	HTML func() (*datacache.HTML, error)
	// Items reads the item templates. Tables that resolved or checked item
	// ids against the templates when they were read (multisells, buylists,
	// NPC drops) are not read again; each has its own reload.
	Items func() (*item.Table, error)
	// Multisells reads the multisell lists.
	Multisells func() (*modelmultisell.Table, error)
	// NPCs reads the NPC templates; NPCs already in the world keep theirs,
	// and so do the respawns of spawns already in place (a spawn's template
	// is fixed when the spawn is built).
	NPCs func() (*npc.Table, error)
	// Skills reads the skill definitions. Tables that resolved or checked
	// skills against them when they were read (NPC templates, cursed
	// weapons, the scheme buffer) are not read again; NPC templates and
	// cursed weapons have their own reload.
	Skills func() (*modelskill.Table, error)
	// WalkerRoutes reads the walker routes and the order they were read in.
	WalkerRoutes func() (route.WalkerRoutes, []route.WalkerKey, error)
	// Teleports reads the gatekeeper destinations, which the link's
	// gatekeeper then holds.
	Teleports func() (travel.TeleportTable, travel.InstantTable, error)
	// SpawnList saves current's database-tracked spawn rows, then reads the
	// spawn list and those rows anew, for //respawnall.
	SpawnList func(ctx context.Context, current *manager.Spawns) (*manager.Spawns, error)
	// Zones reads the zones, set up as at boot, which then replace the ones
	// the server holds.
	Zones func() (*zone.Index, error)
}

// reloadType is one type //reload takes.
type reloadType struct {
	// word names the type: a token naming it starts with word, or equals
	// it when exact is set.
	word  string
	exact bool
	// done is what the game master is told once the type has reloaded.
	done string
}

// reloadTypes are the types //reload takes, in the order //reload
// tests a token against them: the first that matches reloads.
var reloadTypes = []reloadType{
	{word: "admin", done: "Admin data has been reloaded."},
	{word: "announcement", done: "The content of announcements.xml has been reloaded."},
	{word: "boat", done: "Boat have been reloaded."},
	{word: "buylist", done: "Buylists have been reloaded."},
	{word: "config", done: "Configs files have been reloaded."},
	{word: "crest", done: "Crests have been reloaded."},
	{word: "cw", done: "Cursed weapons have been reloaded."},
	{word: "door", done: "Doors instance has been reloaded."},
	{word: "htm", done: "The HTM cache has been reloaded."},
	{word: "item", done: "Items' templates have been reloaded."},
	{word: "multisell", exact: true, done: "The multisell instance has been reloaded."},
	{word: "npc", exact: true, done: "NPCs templates have been reloaded; scripts were not reloaded."},
	{word: "npcwalker", done: "Walking routes have been reloaded."},
	{word: "script", exact: true, done: "Script reload is not supported; scripts load once, at server start."},
	{word: "skill", done: "Skills' XMLs have been reloaded."},
	{word: "teleport", done: "Teleport locations have been reloaded."},
	{word: "zone", done: "Zones have been reloaded."},
}

// reloadUsage is what //reload answers a type it does not take.
var reloadUsage = []string{
	"Usage : //reload <admin|announcement|buylist|config>",
	"Usage : //reload <crest|cw|door|htm|item|multisell|npc>",
	"Usage : //reload <npcwalker|script|skill|teleport|zone>",
}

// adminReload answers //reload <type>...: each type in turn reloads its data
// and tells gm so; a token naming no type answers the usage and the next
// one is read. Without a type, or when a reload fails, the usage is sent and
// the command ends there. A type with no reload hook is logged and answered
// with ActionFailed, as a command with no handler is. The types reload on
// gm's connection goroutine, off gm's queue (deferLookup): they read files
// and the database.
func (l *GameClientLink) adminReload(gm *livePlayer, line string) {
	args := handleradmin.Args(line)
	if len(args) == 0 {
		sendReloadUsage(gm)
		return
	}
	gm.deferLookup(func(ctx context.Context) { l.reloadTokens(ctx, gm, args) })
}

// reloadTokens reloads the types tokens name, in turn, here on gm's
// connection goroutine under ctx. What each tells gm is sent on gm's queue
// once its reload is over, so gm sees what the reload sends before its text
// and the next reload. A type that finishes later (runThen) with tokens
// left after it is waited for here, so gm's next request waits with it.
func (l *GameClientLink) reloadTokens(ctx context.Context, gm *livePlayer, tokens []string) {
	for i, token := range tokens {
		typ, ok := reloadTypeOf(token)
		if !ok {
			onLive(gm, func() { sendReloadUsage(gm) })
			continue
		}
		var err error
		if r := l.reloads[typ.word]; r.runThen != nil {
			over := make(chan struct{})
			err = r.runThen(gm, func() {
				sendText(gm, typ.done)
				close(over)
			})
			if err == nil {
				if i == len(tokens)-1 {
					return
				}
				select {
				case <-over:
					continue
				case <-ctx.Done():
					return
				}
			}
		} else {
			err = r.reload(context.WithoutCancel(ctx))
		}
		stop := false
		onLive(gm, func() {
			switch {
			case errors.Is(err, errNoReloadHook):
				l.log.Warn().Str("type", typ.word).Msg("admin: //reload type has no reload hook")
				gm.SendFrame(serverpackets.FrameActionFailed())
			case err != nil:
				l.log.Error().Err(err).Str("type", typ.word).Msg("admin: //reload failed; the data stays as it was")
				sendReloadUsage(gm)
				stop = true
			default:
				sendText(gm, typ.done)
			}
		})
		if stop {
			return
		}
	}
}

// reloadTypeOf returns the type token names.
func reloadTypeOf(token string) (reloadType, bool) {
	for _, typ := range reloadTypes {
		if token == typ.word || !typ.exact && strings.HasPrefix(token, typ.word) {
			return typ, true
		}
	}
	return reloadType{}, false
}

// sendReloadUsage sends live the //reload usage.
func sendReloadUsage(live *livePlayer) {
	for _, text := range reloadUsage {
		sendText(live, text)
	}
}
