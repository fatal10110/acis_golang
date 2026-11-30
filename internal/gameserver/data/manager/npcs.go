package manager

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/attackable"
	actorcast "github.com/fatal10110/acis_golang/internal/gameserver/model/actor/cast"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/event"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/move"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/item"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/location"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/spawn"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/zone"
	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
	"github.com/fatal10110/acis_golang/internal/gameserver/skill/effect"
	"github.com/fatal10110/acis_golang/internal/gameserver/task"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
	"github.com/rs/zerolog"
)

// slotInfo is the static definition of one spawn slot: the entry it was
// declared under, and (when non-empty) the persisted state row backing it.
// A slot with a non-empty dbName is the only kind restored across restarts
// and forced to a single live instance: a database-tracked spawn ignores
// its declared total and only ever has one instance.
type slotInfo struct {
	// key is the id the slot lives under: its own (serial), or the one
	// a database-tracked entry declares every slot under.
	key   task.SlotID
	maker *spawn.Maker
	// group is the run-time npcmaker the slot belongs to and spawnIdx its
	// entry there; nil for a private's or a standalone spawn's slot.
	group    *makerGroup
	spawnIdx int
	// spawning marks a slot whose NPC is being placed: no other spawn of
	// the slot starts until it is done. first marks that placement as the
	// slot's first: an npcmaker's NPC deleted before it is done is not yet
	// one of its spawn's NPCs, so the maker is not told it left.
	spawning bool
	first    bool
	// orphan marks an npcmaker's slot its spawn no longer lists: its NPC
	// came back through a respawn armed after the spawn let it go (a
	// DeleteAll, or a spawn that does not respawn). Its group counts it
	// alive, but no spawn count, list or delete reaches it, and its
	// leaving runs no maker hook. It lives under a key of its own (see
	// orphanKey), so the spawn can place an NPC of its own meanwhile.
	orphan bool
	// epoch is the DespawnAll run the slot was declared in.
	epoch int
	// serial is the slot's own id. It tells an npcmaker's slot apart from
	// any other declared under the same key: a database-tracked entry
	// declares each of its slots under its one key. It is the key the slot
	// lives under once its spawn lets it go (see orphanKey).
	serial task.SlotID
	// seq numbers the slot among its entry's for an npcmaker's slot, among
	// the standalone spawns and privates for any other: with the maker, the
	// entry and the RespawnAll run it makes the slot's name (slotName).
	seq int32
	// entry is the entry the slot was declared under: its maker's own, or
	// one of the slot's for a standalone spawn or a private. It is never
	// written through: a change replaces it.
	entry  *spawn.Entry
	dbName string
	// master is the master a private's slot spawns its NPC for, as the
	// life it had when the slot was declared (npc.Current reads it now);
	// nil for any other slot.
	master npc.PartyMember
	liveID int32
	// leftID is the object id of the NPC that last left the slot's world
	// life, 0 for none: the slot's next respawn gives it back to the id
	// allocator.
	leftID int32
	// tmpl is the template resolved when the slot was declared. Every
	// respawn of the slot builds from it, so a //reload npc swapping the
	// template table leaves the slot's existing spawn unchanged: only slots
	// declared afterwards (//respawnall, a new //spawn) use the reloaded
	// templates.
	tmpl *npc.Template
	// form is the look the slot's NPC last left the world in, nil for its
	// own: the NPC the slot brings back next is shown so from its first
	// sight.
	form *npc.Template
	// left is the slot's NPC as it last left the world: the walker panel
	// shows it so while the slot waits to respawn it, or keeps it hidden,
	// and the NPC the slot brings back next takes up its walker route
	// state.
	left leftNPC
	// hidden marks a slot whose NPC a script hid: it keeps the NPC, out of
	// the world for good.
	hidden bool
	// fixed marks a standalone spawn placed at a point of its own, not
	// declared under a maker: at and heading are that point. It never
	// respawns. placed marks a script private created at a point of its
	// own: at and heading are that point, where it respawns too.
	fixed   bool
	placed  bool
	at      location.Location
	heading int
	// scripted marks a private a script created: no respawn is armed when
	// it decays, the script brings it back (#3531).
	scripted bool
	// summoner is the creature the slot's NPC was spawned for; nil for
	// none.
	summoner attackable.Combatant
	// castleID is the castle the slot's NPC belongs to as it spawns; 0
	// for none.
	castleID int
	// clanID is the clan the slot's NPC belongs to as it spawns; 0 for
	// none.
	clanID int32
	// memory is what the slot hands every NPC it spawns: the entry's own
	// AI parameters and the script memory carried from one life to the
	// next.
	memory *slotMemory
}

