// Command gameserver boots the game server process.
package main

import (
	"flag"
	"time"

	"go.uber.org/fx"

	"github.com/fatal10110/acis_golang/internal/gameserver/app"
	"github.com/fatal10110/acis_golang/internal/gameserver/castlemanor"
	"github.com/fatal10110/acis_golang/internal/gameserver/fishchamp"
	"github.com/fatal10110/acis_golang/internal/gameserver/network"
	"github.com/fatal10110/acis_golang/internal/gameserver/olympiad"
	"github.com/fatal10110/acis_golang/internal/gameserver/task"
)

const (
	// shutdownSaveTimeout bounds each single-table save a stop hook runs
	// (spawn_data, items_on_ground), so a slow database spends at most this
	// much of gameServerStopTimeout on it.
	shutdownSaveTimeout = 10 * time.Second
	// debugHTTPStopTimeout bounds the debug listener's graceful stop, so an
	// in-flight profile request cannot hold up the shutdown.
	debugHTTPStopTimeout = 2 * time.Second
	// simPoolStopTimeout bounds the wait for the actor pool's workers to
	// finish their queued, in-memory tasks.
	simPoolStopTimeout = 5 * time.Second
	// gameServerStopSlack covers the stop hooks that neither wait on the
	// database nor on other goroutines' work: in-memory tickers finishing a
	// tick, stopping a timer, closing the logger. Closing the database pool
	// also waits for queries already running, but it is the last database
	// step, so running past the deadline there loses nothing.
	gameServerStopSlack = 5 * time.Second
	// gameServerStopTimeout bounds the whole shutdown sequence. fx runs every
	// stop hook in turn under this one deadline; once it expires fx skips
	// every hook it has not reached, and Run exits the process with any
	// running hook cut off. A step's own detached budget therefore cannot
	// carry it past this deadline, so the deadline is the sum of every
	// step's worst case, in stop order. A slow database then cannot spend
	// the budget before the final item flush and the ground-item save run.
	// TestGameServerStopTimeoutCoversEveryStopStep checks every registered
	// stop hook against this sum.
	gameServerStopTimeout = network.ShutdownCloseGrace + // listener: connections flushing their ServerClose before the rest are force-closed
		network.LivePlayerPersistWait + // listener: each connection's exit waits for its player's saves, in parallel
		debugHTTPStopTimeout +
		shutdownSaveTimeout + // spawn_data
		shutdownSaveTimeout + // character_relations
		shutdownSaveTimeout + // petition, petition_message
		shutdownSaveTimeout + // seven signs stop: a period change under way waiting on its saves
		shutdownSaveTimeout + // seven_signs, seven_signs_status
		simPoolStopTimeout +
		task.ItemInstanceSaveTimeout + // item ticker: its stop cancels an in-flight save, so this is headroom, not task.ItemInstanceTickBudget
		3*task.ItemInstanceSaveTimeout + // drainItemInstances: save, persistence-worker drain, save
		app.PersistCloseTimeout +
		shutdownSaveTimeout + // items_on_ground
		2*olympiad.TaskTimeout + // the Olympiad's queued olympiad_nobles and server_memo writes, then its final save
		shutdownSaveTimeout + // grandboss_list
		shutdownSaveTimeout + // buffer_schemes
		shutdownSaveTimeout + // mods_wedding
		fishchamp.TaskTimeout + shutdownSaveTimeout + // fishing_championship and its server_memo end, behind a save already running
		castlemanor.TaskTimeout + shutdownSaveTimeout + // castle_manor_production and castle_manor_procure, behind a save already running
		shutdownSaveTimeout + // server_memo crash flag, the last save
		gameServerStopSlack
	// gameServerStartTimeout bounds the OnStart phase, which fx runs with one
	// shared context across every hook: sevensigns.State's Restore, clearing the previous shutdown's items_on_ground snapshot
	// (startGroundItems), and the game listener bind. fx's 15s default was
	// sized before any of these touched the database; explicit and separate
	// from app.BootTimeout so this budget can be tuned on its own.
	gameServerStartTimeout = 30 * time.Second
)

func main() {
	zone := setProcessZone()
	paths := parseGameServerFlags()
	newGameServerApp(paths, zone).Run()
}

func parseGameServerFlags() app.Paths {
	var paths app.Paths
	flag.StringVar(&paths.ConfigPath, "config", "config/server.properties", "game server properties file")
	flag.StringVar(&paths.LoggingPath, "logging", "config/logging.properties", "logging properties file")
	flag.StringVar(&paths.PlayersConfigPath, "players-config", "config/players.properties", "player properties file")
	flag.StringVar(&paths.HexIDPath, "hexid", "config/hexid.txt", "game server hexid properties file")
	flag.StringVar(&paths.GeoConfigPath, "geo-config", "config/geoengine.properties", "geoengine properties file")
	flag.StringVar(&paths.GeoCachePath, "geodata-cache", "geodata.cache", "packed geodata cache file, built from the region files when missing or stale; empty loads the region files onto the heap")
	flag.StringVar(&paths.NpcsConfigPath, "npcs-config", "config/npcs.properties", "npc properties file")
	flag.StringVar(&paths.ClansConfigPath, "clans-config", "config/clans.properties", "clan properties file")
	flag.StringVar(&paths.EventsConfigPath, "events-config", "config/events.properties", "events properties file")
	flag.StringVar(&paths.SiegeConfigPath, "siege-config", "config/siege.properties", "siege properties file")
	flag.StringVar(&paths.DataRoot, "data-root", ".", "datapack root containing data/xml")
	flag.StringVar(&paths.LogRoot, "log-root", ".", "root directory for log files")
	flag.StringVar(&paths.DebugAddr, "debug-addr", "", "optional host:port serving pprof and expvar")
	flag.Parse()
	return paths
}

