package app

import (
	"database/sql"
	"time"

	"github.com/rs/zerolog"
	"go.uber.org/fx"

	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	"github.com/fatal10110/acis_golang/internal/gameserver/network"
	"github.com/fatal10110/acis_golang/internal/gameserver/persist"
	"github.com/fatal10110/acis_golang/internal/gameserver/playersave"
	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
	"github.com/fatal10110/acis_golang/internal/gameserver/task"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
)

// timedTasks provides the tasks a clock drives, and what the test harness
// replaces under them: their clocks, the executor the ground items run on,
// the item flusher and the walkers' paths. Like worldCore, it only builds
// them; each composition root starts the tickers itself.
var timedTasks = fx.Provide(
	NewClocks,
	NewExecutor,
	NewGroundItems,
	NewItemFlusher,
	NewItemInstances,
	NewPvPFlags,
	NewWater,
	NewAttackStance,
	NewAutosave,
	NewWalkerPath,
	NewWalker,
	NewDecay,
	NewRespawn,
	NewDoorTimers,
	NewDoorRegen,
)

// Clocks are the clocks the timed tasks and the social and economy
// subsystems read, one per reader so a test can drive each on its own.
type Clocks struct {
	GroundItems  func() time.Time
	PvPFlags     func() time.Time
	Water        func() time.Time
	AttackStance func() time.Time
	Autosave     func() time.Time
	Walker       func() time.Time
	Decay        func() time.Time
	// Respawn dates the respawns the NPC population arms and stores, and
	// runs them out in the respawn task.
	Respawn    func() time.Time
	DoorTimers func() time.Time
	DoorRegen  func() time.Time

	Clans func() time.Time
	// ClanHalls dates anew, as the halls are restored, the hall sieges whose
	// stored date has passed. Once started the halls read their queue's clock.
	ClanHalls     func() time.Time
	CursedWeapons func() time.Time
	Wedding       func() time.Time
	BuyLists      func() time.Time
	// Requests times out the pending requests between two players: direct
	// trade, party, command channel, party room, duel and friend invitations.
	Requests func() time.Time
	// Teleports is the local wall clock the gatekeepers' weekend half-price
	// hours are read from.
	Teleports func() time.Time
	// Playtime starts a character's session playtime as its row is read. Its
	// saves count up to the clock of the character's queue.
	Playtime func() time.Time
	// ItemEntries stamps the items entering an inventory, a warehouse or a
	// freight, which lists them latest first.
	ItemEntries func() time.Time

	// SevenSigns, when nil, reads the clock of the Seven Signs' queue.
	SevenSigns func() time.Time
	Festival   func() time.Time
}

// NewClocks returns every clock reading the wall clock.
func NewClocks() Clocks {
	return Clocks{
		GroundItems:  time.Now,
		PvPFlags:     time.Now,
		Water:        time.Now,
		AttackStance: time.Now,
		Autosave:     time.Now,
		Walker:       time.Now,
		Decay:        time.Now,
		Respawn:      time.Now,
		DoorTimers:   time.Now,
		DoorRegen:    time.Now,

		Clans:         time.Now,
		ClanHalls:     time.Now,
		CursedWeapons: time.Now,
		Wedding:       time.Now,
		BuyLists:      time.Now,
		Requests:      time.Now,
		Teleports:     time.Now,
		Playtime:      time.Now,
		ItemEntries:   time.Now,

		Festival: time.Now,
	}
}

// Executor opens the serial queues tasks run on.
type Executor interface {
	NewQueue(id string) *sim.Queue
}

// NewExecutor returns the actor pool.
func NewExecutor(pool *sim.Pool) Executor { return pool }

