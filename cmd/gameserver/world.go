package main

import (
	"context"
	"path/filepath"
	"time"

	"github.com/fatal10110/acis_golang/internal/commons/idfactory"
	"github.com/fatal10110/acis_golang/internal/gameserver/app"
	"github.com/fatal10110/acis_golang/internal/gameserver/boat"
	"github.com/fatal10110/acis_golang/internal/gameserver/data/manager"
	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	gamexml "github.com/fatal10110/acis_golang/internal/gameserver/data/xml"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/move"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/route"
	"github.com/fatal10110/acis_golang/internal/gameserver/network"
	"github.com/fatal10110/acis_golang/internal/gameserver/persist"
	"github.com/fatal10110/acis_golang/internal/gameserver/script"
	"github.com/fatal10110/acis_golang/internal/gameserver/sevensigns"
	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
	"github.com/fatal10110/acis_golang/internal/gameserver/skill/effect"
	"github.com/fatal10110/acis_golang/internal/gameserver/task"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
	"github.com/rs/zerolog"
	"go.uber.org/fx"
)

func provideRoster(cfg app.ServerConfig, data *app.Data, characters *gamesql.CharacterStore, items *gamesql.ItemStore, shortcuts *gamesql.ShortcutStore, subclasses *gamesql.SubclassStore, ids *idfactory.Allocator, log zerolog.Logger) *manager.Roster {
	roster := manager.NewRoster(characters, data.Players, data.Items, data.NPCs, ids, cfg.CharacterDeleteAfter, time.Now)
	roster.SetSubclasses(subclasses)
	roster.SetAccessLevels(data.Admin, log)
	return roster
}

// provideWorldObjects spawns every door and static object template into
// state at boot, applying closed doors to geodata immediately, and wires the
// door-timer task's late-bound hook to it — manager.WorldObjects needs
// *task.Door to schedule timers with, so that task's own effects can only
// point back at WorldObjects after it exists. The doors' defences read the
// Seal of Strife from sevenSigns.
func provideWorldObjects(data *app.Data, ids *idfactory.Allocator, state *world.State, doorTimers *task.Door, doorHooks *doorTimerEffects, doorRegen *task.DoorRegen, sevenSigns *sevensigns.State, log zerolog.Logger) (*manager.WorldObjects, error) {
	objs, err := manager.NewWorldObjects(data.Doors, data.Statics, ids, data.Geo, state, doorTimers, doorRegen, network.DoorSinks(state), log)
	if err != nil {
		return nil, err
	}
	objs.SetStrife(sevenSigns)
	doorHooks.SetHook(objs.SetDoorOpen)
	return objs, nil
}

// provideBoats spawns one scheduled boat per boatRoutes.xml itinerary, unless
// AllowBoat turns boats off; the fleet is then empty until //reload boat
// reads the routes.
func provideBoats(cfg app.ServerConfig, paths app.Paths, ids *idfactory.Allocator, state *world.State, log zerolog.Logger) (*boat.Fleet, error) {
	if !cfg.AllowBoat {
		return boat.New(nil, ids, state, network.BoatSinks(state))
	}
	itineraries, err := loadBoatRoutes(paths)
	if err != nil {
		return nil, err
	}
	fleet, err := boat.New(itineraries, ids, state, network.BoatSinks(state))
	if err != nil {
		return nil, err
	}
	log.Info().Int("itineraries", len(itineraries)).Msg("boat itineraries loaded")
	return fleet, nil
}

// loadBoatRoutes reads the boat itineraries of boatRoutes.xml.
func loadBoatRoutes(paths app.Paths) ([]route.BoatItinerary, error) {
	return gamexml.LoadBoatRoutes(filepath.Join(paths.DataRoot, "data", "xml", "boatRoutes.xml"))
}

// startBoats runs the boats' schedules and movement while the server runs,
// an empty fleet's too: //reload boat may launch it.
func startBoats(lc fx.Lifecycle, fleet *boat.Fleet, log zerolog.Logger) {
	startTicker(lc, log, fleet.Start)
}

func startWorldObjects(objs *manager.WorldObjects, log zerolog.Logger) {
	log.Info().Int("doors", len(objs.Doors())).Int("static_objects", len(objs.StaticObjects())).Msg("world objects spawned")
}

// provideSpawns loads the spawnlist XML and restores dynamic spawn_data
// rows from store, which persists their state back at shutdown. A row's
// death, respawn deadline and db value changes are written as they happen,
// on the persistence worker.
func provideSpawns(ctx app.BootContext, paths app.Paths, store *gamesql.SpawnStore, worker *persist.Worker, log zerolog.Logger, gameplay app.GameplayConfig) (*manager.Spawns, error) {
	dir := filepath.Join(paths.DataRoot, "data", "xml", "spawnlist")
	spawns, err := manager.LoadSpawns(ctx, dir, store, log, gameplay.SpawnMultiplier)
	if err != nil {
		return nil, err
	}
	spawns.WriteRows(store, worker, log)
	log.Info().
		Int("spawn_makers", spawns.Table().MakerCount()).
		Int("spawn_entries", spawns.Table().SpawnCount()).
		Int("persisted_spawn_rows", spawns.StateCount()).
		Msg("spawn list loaded")
	return spawns, nil
}

