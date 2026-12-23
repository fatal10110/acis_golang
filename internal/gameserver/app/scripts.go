package app

import (
	"context"
	"time"

	"github.com/rs/zerolog"
	"go.uber.org/fx"

	"github.com/fatal10110/acis_golang/internal/gameserver/castle"
	"github.com/fatal10110/acis_golang/internal/gameserver/clan"
	"github.com/fatal10110/acis_golang/internal/gameserver/clanhall"
	datacache "github.com/fatal10110/acis_golang/internal/gameserver/data/cache"
	"github.com/fatal10110/acis_golang/internal/gameserver/data/manager"
	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	"github.com/fatal10110/acis_golang/internal/gameserver/killreward"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/questlog"
	"github.com/fatal10110/acis_golang/internal/gameserver/persist"
	"github.com/fatal10110/acis_golang/internal/gameserver/script"
	"github.com/fatal10110/acis_golang/internal/gameserver/script/catalog"
	"github.com/fatal10110/acis_golang/internal/gameserver/script/maker"
	"github.com/fatal10110/acis_golang/internal/gameserver/sevensigns"
	"github.com/fatal10110/acis_golang/internal/gameserver/siege"
	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
	"github.com/fatal10110/acis_golang/internal/gameserver/task"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
	"github.com/fatal10110/acis_golang/shared/commons/rnd"
)

// scripts provides the script engine: the event and rate books, the quest
// journals, the spawner and the environment the script helpers act through,
// the engine queue, the script registry and the makers. Beside it, each
// composition root provides script.EventRules, script.Rates, ScriptSources
// and *cache.HTML: production reads them from its properties files and the
// datapack, the test harness builds them from its options and fixtures.
var scripts = fx.Provide(
	NewJournalStore,
	NewEventBook,
	NewRateBook,
	NewQuestJournals,
	NewScriptSpawner,
	NewScriptEnv,
	NewScriptEngine,
	NewScriptRegistry,
	NewMakers,
)

// ScriptSources are what the script registry is built from: the scripts
// listed, the catalog that holds them and what the registry checks them
// against.
type ScriptSources struct {
	List      []script.Listing
	Catalog   script.Catalog
	HandleOps map[string]script.HandleOps
	// KindOf returns the kind of an NPC template, false for an id with
	// none.
	KindOf func(npcID int32) (script.NPCKind, bool)
	// Heard, when set, is told of each script event delivered to an NPC's
	// script.
	Heard func(n *script.NPC, eventID, arg1, arg2 int32)
}

// JournalStore is the quest journal rows the journal writer applies writes
// to and the client link reads a player's journal from.
type JournalStore interface {
	script.JournalStore
	ListByOwner(ctx context.Context, ownerID int32) ([]questlog.Row, error)
}

// NewJournalStore returns the quest table as the journal store.
func NewJournalStore(store *gamesql.QuestStore) JournalStore { return store }

// NewEventBook returns the event settings in force, in a book //reload
// config sets whole.
func NewEventBook(rules script.EventRules) *script.EventBook { return script.NewEventBook(rules) }

// NewRateBook returns the quest rates in force, in a book //reload config
// sets whole.
func NewRateBook(rates script.Rates) *script.RateBook { return script.NewRateBook(rates) }

// NewQuestJournals returns the quest journal writer, draining each player's
// journal writes on its persistence lane.
func NewQuestJournals(store JournalStore, worker *persist.Worker, log zerolog.Logger) *script.Quests {
	return script.NewQuests(store, worker, log)
}

// NewScriptSpawner returns the spawner scripts place NPCs with. It is built
// ahead of the NPC population, which binds it before the first NPC spawns.
func NewScriptSpawner(log zerolog.Logger) *script.Spawner {
	return script.NewSpawner(nil, log)
}