// NewGroundItems restores the dropped items persisted at the previous
// shutdown before the world starts; the next shutdown saves them back
// through the same store. It deliberately does not clear items_on_ground
// itself: a composition root does that only once the whole graph is built,
// so a boot that fails later keeps the rows.
func NewGroundItems(ctx BootContext, state *world.State, opts task.GroundItemOptions, store *gamesql.GroundItemStore, queues Executor, clocks Clocks, data *Data, log zerolog.Logger) (*task.GroundItems, error) {
	items := task.NewGroundItems(state, opts, clocks.GroundItems, queues.NewQueue("ground-items"))

	rows, err := store.Load(ctx)
	if err != nil {
		return nil, err
	}
	if err := items.Load(rows, data.Items, log); err != nil {
		return nil, err
	}

	log.Info().Int("restored_ground_items", items.Len()).Msg("ground items restored")
	return items, nil
}

// NewItemFlusher returns the writer of the items, augmentations and pets
// tables.
func NewItemFlusher(db *sql.DB) task.ItemFlusher {
	return gamesql.NewItemFlushStore(db)
}

// NewItemInstances builds the lazy item persistence task over flusher,
// flushed in chunks that each commit atomically
// (task.ItemInstanceSaveChunkSize).
func NewItemInstances(flusher task.ItemFlusher, data *Data, worker *persist.Worker, writes *persist.Order, log zerolog.Logger) *task.ItemInstances {
	return task.NewItemInstances(flusher, data.Items, worker, writes, log)
}

// NewPvPFlags returns the PvP flag expiry task.
func NewPvPFlags(opts task.PvPFlagOptions, clocks Clocks) *task.PvPFlags {
	return task.NewPvPFlags(opts, clocks.PvPFlags)
}

// NewWater returns the drowning task.
func NewWater(effects *network.TaskEffects, clocks Clocks) (*task.Water, error) {
	return task.NewWater(effects, clocks.Water)
}

// NewAttackStance returns the combat stance timeout task.
func NewAttackStance(state *world.State, clocks Clocks) (*task.AttackStance, error) {
	return task.NewAttackStance(network.NewAttackStanceEffects(state), clocks.AttackStance)
}

// NewAutosave returns the periodic player save, and hands effects what it
// saves through.
func NewAutosave(effects *network.TaskEffects, saves *playersave.Service, clocks Clocks) (*task.Autosave, error) {
	effects.SetAutosave(saves)
	return task.NewAutosave(effects, clocks.Autosave)
}

// NewWalkerPath returns the paths walking NPCs take over the geodata.
func NewWalkerPath(data *Data) task.WalkerPath {
	return task.GeoPath{Geo: data.Geo, Finder: data.Finder}
}

// NewWalker returns the route walker over the loaded walker routes.
func NewWalker(data *Data, path task.WalkerPath, state *world.State, clocks Clocks) (*task.Walker, error) {
	w, err := task.NewWalker(data.Routes, path, clocks.Walker, state)
	if err != nil {
		return nil, err
	}
	w.SetRoutes(data.Routes, data.RoutesLoaded)
	return w, nil
}

// NewDecay returns the corpse decay task and its effects, whose respawn
// hook is set once the spawn population exists.
func NewDecay(state *world.State, clocks Clocks) (*task.Decay, *WorldDecayEffects, error) {
	effects := &WorldDecayEffects{state: state}
	d, err := task.NewDecay(effects, clocks.Decay)
	return d, effects, err
}

// NewRespawn returns the NPC respawn task and its effects, whose hook is
// set once the spawn population exists.
func NewRespawn(clocks Clocks) (*task.Respawn, *NpcRespawnEffects, error) {
	effects := &NpcRespawnEffects{}
	r, err := task.NewRespawn(effects, clocks.Respawn)
	return r, effects, err
}

// NewDoorTimers returns the door auto open/close task and its effects,
// whose hook is set once the world objects exist.
func NewDoorTimers(clocks Clocks) (*task.Door, *DoorTimerEffects, error) {
	effects := &DoorTimerEffects{}
	d, err := task.NewDoor(effects, clocks.DoorTimers)
	return d, effects, err
}

// NewDoorRegen returns the damaged door regeneration task.
func NewDoorRegen(clocks Clocks) *task.DoorRegen {
	return task.NewDoorRegen(clocks.DoorRegen)
}
