package network

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/announcement"
	"github.com/fatal10110/acis_golang/internal/gameserver/bbs"
	"github.com/fatal10110/acis_golang/internal/gameserver/castle"
	"github.com/fatal10110/acis_golang/internal/gameserver/clan"
	"github.com/fatal10110/acis_golang/internal/gameserver/clanhall"
	"github.com/fatal10110/acis_golang/internal/gameserver/craft"
	"github.com/fatal10110/acis_golang/internal/gameserver/fence"
	"github.com/fatal10110/acis_golang/internal/gameserver/festival"
	"github.com/fatal10110/acis_golang/internal/gameserver/fishchamp"
	"github.com/fatal10110/acis_golang/internal/gameserver/gatekeeper"
	invops "github.com/fatal10110/acis_golang/internal/gameserver/inventory"
	"github.com/fatal10110/acis_golang/internal/gameserver/lottery"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	castledata "github.com/fatal10110/acis_golang/internal/gameserver/model/residence/castle"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/zone"
	"github.com/fatal10110/acis_golang/internal/gameserver/multisell"
	"github.com/fatal10110/acis_golang/internal/gameserver/playersave"
	"github.com/fatal10110/acis_golang/internal/gameserver/request"
	"github.com/fatal10110/acis_golang/internal/gameserver/schemebuffer"
	"github.com/fatal10110/acis_golang/internal/gameserver/script"
	"github.com/fatal10110/acis_golang/internal/gameserver/sevensigns"
	"github.com/fatal10110/acis_golang/internal/gameserver/siege"
	skillstate "github.com/fatal10110/acis_golang/internal/gameserver/skill"
	"github.com/fatal10110/acis_golang/internal/gameserver/skill/effect"
	"github.com/fatal10110/acis_golang/internal/gameserver/social/petition"
	"github.com/fatal10110/acis_golang/internal/gameserver/social/relation"
	"github.com/fatal10110/acis_golang/internal/gameserver/symbolmaker"
	"github.com/fatal10110/acis_golang/internal/gameserver/task"
	"github.com/fatal10110/acis_golang/internal/gameserver/wedding"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
	"github.com/fatal10110/acis_golang/shared/geo/engine"
)

// newBareGameClientLink builds a link through NewGameClientLink from cfg,
// filling in the queues and effect activity the constructor requires when
// cfg leaves them out, and an in-memory stand-in with no store for each
// required domain service cfg leaves out.
func newBareGameClientLink(t *testing.T, cfg GameClientLinkConfig) *GameClientLink {
	t.Helper()
	fillBareConfig(t, &cfg)
	link, err := NewGameClientLink(cfg)
	if err != nil {
		t.Fatalf("new game client link: %v", err)
	}
	return link
}

// fillBareConfig fills in what newBareGameClientLink adds to cfg.
func fillBareConfig(t *testing.T, cfg *GameClientLinkConfig) {
	t.Helper()
	if cfg.Queues == nil {
		cfg.Queues = testQueues(t)
	}
	if cfg.Effects.Activity == nil {
		cfg.Effects.Activity = task.NewEffects()
	}
	if cfg.World == nil {
		cfg.World = world.New()
	}
	if cfg.Relations == nil {
		cfg.Relations = relation.NewManager(nil)
	}
	if cfg.Petitions == nil {
		cfg.Petitions = petition.NewManager(petition.DefaultConfig(), nil, nil, nil, nil)
	}
	if cfg.Forums == nil {
		cfg.Forums = bbs.NewForums(nil, nil, cfg.Log)
	}
	if cfg.Favorites == nil {
		cfg.Favorites = bbs.NewFavorites(nil, nil, cfg.Log)
	}
	if cfg.SchemeBuffer == nil {
		cfg.SchemeBuffer = schemebuffer.New(schemebuffer.DefaultConfig(), nil, nil)
	}
	if cfg.Wedding == nil {
		ids, _ := cfg.IDs.(wedding.IDs)
		cfg.Wedding = wedding.NewManager(wedding.DefaultConfig(), ids, nil, time.Now)
	}
	if cfg.FishingChampionship == nil {
		cfg.FishingChampionship = fishchamp.New(fishchamp.Config{}, nil, nil, cfg.Queues.NewQueue("fishchamp"), cfg.Log)
	}
	if cfg.Lottery == nil {
		cfg.Lottery = lottery.New(lottery.DefaultConfig(), nil, nil, nil, cfg.Queues.NewQueue("lottery"), cfg.Log)
	}
	if cfg.Announcements == nil {
		cfg.Announcements = announcement.NewRegistry(nil, NewAnnouncer(cfg.World), cfg.Log, cfg.Queues.NewQueue("announcements"))
	}
	if cfg.Fences == nil {
		cfg.Fences = fence.NewManager(engine.New(), cfg.World, cfg.IDs)
	}
	if cfg.Clans == nil {
		cfg.Clans = clan.NewService(nil, nil, nil, cfg.IDs, clan.DefaultConfig(), nil, cfg.Log)
	}
	fillPlayerCollaborators(t, cfg)
	fillRequestServices(cfg)
	if cfg.PlayerSaves == nil {
		cfg.PlayerSaves = &playersave.Service{
			Roster: cfg.Roster, Skills: cfg.Skills, Held: cfg.CharacterSaves, Pets: cfg.Summoning.Store,
			Items: cfg.Belongings.ItemInstances, Shortcuts: cfg.Belongings.Shortcuts, Hennas: cfg.Belongings.Hennas,
			RecipeBooks: cfg.Belongings.RecipeBooks, Lanes: cfg.Persist, Log: cfg.Log,
		}
	}
}