// leftNPC is an NPC as it left the world: its name, and the walker route
// node it headed for and its direction, node 0 the regular way when it
// walked none.
type leftNPC struct {
	name    string
	index   int
	reverse bool
}

// slotMemory is a spawn slot as its NPCs see it (npc.SpawnSlot).
type slotMemory struct {
	params  npc.AIParams
	scratch *npc.Scratch
	// row is the persisted row of a database-tracked slot, nil for any
	// other.
	row *dbRow
}

func newSlotMemory(entry *spawn.Entry, row *dbRow) *slotMemory {
	return &slotMemory{params: npc.AIParams(entry.AIParams), scratch: npc.NewScratch(), row: row}
}

// Row returns the slot's persisted row; nil when it keeps none.
func (m *slotMemory) Row() npc.SpawnRow {
	if m.row == nil {
		return nil
	}
	return m.row
}

// dbRow is the database-tracked spawn of an npcmaker entry as its NPCs see
// it (npc.SpawnRow): the spawn_data row of the spawn list the entry was
// declared from, and whether the entry's NPC was last placed from a live
// row. Every slot the entry declares shares it, so the flag outlives a
// slot dropped by the group's DeleteAll.
type dbRow struct {
	rows *Spawns
	name string
	// slot is the key every slot of the row's entry is declared under.
	slot task.SlotID
	// loaded is set when a placement restores a live row, cleared when a
	// boot finds the row dead or the entry's maker clears it; a placement
	// from a fresh or expired row leaves it as it was.
	loaded atomic.Bool
}

// DBValue returns the row's script value.
func (r *dbRow) DBValue() int {
	v, _ := r.rows.DBValue(r.name)
	return v
}

// SetDBValue stores the row's script value.
func (r *dbRow) SetDBValue(v int) { r.rows.SetDBValue(r.name, v) }

// DBLoaded reports whether the entry's NPC was last placed from a live row.
func (r *dbRow) DBLoaded() bool { return r.loaded.Load() }

// AIParams returns the spawn entry's <ai> values.
func (m *slotMemory) AIParams() npc.AIParams { return m.params }

// Scratch returns the slot's script memory.
func (m *slotMemory) Scratch() *npc.Scratch { return m.scratch }

// KillRewardConfig is what a kill's rewards read besides the NPC: the
// settings in force and the services the rewards go through.
type KillRewardConfig struct {
	// Settings holds the reward settings in force; nil rewards under the
	// zero settings.
	Settings *KillRewardBook
	// PlayerLevels is the exp table a reward levels a player up by.
	PlayerLevels *player.LevelTable
	// Parties resolves a rewarded player's party; nil rewards every
	// attacker alone.
	Parties RewardParties
	// RaidKills credits a raid or grand boss kill to the killer's side;
	// nil credits nobody.
	RaidKills RaidKillRecorder
	// Channels resolves the command channel that wins a raid or grand
	// boss's loot rights; nil lets no channel win them.
	Channels LootChannels
	// CursedWeapons rolls a monster kill's cursed weapon drop; nil drops
	// none.
	CursedWeapons CursedWeaponDrops
}

// CursedWeaponDrops rolls whether a monster kill drops a cursed weapon.
type CursedWeaponDrops interface {
	// DropCursedWeapon rolls killer's kill of the monster dropperID, which
	// died at (x, y, z).
	DropCursedWeapon(killer *player.Character, dropperID int32, x, y, z int)
}