// provideNpcs builds the NPC population, wires the decay/respawn tasks'
// late-bound hooks, the script spawner and the link to it — manager.Npcs needs *task.Decay and
// *task.Respawn to register actors with, so those tasks' own effects can
// only point back at Npcs after it exists — and only then instantiates
// every "on start" spawn entry into state: each NPC's created script hooks
// run as it spawns, against a population already wired.
func provideNpcs(spawns *manager.Spawns, data *app.Data, state *world.State, ids *idfactory.Allocator, decay *task.Decay, decayHooks *worldDecayEffects, respawnTask *task.Respawn, respawnHooks *npcRespawnEffects, ai *task.AI, positions *task.PositionUpdates, ground *task.GroundItems, rewards manager.KillRewardConfig, gameplay app.GameplayConfig, log zerolog.Logger, walker *task.Walker, link *network.GameClientLink, attackStance *task.AttackStance, effects effect.Env, pool *sim.Pool, makers *script.Makers, scripts *script.Registry, spawner *script.Spawner) (*manager.Npcs, error) {
	rewards.Parties = link
	rewards.RaidKills = link
	rewards.Channels = link
	rewards.CursedWeapons = link
	npcs, err := manager.NewNpcs(manager.NpcsConfig{
		Spawns:              spawns,
		Templates:           data.NPCs,
		Geo:                 move.NewGeo(data.Geo, data.Finder),
		World:               state,
		IDs:                 ids,
		Decay:               decay,
		Respawn:             respawnTask,
		AI:                  ai,
		Positions:           positions,
		Items:               data.Items,
		Ground:              ground,
		Rewards:             rewards,
		Now:                 time.Now,
		Log:                 log,
		CastDefs:            data.Skills,
		CastEffects:         link.HostileCastEffects(),
		Walker:              walker,
		NewSink:             link.HostileSinks(state, attackStance),
		NewFolkSink:         link.FolkSinks(state, attackStance),
		Limits:              npcLimits(gameplay),
		RandomWalkRate:      gameplay.RandomWalkRate,
		MaxGeoPathFailCount: gameplay.MaxGeoPathFailCount,
		RaidMultipliers:     gameplay.RaidMultipliers,
		AIConfig:            gameplay.NpcAI,
		SpawnEvents:         gameplay.SpawnEvents,
		Effects:             effects,
		Queues:              pool,
		Makers:              makers,
		Scripts:             scripts,
		GroundTaker:         link,
		GuardedSieges:       link.GuardedSiege,
		ResidenceOwners:     link.NPCResidenceOwner,
		HallSupportMagic:    link.HallSupportMagic,
		Regen:               link.PlayerRules(),
		Zones:               data.Zones,
	})
	if err != nil {
		return nil, err
	}
	npcs.SetSpawnTimes(network.SpawnTimes(link))
	decayHooks.SetRespawnHook(npcs.RespawnHook)
	respawnHooks.SetHook(npcs.Respawn)
	spawner.Bind(npcs)
	link.SetNpcSpawns(npcs)
	npcs.SetNoSpawns(gameplay.NoSpawns)
	npcs.SpawnOnStart()
	return npcs, nil
}

func startNpcs(npcs *manager.Npcs, log zerolog.Logger) {
	log.Info().
		Int("live_npcs", npcs.LiveCount()).
		Int("folk_npcs", npcs.FolkCount()).
		Int("deferred_territory_spawns", npcs.DeferredCount()).
		Int("restored_dead_spawns", npcs.RestoredDeadCount()).
		Int("skipped_non_combat_spawns", npcs.SkippedNonCombatCount()).
		Msg("npc spawns loaded")
}

// startNpcPersistence syncs every live database-tracked spawn's current
// HP/position into its spawn.State row and saves spawn_data at shutdown,
// from the spawn list in use (a //respawnall replaces the boot one), once
// the row writes already queued have landed. The
// save runs under its own budget: it stops ahead of the final item flush, and on a
// slow database it would otherwise spend the rest of the stop budget.
func startNpcPersistence(lc fx.Lifecycle, npcs *manager.Npcs, store *gamesql.SpawnStore, log zerolog.Logger) {
	lc.Append(fx.Hook{
		OnStop: func(ctx context.Context) error {
			npcs.SyncPersistedState()
			saveOnStop(ctx, shutdownSaveTimeout, log, "save spawn data", func(ctx context.Context) error {
				spawns := npcs.Spawns()
				if err := spawns.FlushRowWrites(ctx); err != nil {
					return err
				}
				return spawns.Save(ctx, store)
			})
			return nil
		},
	})
}

// saveOnStop runs one shutdown save under at most budget of the stop
// context, and logs a failure rather than returning it: the stop hooks after
// it still have to run.
func saveOnStop(ctx context.Context, budget time.Duration, log zerolog.Logger, what string, save func(context.Context) error) {
	ctx, cancel := context.WithTimeout(ctx, budget)
	defer cancel()
	if err := save(ctx); err != nil {
		log.Warn().Err(err).Msg(what)
	}
}