func newGameServerApp(paths app.Paths, zone processZone) *fx.App {
	return fx.New(append([]fx.Option{fx.Supply(zone), fx.Invoke(logProcessZone)}, newGameServerAppOptions(paths)...)...)
}

// newGameServerAppOptions is the fx option list for the game server's
// constructor graph, split out from newGameServerApp so fx.ValidateApp can
// check it resolves without a database (see TestGameServerGraphValidates).
func newGameServerAppOptions(paths app.Paths) []fx.Option {
	return append([]fx.Option{
		fx.StopTimeout(gameServerStopTimeout),
		fx.StartTimeout(gameServerStartTimeout),
	}, append(gameServerProviders(paths),
		fx.Invoke(requireDatabase, clearServerSessionOnStop),
		fx.Invoke(reportConfigKeys),
		fx.Invoke(buildScripts),
		fx.Invoke(startClanDissolutions, startClanHallFunctions, startClanHalls, startSieges, startCastleManor),
		fx.Invoke(startPvPFlags, startGroundItems, startGroundItemPersistence, startPlayerClock, startGameClock, startSevenSigns, startWalker, startWater, startShadowItems, startAutosave, startDecay, startAttackStance, startDoorTask, startDoorRegen, startWorldObjects, startBoats, startRespawnTask, startAI, startPositionUpdates, startInventoryUpdates, startItemInstances, startBuyListRestock, startSimPool, stopSevenSigns, startEffects, startNPCRegen, startNpcs, startObserverTowers, startCastleArtifacts, startNpcPersistence, startRelationPersistence, startPetitionPersistence, startAnnouncements, startHeroes, startOlympiad, startRaidPoints, startCursedWeapons, startBossZones, startSchemeBuffer, startWedding, startLottery, startFishingChampionship, startDerbyTrack, startDebugHTTP, startSchedule, markServerSession, startGameServer),
	)...)
}

// gameServerProviders is the production provider graph: the shared options
// of internal/gameserver/app, which the test harness boots from too, and the
// providers not moved there yet (#4709).
func gameServerProviders(paths app.Paths) []fx.Option {
	return []fx.Option{
		fx.Supply(paths),
		app.Graph,
		fx.Provide(
			loadGameServerProperties,
			loadGameplayConfig,
			loadPvPFlagOptions,
			loadPetConfig,
			loadHexIDProperties,
			gameServerConfigFromLoadedProperties,
			provideGameServerLogger,
			provideGameServerDatabase,
			loadHTMLCache,
			loadCrestCache,
			loadGameData,
			provideIDAllocator,
			loadClanConfig,
			provideClans,
			provideCastles,
			provideSieges,
			provideRoster,
			providePvPFlags,
			provideInventoryUpdates,
			provideItemInstances,
			provideCharacterSaves,
			provideWorldState,
			provideSimPool,
			provideTaskEffects,
			provideGroundItemOptions,
			provideGroundItems,
			provideGameClock,
			provideServerSession,
			provideSevenSignsQueue,
			provideSevenSignsState,
			provideFestival,
			loadSignsPriestConfig,
			provideHeroes,
			provideOlympiad,
			provideRaidPoints,
			provideCursedWeapons,
			provideWalker,
			provideWater,
			provideShadowItems,
			provideAutosave,
			provideDecay,
			provideAttackStance,
			provideDoorTask,
			provideDoorRegen,
			provideWorldObjects,
			provideBoats,
			provideSpawns,
			provideRespawnTask,
			provideAI,
			providePositionUpdates,
			provideEffects,
			provideEffectEnv,
			provideNPCRegen,
			provideKillRewardConfig,
			provideEventBook,
			provideQuestRates,
			provideSpellbookPolicy,
			provideNpcs,
			provideScripts,
			provideScriptEnv,
			provideScriptSpawner,
			provideQuestJournals,
			provideMakers,
			provideLoginLinkState,
			provideLoginStatus,
			provideShutdown,
			provideSkillPersistence,
			providePlayerClock,
			provideMerchant,
			provideRelations,
			providePetitions,
			provideCommunityBoard,
			provideAnnouncements,
			provideSchemeBuffer,
			provideWedding,
			provideLottery,
			provideFishingChampionship,
			provideDerbyTrack,
			provideClanHallFunctions,
			provideClanHalls,
			provideCastleManor,
			provideDataReloads,
			provideGameClientLink,
			provideClientBans,
		),
	}
}