// RaidKillRecorder credits a raid or grand boss kill.
type RaidKillRecorder interface {
	// RecordRaidKill credits the kill of the boss, of npc id bossID and
	// level bossLevel, by the player killer acts for.
	RecordRaidKill(killer *player.Character, bossID int32, bossLevel int)
}

// Npcs owns every live NPC instantiated from the spawn table at boot,
// indexed by object id, and drives their decay/respawn/AI lifecycle.
//
// Spawn entries with an explicit "pos" attribute are placed at that fixed
// or chance-weighted coordinate. Entries with no declared positions roll a
// random point inside their maker's territory polygon and resolve the Z
// through geodata. Entry.Privates (child minion spawns declared under one
// spawn position) are not instantiated here; minion fan-out has its own
// master/minion linking concerns.
//
// A combat-capable entry becomes a npc.Hostile with an AI loop, decay and
// respawn. A civilian service NPC (a shop, trainer, gatekeeper, village
// master and the like) becomes a npc.Folk for players to talk to: it
// stands at its spawn point, or walks its route when its template alias
// names one in the walker route data. A mortal one that dies decays and
// respawns through its slot like a hostile. Any other non-combat instance type
// (castle artifacts, siege flags, towers) is counted and skipped.
//
// All exported methods are safe for concurrent use; mu guards slots/live.
type Npcs struct {
	effects effect.Env
	// effectOpts build every hostile's effect list over effects; one
	// slice all of them share.
	effectOpts     []effect.Option
	templates      *npc.Table
	randomWalkRate int
	// maxGeoPathFailCount is each hostile's pathfinding-fail overflow
	// threshold; zero keeps the default.
	maxGeoPathFailCount int
	// settings holds every hostile's target-selection switches and the
	// raid multipliers scaling every raid-related one's base defences and
	// regeneration: each hostile spawned reads this one holder at every use.
	settings *npc.HostileSettings
	// limits holds the base buff-slot count and the drift range every NPC
	// spawned reads at each use; SetLimits replaces them whole.
	limits *npc.LimitBook
	// events is the SpawnEvents list: the makers of the events it names
	// start after the on-start makers, and the spawn condition of a maker
	// with an event reads it.
	events spawnEvents
	// makers builds the maker each npcmaker runs; makerQueue runs the
	// makers' timers.
	makers     MakerBehaviors
	makerQueue *sim.Queue
	geo        move.Geo
	state      *world.State
	ids        idAllocator
	decay      *task.Decay
	respawn    *task.Respawn
	ai         *task.AI
	positions  *task.PositionUpdates
	items      *item.Table
	ground     groundPlacer
	// newSink builds the event sink each spawned NPC reports through; nil
	// leaves spawned NPCs silent.
	newSink func(*npc.Hostile) event.Sink
	// folk places civilian NPCs, walking the route walkers.
	folk    FolkSpawner
	rewards KillRewardConfig
	// spawns is the spawn list the makers come from; RespawnAll replaces
	// it, under mu.
	spawns *Spawns
	now    func() time.Time
	log    zerolog.Logger
	walker *task.Walker
	zones  *zone.Index
	queues Queues

	// castDefs and castEffects wire a live Hostile's cast.AIController at
	// spawn (see newLiveHostile). castDefs is nil-checked so a caller with
	// no skill data loaded (e.g. an existing test harness) still gets a
	// live Hostile with no AI-cast capability, matching a CastController-
	// less ai.Attackable's existing "no skills to cast" contract.
	castDefs    actorcast.Definitions
	castEffects actorcast.EffectHandlers

	// gate orders the whole-population changes against every single spawn:
	// DespawnAll holds it, RespawnAll while it swaps the spawn list, and
	// each NPC's placement read-holds it, so a placement never lands
	// halfway through a despawn of everything. No hook runs under it.
	gate sync.RWMutex

	mu   sync.Mutex
	slot map[task.SlotID]slotInfo
	// privates indexes the keys of the private slots in slot by their
	// master's script memory, which every life of the master shares, so a
	// master's decay visits only its own privates' slots. Every slot
	// change goes through addSlotLocked and dropSlotLocked to keep it in
	// step.
	privates map[*npc.Scratch]map[task.SlotID]struct{}
	live     map[int32]task.SlotID
	// gen counts the RespawnAll runs; it suffixes the slot names after the
	// first. Every slot declared has an id of its own, so a respawn armed
	// for a slot of an earlier run never fires on the slot of the same
	// maker entry spawned anew.
	gen int
	// despawns counts the DespawnAll runs: a slot declared before the
	// last one is gone for good.
	despawns int
	// slotIDs counts the slot ids handed out (newSlotID).
	slotIDs atomic.Uint32
	// groups are the run-time npcmakers of the spawn list in use, in list
	// order.
	groups []*makerGroup
	// sevenSigns is the Seven Signs state the ssq_* groups follow; nil
	// until StartSevenSigns.
	sevenSigns SevenSigns
	// spawnTimes is the world state the makers with a spawn time follow;
	// nil until SetSpawnTimes.
	spawnTimes SpawnTimes

	// liveCount is guarded by mu, not atomic: every update pairs it with a
	// live map write/delete that must stay consistent with the count.
	liveCount int

	// deferredCount/restoredDeadCount/skippedNonCombatCount are lone
	// increments with no other state to keep in sync, so they're atomic
	// rather than sharing mu.
	deferredCount         atomic.Int64
	restoredDeadCount     atomic.Int64
	skippedNonCombatCount atomic.Int64
	folkCount             atomic.Int64
	// fixedSeq numbers the standalone spawns SpawnFixed places and the
	// privates scripts create.
	fixedSeq atomic.Int32
	// noSpawns is SetNoSpawns' switch.
	noSpawns atomic.Bool

	// scripts raises each live hostile NPC's script hooks; nil raises
	// none.
	scripts npc.ScriptHooks
	// pickUps takes the ground items live NPCs pick up out of the world;
	// nil leaves them on the ground. Fixed at construction.
	pickUps npc.GroundTaker
	// guarded resolves the siege a siege guard defends, and the one a
	// control tower stands for; nil gives none. Fixed at construction.
	guarded func(*npc.Instance) npc.GuardedSiege
	// owners resolves the clan owning the residence an NPC serves; nil
	// gives none. Fixed at construction.
	owners func(*npc.Instance) int32
	// regen answers the base regeneration multipliers of every NPC; nil
	// gives the shipped ones. Fixed at construction.
	regen npc.RegenSettings
}

