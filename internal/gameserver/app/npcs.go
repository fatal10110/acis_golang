package app

import (
	"github.com/rs/zerolog"
	"go.uber.org/fx"

	"github.com/fatal10110/acis_golang/internal/gameserver/cursedweapon"
	"github.com/fatal10110/acis_golang/internal/gameserver/data/manager"
	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	"github.com/fatal10110/acis_golang/internal/gameserver/killreward"
	actorcast "github.com/fatal10110/acis_golang/internal/gameserver/model/actor/cast"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/move"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/spawn"
	"github.com/fatal10110/acis_golang/internal/gameserver/network"
	"github.com/fatal10110/acis_golang/internal/gameserver/persist"
	"github.com/fatal10110/acis_golang/internal/gameserver/raidpoint"
	"github.com/fatal10110/acis_golang/internal/gameserver/script"
	"github.com/fatal10110/acis_golang/internal/gameserver/skill/effect"
	"github.com/fatal10110/acis_golang/internal/gameserver/task"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
)

// spawns provides the spawn list, what the NPC population is built over, and
// the population itself, plugged into the client link and the scripts.
var spawns = fx.Provide(
	NewSpawnData,
	NewSpawns,
	NewNpcResources,
	NewNpcHost,
	NewNpcs,
)

// SpawnData is the spawn_data table the database-tracked spawns' rows are
// restored from and written to; a nil Store keeps them in memory only.
type SpawnData struct{ Store *gamesql.SpawnStore }

// NewSpawnData returns the database's spawn_data table.
func NewSpawnData(store *gamesql.SpawnStore) SpawnData { return SpawnData{Store: store} }

// NewSpawns returns the spawn list of table with its dynamic spawn_data
// rows restored. A row's death, respawn deadline and db value changes are
// written as they happen, on the persistence worker.
func NewSpawns(ctx BootContext, table *spawn.Table, data SpawnData, worker *persist.Worker, log zerolog.Logger) (*manager.Spawns, error) {
	var list *manager.Spawns
	if data.Store == nil {
		list = manager.NewSpawns(table, nil)
	} else {
		var err error
		if list, err = manager.RestoreSpawns(ctx, table, data.Store); err != nil {
			return nil, err
		}
		list.WriteRows(data.Store, worker, log)
	}
	log.Info().
		Int("spawn_makers", list.Table().MakerCount()).
		Int("spawn_entries", list.Table().SpawnCount()).
		Int("persisted_spawn_rows", list.StateCount()).
		Msg("spawn list loaded")
	return list, nil
}

// NpcResources are the movement geodata the NPCs walk and the skills they
// cast.
type NpcResources struct {
	Geo    move.Geo
	Skills actorcast.Definitions
}

// NewNpcResources returns the loaded geodata and skills.
func NewNpcResources(data *Data) NpcResources {
	return NpcResources{Geo: move.NewGeo(data.Geo, data.Finder), Skills: data.Skills}
}

// NpcParts are the shared graph's values the NPC population is built over.
type NpcParts struct {
	fx.In

	Spawns       *manager.Spawns
	Data         *Data
	Resources    NpcResources
	State        *world.State
	IDs          ObjectIDs
	DecayHooks   *WorldDecayEffects
	Respawn      *task.Respawn
	RespawnHooks *NpcRespawnEffects
	Positions    *task.PositionUpdates
	Ground       *task.GroundItems
	Walker       *task.Walker
	Effects      effect.Env
	Queues       Executor
	Gameplay     GameplayConfig
	Clocks       Clocks
	Log          zerolog.Logger
}

// NpcHost is the client link, the scripts and the tasks the NPC population
// plugs into. The test harness replaces it with the population it runs.
type NpcHost struct {
	Link         *network.GameClientLink
	AttackStance network.AttackStanceTracker
	Makers       manager.MakerBehaviors
	Scripts      npc.ScriptHooks
	Spawner      *script.Spawner
	AI           *task.AI
	Decay        *task.Decay
	// Rewards are the kill rewards, over the graph's own parties, raid kill
	// credit and cursed weapon drops: none of them goes through the link.
	Rewards killreward.Config
	// Start brings the population up once it is wired: it spawns every "on
	// start" spawn entry, each NPC's created script hooks running as it
	// spawns.
	Start func(*manager.Npcs)
}

