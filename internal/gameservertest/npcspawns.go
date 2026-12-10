package gameservertest

import (
	"cmp"
	"maps"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/app"
	"github.com/fatal10110/acis_golang/internal/gameserver/castle"
	gamemanager "github.com/fatal10110/acis_golang/internal/gameserver/data/manager"
	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	actorcast "github.com/fatal10110/acis_golang/internal/gameserver/model/actor/cast"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/route"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/spawn"
	"github.com/fatal10110/acis_golang/internal/gameserver/network"
	"github.com/fatal10110/acis_golang/internal/gameserver/script"
	"github.com/fatal10110/acis_golang/internal/gameserver/script/maker"
	"github.com/fatal10110/acis_golang/internal/gameserver/sevensigns"
	"github.com/fatal10110/acis_golang/internal/gameserver/siege"
	"github.com/fatal10110/acis_golang/internal/gameserver/task"
	"github.com/fatal10110/acis_golang/shared/commons/rnd"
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

// npcSpawnDeps are what a live NPC population takes beside the shared
// graph's parts: the scripts it plugs into, and the harness's own choices.
type npcSpawnDeps struct {
	// decay is WithDecay's task; nil keeps the shared graph's.
	decay *task.Decay
	// ai is the shared graph's task where a test drives it; nil gives the
	// population one nothing ticks.
	ai     *task.AI
	queues *queues
	stance network.AttackStanceTracker
	// dropRates are the drop rates the population's kills roll with.
	dropRates item.Rates
	// channels resolves the command channel that wins a raid boss's loot
	// rights, as the link's does.
	channels gamemanager.LootChannels
	// partyRange is the WithPartyRange party range; 0 keeps the shipped
	// one.
	partyRange int
	// sevenSigns is the state the Seven Signs groups follow, and whose
	// period changes swap them.
	sevenSigns *sevensigns.State
	// scripts raises the spawned NPCs' script hooks.
	scripts *script.Registry
	// spawner is the scripts' spawner, bound to the population before the
	// first NPC spawns.
	spawner *script.Spawner
	// rand is the scripts' random source the makers draw from; nil draws
	// at random.
	rand func(n int) int
	// makerCatalog are makers added to the server's own.
	makerCatalog script.MakerCatalog
	// makerHeard is told of the script events sent to the makers by name;
	// nil for none.
	makerHeard func(maker, event string, int1, int2 int)
	// night tells the makers whether it is night in the game world; nil
	// says it is day.
	night func() bool
	// castles and sieges are the castles the makers find by id and their
	// sieges; nil finds none.
	castles *castle.Manager
	sieges  *siege.Engine
	// doors are the doors the makers find by name; nil finds none.
	doors *gamemanager.WorldObjects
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

// bootNpcSpawns builds the WithNpcSpawns population over the shared
// graph's parts and hands it to link. Its kills reward under settings of
// their own (stock exp/sp, WithNpcDropRates' drops, one item per category),
// and only the loot rights reach the link's command channels.
func bootNpcSpawns(t *testing.T, link *network.GameClientLink, parts app.NpcParts, deps npcSpawnDeps) *gamemanager.Npcs {
	t.Helper()
	parts.AI = deps.ai
	if parts.AI == nil {
		parts.AI = task.NewAI(parts.State, parts.Log)
	}
	parts.Decay = cmp.Or(deps.decay, parts.Decay)
	rewards := gamemanager.KillRewardSettings{Rates: deps.dropRates, PartyRange: cmp.Or(deps.partyRange, fixturePartyRange), RateXP: 1, RateSP: 1}
	parts.Rewards = gamemanager.KillRewardConfig{Settings: gamemanager.NewKillRewardBook(rewards), Channels: deps.channels}
	now := time.Now
	if deps.queues.inline != nil {
		now = deps.queues.inline.Now
	}
	makers := script.MakerCatalog{"no_on_start_maker": maker.NoOnStart, "event_maker": maker.Event}
	maps.Copy(makers, deps.makerCatalog)
	night := deps.night
	if night == nil {
		night = func() bool { return false }
	}
	rand := deps.rand
	if rand == nil {
		rand = rnd.Get
	}
	makerWorld := script.MakerWorld{Night: night, Castles: deps.castles, Sieges: deps.sieges, Rand: rand, Now: now, Heard: deps.makerHeard}
	if deps.doors != nil {
		makerWorld.Doors = deps.doors
	}
	npcs, err := app.NewNpcs(parts, app.NpcHost{
		Link:         link,
		AttackStance: deps.stance,
		Makers:       script.NewMakers(makers, maker.Default, makerWorld, parts.Log),
		Scripts:      deps.scripts,
		Spawner:      deps.spawner,
	})
	if err != nil {
		t.Fatalf("new npc spawns: %v", err)
	}
	deps.sevenSigns.SetSpawns(npcs)
	npcs.StartSevenSigns(deps.sevenSigns)
	return npcs
}