// SetLimits puts l in force for every NPC of the population, the ones in
// the world and the ones still to spawn, in place of the limits before.
func (n *Npcs) SetLimits(l npc.Limits) {
	n.limits.Set(l)
}

// NpcsConfig is what NewNpcs builds a population from. Spawns, Templates,
// Geo, World, IDs, Decay, Respawn, AI, Positions, Items, Ground, Walker,
// Effects.Activity, Queues and Makers are required; the rest may be left
// zero.
type NpcsConfig struct {
	Spawns    *Spawns
	Templates *npc.Table
	Geo       move.Geo
	World     *world.State
	IDs       idAllocator
	Decay     *task.Decay
	Respawn   *task.Respawn
	AI        *task.AI
	Positions *task.PositionUpdates
	Items     *item.Table
	Ground    groundPlacer
	Rewards   KillRewardConfig
	// Now is the clock; nil reads time.Now.
	Now func() time.Time
	Log zerolog.Logger
	// CastDefs and CastEffects wire a live hostile NPC's AI casts; nil
	// CastDefs leaves it with nothing to cast.
	CastDefs    actorcast.Definitions
	CastEffects actorcast.EffectHandlers
	Walker      *task.Walker
	// NewSink builds the sink a hostile NPC shows itself through, and
	// NewFolkSink the one of a civilian NPC.
	NewSink     func(*npc.Hostile) event.Sink
	NewFolkSink func(*npc.Folk) event.Sink
	// Limits are the buff-slot base and drift range of every NPC.
	Limits              npc.Limits
	RandomWalkRate      int
	MaxGeoPathFailCount int
	RaidMultipliers     npc.RaidMultipliers
	AIConfig            npc.AIConfig
	// SpawnEvents is the SpawnEvents list.
	SpawnEvents []string
	Effects     effect.Env
	// Queues gives each live NPC the queue its work runs on.
	Queues Queues
	Makers MakerBehaviors
	// Scripts raises the script hooks of every live NPC; nil raises none.
	Scripts npc.ScriptHooks
	Zones   *zone.Index
	// GroundTaker takes the ground items live NPCs pick up out of the
	// world; nil leaves them on the ground.
	GroundTaker npc.GroundTaker
	// GuardedSieges gives a siege guard the siege it defends, and a control
	// tower the siege of its castle; nil gives none.
	GuardedSieges func(*npc.Instance) npc.GuardedSiege
	// ResidenceOwners gives an NPC the clan owning the residence it serves,
	// read at each use; nil gives none.
	ResidenceOwners func(*npc.Instance) int32
	// Regen answers the base regeneration multipliers of every NPC; nil
	// gives the shipped ones.
	Regen npc.RegenSettings
	// HallSupportMagic gives a clan hall manager its hall's support magic
	// function; nil lands no manager buff.
	HallSupportMagic func(npcID int) (level int, rented, ok bool)
}

