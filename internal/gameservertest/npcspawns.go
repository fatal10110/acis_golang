package gameservertest

import (
	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	actorcast "github.com/fatal10110/acis_golang/internal/gameserver/model/actor/cast"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/route"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/spawn"
	"github.com/fatal10110/acis_golang/internal/gameserver/network"
	"github.com/fatal10110/acis_golang/internal/gameserver/script"
	"github.com/fatal10110/acis_golang/internal/gameserver/task"
	"github.com/fatal10110/acis_golang/shared/model/item"
)

// WithNpcSpawns gives the server a live NPC population wired into the link
// the way the game server wires its spawn table's, so the admin spawn
// commands can place NPCs. It is Server.NpcSpawns. At boot it spawns
// makers' on-start NPCs (none when makers is nil), built from the WithNPCs
// templates; none of its tasks tick.
func WithNpcSpawns(makers *spawn.Table) Option {
	return func(o *options) {
		if makers == nil {
			makers = &spawn.Table{}
		}
		o.npcSpawns = makers
	}
}

// WithNpcDropRates is WithNpcSpawns (no makers unless that option names
// some) whose kills, and the admin drop pages, roll drop categories with
// rates.
func WithNpcDropRates(rates item.Rates) Option {
	return func(o *options) {
		if o.npcSpawns == nil {
			o.npcSpawns = &spawn.Table{}
		}
		o.npcDropRates = rates
	}
}

// WithWalkerRoutes gives the WithNpcSpawns population routes as its walker
// route data, walked on the actor queues' clock; by default it has none.
func WithWalkerRoutes(routes route.WalkerRoutes) Option {
	return func(o *options) { o.walkerRoutes = routes }
}

// WithWalkerPath gives the WithNpcSpawns population's route walker path as
// its reachability checks; by default every route node is reachable.
func WithWalkerPath(path task.WalkerPath) Option {
	return func(o *options) { o.walkerPath = path }
}

// WithNpcSpawnSkills gives the WithNpcSpawns population defs as the skills
// its NPCs cast, their effects dispatched through the link's NPC cast seam,
// as the game server gives it the skill data; by default its NPCs cast
// nothing.
func WithNpcSpawnSkills(defs actorcast.Definitions) Option {
	return func(o *options) { o.npcSpawnSkills = defs }
}

// WithSpawnData backs the WithNpcSpawns population's database-tracked
// spawns with the spawn_data table, as the game server does: their rows
// are restored at boot, and Shutdown saves them.
func WithSpawnData() Option {
	return func(o *options) { o.spawnData = true }
}

// WithSpawnDataSeed hands seed the spawn_data store of WithSpawnData before
// the population restores its rows, so a boot can find rows a previous run
// left: a row saved alive, or dead with its respawn ahead.
func WithSpawnDataSeed(seed func(*gamesql.SpawnStore)) Option {
	return func(o *options) { o.seedSpawnData = seed }
}

// WithMakerEventsHeard makes heard told of each script event sent to an
// npcmaker of the WithNpcSpawns population by its name, before the maker's
// script runs, from any goroutine: the maker's name, the event and its two
// arguments.
func WithMakerEventsHeard(heard func(maker, event string, int1, int2 int)) Option {
	return func(o *options) { o.makerHeard = heard }
}

// WithMakers gives the WithNpcSpawns population catalog's makers beside
// the server's own; a type in both runs catalog's.
func WithMakers(catalog script.MakerCatalog) Option {
	return func(o *options) { o.makerCatalog = catalog }
}

// WithDataReloads gives the link the //reload and //respawnall hooks; by
// default it has none.
func WithDataReloads(reloads network.DataReloads) Option {
	return func(o *options) { o.dataReloads = reloads }
}

// WithBossZoneStore wraps the store //reload zone saves the boss zone
// permissions to; wrap gets the database-backed one.
func WithBossZoneStore(wrap func(network.BossZoneStore) network.BossZoneStore) Option {
	return func(o *options) { o.bossZoneStore = wrap }
}

// wrapBossZones is store, wrapped as WithBossZoneStore asked.
func (o *options) wrapBossZones(store network.BossZoneStore) network.BossZoneStore {
	if o.bossZoneStore == nil {
		return store
	}
	return o.bossZoneStore(store)
}
