package main

import (
	"context"
	"path/filepath"
	"time"

	"github.com/rs/zerolog"
	"go.uber.org/fx"

	"github.com/fatal10110/acis_golang/internal/gameserver/app"
	"github.com/fatal10110/acis_golang/internal/gameserver/boat"
	"github.com/fatal10110/acis_golang/internal/gameserver/data/manager"
	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	gamexml "github.com/fatal10110/acis_golang/internal/gameserver/data/xml"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/route"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/spawn"
	"github.com/fatal10110/acis_golang/internal/gameserver/network"
	"github.com/fatal10110/acis_golang/internal/gameserver/script"
	"github.com/fatal10110/acis_golang/internal/gameserver/task"
)

// provideBoatRoutes reads the itineraries the boats sail from boot, unless
// AllowBoat turns boats off; the fleet is then empty until //reload boat
// reads the routes.
func provideBoatRoutes(cfg app.ServerConfig, paths app.Paths, log zerolog.Logger) (app.BoatRoutes, error) {
	if !cfg.AllowBoat {
		return nil, nil
	}
	itineraries, err := loadBoatRoutes(paths)
	if err != nil {
		return nil, err
	}
	log.Info().Int("itineraries", len(itineraries)).Msg("boat itineraries loaded")
	return itineraries, nil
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

// provideSpawnList loads the spawnlist XML.
func provideSpawnList(paths app.Paths, gameplay app.GameplayConfig, log zerolog.Logger) (*spawn.Table, error) {
	return gamexml.LoadSpawnlist(filepath.Join(paths.DataRoot, "data", "xml", "spawnlist"), log, gameplay.SpawnMultiplier)
}

// provideNpcs builds the NPC population over the shared graph's parts, with
// the kill rewards reaching parties, raid points, command channels and
// cursed weapons through link.
func provideNpcs(parts app.NpcParts, link *network.GameClientLink, attackStance *task.AttackStance, makers *script.Makers, scripts *script.Registry, spawner *script.Spawner) (*manager.Npcs, error) {
	parts.Rewards.Parties = link
	parts.Rewards.RaidKills = link
	parts.Rewards.Channels = link
	parts.Rewards.CursedWeapons = link
	return app.NewNpcs(parts, app.NpcHost{Link: link, AttackStance: attackStance, Makers: makers, Scripts: scripts, Spawner: spawner})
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