// Queues creates the queue one live NPC's work runs on; id names it in logs.
type Queues interface {
	NewQueue(id string) *sim.Queue
}

// NewNpcs builds the NPC population of cfg, each live NPC running its work
// on a queue from cfg.Queues. Nothing spawns until SpawnOnStart: the caller
// wires what the hooks reach first.
func NewNpcs(cfg NpcsConfig) (*Npcs, error) {
	spawns, templates, geo, state := cfg.Spawns, cfg.Templates, cfg.Geo, cfg.World
	ids, decay, respawnTask, ai, positions := cfg.IDs, cfg.Decay, cfg.Respawn, cfg.AI, cfg.Positions
	items, ground, walker, newSink, effects := cfg.Items, cfg.Ground, cfg.Walker, cfg.NewSink, cfg.Effects
	queues, makers, now, log := cfg.Queues, cfg.Makers, cfg.Now, cfg.Log
	if spawns == nil || spawns.Table() == nil {
		return nil, fmt.Errorf("npcs: nil spawn table")
	}
	if templates == nil {
		return nil, fmt.Errorf("npcs: nil npc template table")
	}
	if geo == nil {
		return nil, fmt.Errorf("npcs: nil geo")
	}
	if effects.Activity == nil {
		return nil, fmt.Errorf("npcs: nil effect activity registry")
	}
	if state == nil {
		return nil, fmt.Errorf("npcs: nil world state")
	}
	if queues == nil {
		return nil, fmt.Errorf("npcs: nil queues")
	}
	if makers == nil {
		return nil, fmt.Errorf("npcs: nil maker registry")
	}
	if newSink == nil {
		// NPCs spawned without a sink factory never reach a client: no
		// attack, status, or death broadcast leaves them and nothing
		// errors. Domain tests boot this way on purpose, so this warns
		// rather than fails, but a production composition root reaching it
		// is a wiring bug.
		log.Warn().Msg("npcs: no NPC event sink factory; spawned NPCs will not broadcast to clients")
	}
	if ids == nil {
		return nil, fmt.Errorf("npcs: nil id allocator")
	}
	if decay == nil {
		return nil, fmt.Errorf("npcs: nil decay task")
	}
	if respawnTask == nil {
		return nil, fmt.Errorf("npcs: nil respawn task")
	}
	if ai == nil {
		return nil, fmt.Errorf("npcs: nil ai task")
	}
	if positions == nil {
		return nil, fmt.Errorf("npcs: nil position updates task")
	}
	if items == nil {
		return nil, fmt.Errorf("npcs: nil item table")
	}
	if ground == nil {
		return nil, fmt.Errorf("npcs: nil ground placer")
	}
	if walker == nil {
		return nil, fmt.Errorf("npcs: nil walker task")
	}
	if now == nil {
		now = time.Now
	}
	zones := cfg.Zones

	n := &Npcs{
		templates:           templates,
		effects:             effects,
		effectOpts:          []effect.Option{effect.WithEnv(effects)},
		randomWalkRate:      cfg.RandomWalkRate,
		maxGeoPathFailCount: cfg.MaxGeoPathFailCount,
		settings:            npc.NewHostileSettings(cfg.AIConfig, cfg.RaidMultipliers),
		limits:              npc.NewLimitBook(cfg.Limits),
		events:              newSpawnEvents(cfg.SpawnEvents),
		geo:                 geo,
		state:               state,
		ids:                 ids,
		decay:               decay,
		respawn:             respawnTask,
		ai:                  ai,
		positions:           positions,
		items:               items,
		ground:              ground,
		rewards:             cfg.Rewards,
		spawns:              spawns,
		now:                 now,
		log:                 log,
		walker:              walker,
		newSink:             newSink,
		zones:               zones,
		queues:              queues,
		makers:              makers,
		scripts:             cfg.Scripts,
		pickUps:             cfg.GroundTaker,
		guarded:             cfg.GuardedSieges,
		owners:              cfg.ResidenceOwners,
		regen:               cfg.Regen,
		makerQueue:          queues.NewQueue("makers"),
		castDefs:            cfg.CastDefs,
		castEffects:         cfg.CastEffects,
		slot:                make(map[task.SlotID]slotInfo),
		privates:            make(map[*npc.Scratch]map[task.SlotID]struct{}),
		live:                make(map[int32]task.SlotID),
	}
	n.folk = FolkSpawner{
		State:               state,
		Walker:              walker,
		Geo:                 geo,
		Positions:           positions,
		Queues:              queues,
		NewSink:             cfg.NewFolkSink,
		Ground:              cfg.GroundTaker,
		Regen:               cfg.Regen,
		Zones:               zones,
		Skills:              cfg.CastDefs,
		CastEffects:         cfg.CastEffects,
		AI:                  ai,
		Items:               items,
		Decay:               decay,
		Effects:             effects,
		MaxGeoPathFailCount: cfg.MaxGeoPathFailCount,
		Log:                 &n.log,
		Scripts:             cfg.Scripts,
		Remover:             n,
		Spawns:              n,
		SeeRange:            cfg.AIConfig.SeeRange,
		HallSupportMagic:    cfg.HallSupportMagic,
	}
	return n, nil
}