// NewScriptEnv returns what the script helpers act through: the quest rates
// of server.properties, the party range and multiple item drop the kill
// rewards read, the item id allocator, the NPC spawner, the shared random
// source, the world the scripts look NPCs up in, the skill and item
// definitions, the in-game clock and the wall clock, the datapack pages a
// script reads, the Seven Signs state, the grand boss wait times, the doors
// scripts open and close, the castles NPCs belong to with their sieges, and
// the clan halls with the siegable halls' sieges, and the clans.
func NewScriptEnv(rewards killreward.Config, journals *script.Quests, ids ObjectIDs, spawner *script.Spawner, state *world.State, data *Data, clock *task.GameClock, html *datacache.HTML, sevenSigns *sevensigns.State, gameplay GameplayConfig, doors *manager.WorldObjects, castles *castle.Manager, sieges *siege.Engine, halls *clanhall.Halls, clans *clan.Service, events *script.EventBook, rates *script.RateBook) *script.Env {
	return &script.Env{
		Quests:       journals,
		Rates:        rates,
		Drops:        rewards.Settings,
		Events:       events,
		NewItemID:    func() (int32, error) { return ids.NextID() },
		Spawner:      spawner,
		Rand:         rnd.Get,
		World:        state,
		Skills:       data.Skills,
		GameHour:     clock.Hour,
		Uptime:       clock.Uptime,
		Now:          time.Now,
		Items:        data.Items,
		Page:         html.Get,
		SevenSigns:   sevenSigns,
		BossWaits:    gameplay.BossWaits,
		Doors:        doors,
		Castles:      castles,
		SiegableHall: data.ClanHalls.Siegable,
		Sieges:       sieges,
		Halls:        halls,
		Clans:        clanTable(clans),
		Zones:        data.Zones,
	}
}

// clanTable is clans' table, none for no clans.
func clanTable(clans *clan.Service) script.Clans {
	if clans == nil {
		return nil
	}
	return clans.Table()
}

// ScriptEngine is the engine queue. The NPC dying hooks and the script
// timers bound to no NPC or player queue run on it.
type ScriptEngine struct{ Queue *sim.Queue }

// NewScriptEngine returns the engine queue, closed on shutdown before the
// persistence worker drains.
func NewScriptEngine(lc fx.Lifecycle, queues Executor) ScriptEngine {
	engine := queues.NewQueue("script-engine")
	lc.Append(fx.Hook{OnStop: func(context.Context) error {
		engine.Close()
		return nil
	}})
	return ScriptEngine{Queue: engine}
}

// NewScriptRegistry builds the script registry from src against the NPC
// templates the boot loaded. Bindings and the seam gate are computed once,
// here, and the registry is never rebuilt: ids that had a template at boot
// keep their bindings across a later //reload npc, ids a reload adds stay
// unbound, and a template whose kind a reload changes is not re-checked by
// the seam gate until restart.
func NewScriptRegistry(src ScriptSources, env *script.Env, engine ScriptEngine, log zerolog.Logger) *script.Registry {
	return script.Build(src.List, src.Catalog, script.Config{KindOf: src.KindOf, Log: log, Env: env, HandleOps: src.HandleOps, Queue: engine.Queue, Heard: src.Heard})
}

// NewMakers returns the maker registry: every npcmaker runs the maker of
// its type, the default maker when its type has none, reads the time of day
// from the game clock, finds the castles and their sieges and the doors,
// draws from the scripts' random source and reads the wall clock the NPC
// population runs on.
func NewMakers(clock *task.GameClock, castles *castle.Manager, sieges *siege.Engine, doors *manager.WorldObjects, log zerolog.Logger) (*script.Makers, error) {
	makers, err := catalog.MakerCatalog()
	if err != nil {
		return nil, err
	}
	world := script.MakerWorld{Night: clock.IsNight, Castles: castles, Sieges: sieges, Doors: doors, Rand: rnd.Get, Now: time.Now}
	return script.NewMakers(makers, maker.Default, world, log), nil
}