// NewNpcHost returns the host of the NPC population over link, with the
// kill rewards reading parties, crediting boss kills through raidKills and
// dropping cursed weapons through cursedDrops, and every "on start" spawn
// entry spawned once the population is wired.
func NewNpcHost(link *network.GameClientLink, parties *network.Parties, raidKills *raidpoint.Kills, cursedDrops *cursedweapon.MonsterDrops, attackStance *task.AttackStance, makers *script.Makers, scripts *script.Registry, spawner *script.Spawner, ai *task.AI, decay *task.Decay, rewards killreward.Config) NpcHost {
	rewards.Parties = parties
	rewards.RaidKills = raidKills
	rewards.Channels = parties
	rewards.CursedWeapons = cursedDrops
	return NpcHost{
		Link: link, AttackStance: attackStance, Makers: makers, Scripts: scripts, Spawner: spawner,
		AI: ai, Decay: decay, Rewards: rewards,
		Start: (*manager.Npcs).SpawnOnStart,
	}
}

// NpcLimits are the NPC limits gameplay gives: the players.properties
// MaxBuffsAmount base buff-slot count and the npcs.properties MaxDriftRange.
func NpcLimits(gameplay GameplayConfig) npc.Limits {
	return npc.Limits{MaxBuffs: gameplay.MaxBuffsAmount, DriftRange: gameplay.MaxDriftRange}
}

// NewNpcs builds the NPC population, wires the decay/respawn tasks'
// late-bound hooks, the script spawner and the link to it (manager.Npcs
// needs *task.Decay and *task.Respawn to register actors with, so those
// tasks' own effects can only point back at Npcs after it exists), and only
// then instantiates every "on start" spawn entry into the world: each NPC's
// created script hooks run as it spawns, against a population already wired.
func NewNpcs(parts NpcParts, host NpcHost) (*manager.Npcs, error) {
	link, gameplay := host.Link, parts.Gameplay
	npcs, err := manager.NewNpcs(manager.NpcsConfig{
		Spawns:              parts.Spawns,
		Templates:           parts.Data.NPCs,
		Geo:                 parts.Resources.Geo,
		World:               parts.State,
		IDs:                 parts.IDs,
		Decay:               host.Decay,
		Respawn:             parts.Respawn,
		AI:                  host.AI,
		Positions:           parts.Positions,
		Items:               parts.Data.Items,
		Ground:              parts.Ground,
		Rewards:             host.Rewards,
		Now:                 parts.Clocks.Respawn,
		Log:                 parts.Log,
		CastDefs:            parts.Resources.Skills,
		CastEffects:         link.HostileCastEffects(),
		Walker:              parts.Walker,
		NewSink:             link.HostileSinks(parts.State, host.AttackStance),
		NewFolkSink:         link.FolkSinks(parts.State, host.AttackStance),
		Limits:              NpcLimits(gameplay),
		RandomWalkRate:      gameplay.RandomWalkRate,
		MaxGeoPathFailCount: gameplay.MaxGeoPathFailCount,
		RaidMultipliers:     gameplay.RaidMultipliers,
		AIConfig:            gameplay.NpcAI,
		SpawnEvents:         gameplay.SpawnEvents,
		Effects:             parts.Effects,
		Queues:              parts.Queues,
		Makers:              host.Makers,
		Scripts:             host.Scripts,
		GroundTaker:         link,
		GuardedSieges:       link.GuardedSiege,
		ResidenceOwners:     link.NPCResidenceOwner,
		HallSupportMagic:    link.HallSupportMagic,
		Regen:               link.PlayerRules(),
		Zones:               parts.Data.Zones,
	})
	if err != nil {
		return nil, err
	}
	npcs.SetSpawnTimes(network.SpawnTimes(link))
	parts.DecayHooks.SetRespawnHook(npcs.RespawnHook)
	parts.RespawnHooks.SetHook(npcs.Respawn)
	host.Spawner.Bind(npcs)
	link.SetNpcSpawns(npcs)
	npcs.SetNoSpawns(gameplay.NoSpawns)
	host.Start(npcs)
	return npcs, nil
}