// SpawnOnStart runs the boot spawn pass over the spawn list the population
// was built with. Each NPC's created hooks run as it enters the world, so
// everything they reach is wired before it is called. Call it once.
func (n *Npcs) SpawnOnStart() {
	n.spawnOnStart(n.currentSpawns(), 0)
}

// spawnOnStart builds the npcmakers of spawns, their slots keyed for RespawnAll
// run gen, and starts them: every on-start maker in list order, then the makers
// of each listed spawn event, then the Seven Signs groups once that state is
// known. With SetNoSpawns it only builds them.
func (n *Npcs) spawnOnStart(spawns *Spawns, gen int) {
	groups := n.newGroups(spawns, gen)
	if n.noSpawns.Load() {
		return
	}
	for _, g := range groups {
		if g.def.OnStart() {
			g.behavior.Start(g.in(&hookScope{}))
		}
	}
	for _, event := range n.events {
		n.startEventLogged(event)
	}
	n.sevenSignsPass()
}

// newSlotID returns a slot id no slot had before.
func (n *Npcs) newSlotID() task.SlotID {
	return task.SlotID(n.slotIDs.Add(1))
}

// currentSpawns returns the spawn list in use.
func (n *Npcs) currentSpawns() *Spawns {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.spawns
}

// Spawns returns the spawn list in use: the one loaded at boot, or the one
// the last RespawnAll put in its place.
func (n *Npcs) Spawns() *Spawns {
	return n.currentSpawns()
}

// Walker is the route walker the population's NPCs walk their routes on,
// nil for none.
func (n *Npcs) Walker() *task.Walker { return n.walker }