// fillPlayerCollaborators gives cfg a stand-in for each service its players
// live on that cfg leaves out: open terrain with no zone, NPC template,
// skill, script or castle, and calendars that never started.
func fillPlayerCollaborators(t *testing.T, cfg *GameClientLinkConfig) {
	t.Helper()
	if cfg.Geo == nil {
		cfg.Geo = testGeo{}
	}
	if cfg.Zones == nil {
		cfg.Zones = zone.NewIndex()
	}
	if cfg.NPCs == nil {
		cfg.NPCs = npc.NewTable(nil)
	}
	if cfg.Skills == nil {
		cfg.Skills = skillstate.NewPersistence(nil, skillTable())
	}
	if cfg.Levels == nil {
		levels, err := player.NewLevelTable(map[int]player.Level{1: {}})
		if err != nil {
			t.Fatalf("new level table: %v", err)
		}
		cfg.Levels = levels
	}
	if cfg.Scripts == nil {
		cfg.Scripts = script.Build(nil, script.Catalog{}, script.Config{})
	}
	if cfg.Sieges == nil {
		clans := cfg.Clans.Table()
		cfg.Sieges = siege.New(siege.DefaultConfig(), castle.NewManager(&castledata.Table{}, clans, nil, nil, cfg.Log), clans, nil, nil, nil, cfg.Log)
	}
	if cfg.SevenSigns == nil {
		cfg.SevenSigns = sevensigns.NewState(staticSevenSignsStore{}, nil, cfg.Log, nil, nil, nil, nil)
	}
	if cfg.Festival == nil {
		cfg.Festival = festival.New(festival.DefaultConfig(), nil, cfg.SevenSigns, cfg.Log, nil, nil, nil, nil)
	}
	if cfg.ClanHallFunctions == nil {
		cfg.ClanHallFunctions = clanhall.New(nil, nil, nil, nil, nil, cfg.Log)
	}
}

// fillRequestServices gives cfg each service its players' requests run on
// that cfg leaves out, over cfg's own settings and ids and no recipe,
// symbol or destination.
func fillRequestServices(cfg *GameClientLinkConfig) {
	ids := cfg.IDs
	nextID := func() (int32, error) {
		if ids == nil {
			return 0, errors.New("no object id allocator")
		}
		return ids.NextID()
	}
	if cfg.Inventory == nil {
		cfg.Inventory = invops.NewService(ids)
	}
	if cfg.Trades == nil {
		cfg.Trades = request.NewBook(nil)
	}
	if cfg.Parties == nil {
		cfg.Parties = NewParties(nil)
	}
	if cfg.Duels == nil {
		cfg.Duels = NewDuels()
	}
	if cfg.Craft == nil {
		cfg.Craft = craft.NewService(nil, cfg.Inventory, !cfg.PlayerConfig.CraftingDisabled, nextID, nil)
	}
	if cfg.Symbols == nil {
		cfg.Symbols = symbolmaker.NewService(cfg.Belongings.HennaTable, cfg.Inventory, nextID)
	}
	if cfg.Gatekeeper == nil {
		cfg.Gatekeeper = gatekeeper.NewService(nil, nil, cfg.Inventory, false, nil)
	}
	if cfg.Multisell == nil {
		cfg.Multisell = multisell.NewService(cfg.Multisells, cfg.Inventory, cfg.PlayerConfig.KeepMaintainedIngredients, nextID, cfg.Clans)
	}
}

// TestNewGameClientLinkRequiresPlayerServices pins that a server composed
// without one of the services its players live on refuses to build, naming
// it, instead of running with that service's rules off.
func TestNewGameClientLinkRequiresPlayerServices(t *testing.T) {
	for _, name := range []string{
		"World", "Geo", "Zones", "NPCs", "Skills", "Levels", "Scripts",
		"Sieges", "SevenSigns", "Festival", "ClanHallFunctions",
		"Inventory", "Trades", "Parties", "Duels", "Craft", "Symbols", "Gatekeeper", "Multisell",
	} {
		t.Run(name, func(t *testing.T) {
			var cfg GameClientLinkConfig
			fillBareConfig(t, &cfg)
			reflect.ValueOf(&cfg).Elem().FieldByName(name).SetZero()
			_, err := NewGameClientLink(cfg)
			if want := "network: GameClientLinkConfig." + name + " is required"; err == nil || err.Error() != want {
				t.Fatalf("NewGameClientLink() error = %v, want %q", err, want)
			}
		})
	}
}

// TestNewGameClientLinkRequiresServices pins that the link builds no
// stand-in of its own: a config leaving out a domain service is refused,
// naming it.
func TestNewGameClientLinkRequiresServices(t *testing.T) {
	cfg := GameClientLinkConfig{Queues: testQueues(t), Effects: effect.Env{Activity: task.NewEffects()}}
	_, err := NewGameClientLink(cfg)
	if err == nil || err.Error() != "network: GameClientLinkConfig.Relations is required" {
		t.Fatalf("NewGameClientLink() error = %v, want missing Relations", err)
	}
}
