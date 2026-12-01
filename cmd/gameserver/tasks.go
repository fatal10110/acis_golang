package main

import (
	"context"
	"database/sql"
	"sync/atomic"
	"time"

	"github.com/fatal10110/acis_golang/internal/commons/idfactory"
	"github.com/fatal10110/acis_golang/internal/commons/scheduler"
	"github.com/fatal10110/acis_golang/internal/gameserver/app"
	"github.com/fatal10110/acis_golang/internal/gameserver/castle"
	"github.com/fatal10110/acis_golang/internal/gameserver/data/manager"
	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	"github.com/fatal10110/acis_golang/internal/gameserver/festival"
	"github.com/fatal10110/acis_golang/internal/gameserver/merchant"
	"github.com/fatal10110/acis_golang/internal/gameserver/network"
	"github.com/fatal10110/acis_golang/internal/gameserver/persist"
	"github.com/fatal10110/acis_golang/internal/gameserver/script"
	"github.com/fatal10110/acis_golang/internal/gameserver/sevensigns"
	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
	skillstate "github.com/fatal10110/acis_golang/internal/gameserver/skill"
	"github.com/fatal10110/acis_golang/internal/gameserver/skill/effect"
	"github.com/fatal10110/acis_golang/internal/gameserver/task"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
	"github.com/rs/zerolog"
	"go.uber.org/fx"
)

func providePvPFlags(opts task.PvPFlagOptions) *task.PvPFlags {
	return task.NewPvPFlags(opts, time.Now)
}

func startPvPFlags(lc fx.Lifecycle, flags *task.PvPFlags, log zerolog.Logger) {
	startTicker(lc, log, flags.Start)
}

// startTicker wires a component's fixed-interval task into the fx
// lifecycle: started once fx starts, stopped once fx stops.
func startTicker(lc fx.Lifecycle, log zerolog.Logger, start func(zerolog.Logger) *scheduler.Ticker) {
	var ticker *scheduler.Ticker
	lc.Append(fx.Hook{
		OnStart: func(context.Context) error {
			ticker = start(log)
			return nil
		},
		OnStop: func(context.Context) error {
			if ticker != nil {
				ticker.StopAndWait()
			}
			return nil
		},
	})
}

func provideWorldState() *world.State {
	return world.New()
}

// provideSimPool returns the worker pool every live actor's queue drains on,
// one worker per GOMAXPROCS.
func provideSimPool(log zerolog.Logger) *sim.Pool {
	return sim.NewPool(0, log)
}

// startSimPool starts the actor queues' workers and stops them on shutdown.
// Its place in the invoke list sets the stop order: fx stops in reverse, so
// the game listener (every connection's final detach posts to its queue) and
// the tickers invoked after this one stop first, and the pool drains before
// startItemInstances' final item save and persistence-worker close. The wait
// is bounded so a wedged task cannot spend the stop budget that save needs.
func startSimPool(lc fx.Lifecycle, pool *sim.Pool) {
	lc.Append(fx.Hook{
		OnStart: func(context.Context) error {
			pool.Start(context.Background())
			return nil
		},
		OnStop: func(ctx context.Context) error {
			ctx, cancel := context.WithTimeout(ctx, simPoolStopTimeout)
			defer cancel()
			return pool.Stop(ctx)
		},
	})
}

// provideGroundItems restores the dropped items persisted at the previous
// shutdown before the world starts; the next shutdown saves them back
// through the same store. It deliberately does not clear items_on_ground
// itself: see startGroundItems.
func provideGroundItems(ctx app.BootContext, state *world.State, opts task.GroundItemOptions, store *gamesql.GroundItemStore, queues *sim.Pool, data *app.Data, log zerolog.Logger) (*task.GroundItems, error) {
	items := task.NewGroundItems(state, opts, time.Now, queues.NewQueue("ground-items"))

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

// startGroundItems clears the previous shutdown's items_on_ground snapshot
// once fx confirms every constructor in the graph succeeded, then starts
// the ticker. Clearing inside provideGroundItems instead would run even
// when a later constructor (e.g. provideSpawns) fails: fx never runs
// OnStart/OnStop hooks after a constructor-graph failure, since app.err
// short-circuits both Start and Stop, so the rows would be gone with
// nothing written back and no restart able to recover them. Clearing here
// means a boot that fails for any reason leaves items_on_ground intact for
// the next attempt; clearing again on a later successful boot is harmless
// since items.Load already copied the rows into memory and the shutdown
// hook rewrites the table wholesale.
func startGroundItems(lc fx.Lifecycle, items *task.GroundItems, store *gamesql.GroundItemStore, log zerolog.Logger) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			return store.Clear(ctx)
		},
	})
	startTicker(lc, log, items.Start)
}

// startGroundItemPersistence saves every currently tracked ground item back
// to items_on_ground at shutdown. Cursed weapons are skipped to avoid a
// duplicate save.
func startGroundItemPersistence(lc fx.Lifecycle, items *task.GroundItems, store *gamesql.GroundItemStore, data *app.Data, log zerolog.Logger) {
	skip := func(itemID int32) bool {
		if data.CursedWeapons == nil {
			return false
		}
		_, ok := data.CursedWeapons.Weapon(itemID)
		return ok
	}
	lc.Append(fx.Hook{
		OnStop: func(ctx context.Context) error {
			saveOnStop(ctx, shutdownSaveTimeout, log, "save ground items", func(ctx context.Context) error {
				return store.Save(ctx, items.Snapshots(skip))
			})
			return nil
		},
	})
}

func provideGameClock() *task.GameClock {
	return task.NewGameClock(time.Now)
}

// sevenSignsQueue is the service queue the Seven Signs period changes and
// the festival's timers share, so the period changes driving the festival
// stay in order with its own steps.
type sevenSignsQueue struct{ *sim.Queue }

func provideSevenSignsQueue(pool *sim.Pool) sevenSignsQueue {
	return sevenSignsQueue{pool.NewQueue("sevensigns")}
}

// provideSevenSignsState returns the Seven Signs state persisting through
// the gameserver database on worker, announcing period changes to every
// player in state and running them on queue.
func provideSevenSignsState(db *sql.DB, queue sevenSignsQueue, worker *persist.Worker, state *world.State, log zerolog.Logger) *sevensigns.State {
	return sevensigns.NewState(gamesql.NewSevenSignsStore(db), network.NewSevenSignsBroadcaster(state), log, time.Now, queue.Queue, worker, nil)
}

// stopSevenSigns stops the period-change timer and the festival's, each
// waiting for a step still under way, then closes their queue. It is
// invoked after startSimPool so it stops first, while the pool still runs
// the steps it waits for; startSevenSigns' final save follows the pool's
// stop. A period change under way waits for its saves on the persistence
// lane; past shutdownSaveTimeout the shutdown goes on, the persistence
// worker lands the saves still queued and startSevenSigns' final save
// writes the same state.
func stopSevenSigns(lc fx.Lifecycle, state *sevensigns.State, fest *festival.Manager, queue sevenSignsQueue) {
	lc.Append(fx.Hook{
		OnStop: func(ctx context.Context) error {
			ctx, cancel := context.WithTimeout(ctx, shutdownSaveTimeout)
			defer cancel()
			state.Stop(ctx)
			fest.Stop(ctx)
			queue.Close()
			return nil
		},
	})
}

// startSevenSigns restores the persisted status and sign-ups, then the
// festival, before any character can log in; hands the period changes to
// the festival and the castles and lets them reach the players online
// through link; spawns the Seven Signs NPC groups of the restored period
// and hands the period changes' swap of them to npcs; starts
// the festival's schedule and arms the period-change timer —
// firing an overdue period change immediately. On shutdown, once
// stopSevenSigns has stopped both timers, it saves the festival scores
// unless seal validation is under way, and saves the sign-ups and the
// status with the festival's columns.
func startSevenSigns(lc fx.Lifecycle, state *sevensigns.State, fest *festival.Manager, castles *castle.Manager, link *network.GameClientLink, npcs *manager.Npcs, log zerolog.Logger) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			if err := state.Restore(ctx); err != nil {
				return err
			}
			if err := fest.Restore(ctx, state.CurrentCycle()); err != nil {
				return err
			}
			state.SetFestival(fest)
			fest.SetWorld(link.FestivalWorld())
			state.SetCastles(castles)
			state.SetOnline(link)
			state.SetSpawns(npcs)
			npcs.StartSevenSigns(state)
			fest.Start()
			state.Start()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			saveOnStop(ctx, shutdownSaveTimeout, log, "save seven signs", func(ctx context.Context) error {
				if state.CurrentPeriod() != sevensigns.SealValidation {
					if err := fest.SaveScores(ctx); err != nil {
						log.Warn().Err(err).Msg("save festival scores")
					}
				}
				return state.Save(ctx)
			})
			return nil
		},
	})
}

func startGameClock(lc fx.Lifecycle, clock *task.GameClock, log zerolog.Logger) {
	startTicker(lc, log, clock.Start)
}

func providePlayerClock(clock *task.GameClock, state *world.State) (*task.PlayerClock, error) {
	return task.NewPlayerClock(clock, state, network.NewPlayerClockEffects(state))
}

// startPlayerClock forces PlayerClock construction before startGameClock
// launches the ticker; PlayerClock itself registers listeners on GameClock.
func startPlayerClock(_ *task.PlayerClock) {}

func provideWalker(data *app.Data, state *world.State) (*task.Walker, error) {
	w, err := task.NewWalker(data.Routes, task.GeoPath{Geo: data.Geo, Finder: data.Finder}, time.Now, state)
	if err != nil {
		return nil, err
	}
	w.SetRoutes(data.Routes, data.RoutesLoaded)
	return w, nil
}

func startWalker(lc fx.Lifecycle, walker *task.Walker, log zerolog.Logger) {
	startTicker(lc, log, walker.Start)
}

func provideTaskEffects(state *world.State) *network.TaskEffects {
	return network.NewTaskEffects(state)
}

func provideWater(effects *network.TaskEffects) (*task.Water, error) {
	return task.NewWater(effects, time.Now)
}

func startWater(lc fx.Lifecycle, water *task.Water, log zerolog.Logger) {
	startTicker(lc, log, water.Start)
}

func provideShadowItems(effects *network.TaskEffects) (*task.ShadowItems, error) {
	return task.NewShadowItems(effects)
}

func startShadowItems(lc fx.Lifecycle, items *task.ShadowItems, log zerolog.Logger) {
	startTicker(lc, log, items.Start)
}

func provideAutosave(effects *network.TaskEffects, roster *manager.Roster, skills *skillstate.Persistence, pets *gamesql.PetStore, worker *persist.Worker, log zerolog.Logger) (*task.Autosave, error) {
	effects.SetAutosave(roster, skills, pets, worker, log)
	return task.NewAutosave(effects, time.Now)
}

func startAutosave(lc fx.Lifecycle, a *task.Autosave, log zerolog.Logger) {
	startTicker(lc, log, a.Start)
}

// worldDecayEffects removes a decayed actor from the world once its corpse
// display interval elapses, and — once a spawn population has wired its own
// respawn resolution in via SetRespawnHook — arms that actor's next
// respawn. Actors without a decay hook are left alone: nothing outside the
// corpse-decay task itself is expected to register an actor that can't
// decay.
//
// The respawn hook is set after construction (manager.Npcs needs *task.Decay
// itself to register newly spawned actors, so it can't be built first), so
// it's published atomically: the decay ticker reads it without a lock.
type worldDecayEffects struct {
	state *world.State

	respawnHook atomic.Pointer[func(id int32) func()]
}

type decayableActor interface {
	Decay(*world.State, func()) bool
}

// spawnDecayer is an actor whose removal can race this corpse decay off its
// queue; it resolves the respawn hook only once it has won its decay.
type spawnDecayer interface {
	DecayWithRespawn(*world.State, func(id int32) func()) bool
}

func (w *worldDecayEffects) Decay(actor task.DecayActor) {
	obj, ok := w.state.Object(actor.ObjectID())
	if !ok {
		return
	}

	var hook func(id int32) func()
	if p := w.respawnHook.Load(); p != nil {
		hook = *p
	}

	switch d := obj.(type) {
	case spawnDecayer:
		d.DecayWithRespawn(w.state, hook)
	case decayableActor:
		var respawn func()
		if hook != nil {
			respawn = hook(actor.ObjectID())
		}
		d.Decay(w.state, respawn)
	}
}

// SetRespawnHook records the callback used to arm a decayed actor's next
// respawn. Call it once, before fx starts the decay ticker.
func (w *worldDecayEffects) SetRespawnHook(f func(id int32) func()) {
	if f == nil {
		w.respawnHook.Store(nil)
		return
	}
	w.respawnHook.Store(&f)
}

func provideDecay(state *world.State) (*task.Decay, *worldDecayEffects, error) {
	effects := &worldDecayEffects{state: state}
	d, err := task.NewDecay(effects, time.Now)
	return d, effects, err
}

func startDecay(lc fx.Lifecycle, d *task.Decay, log zerolog.Logger) {
	startTicker(lc, log, d.Start)
}

// npcRespawnEffects re-instantiates one spawn slot once its respawn
// deadline elapses. Like worldDecayEffects, its real resolution
// (manager.Npcs.Respawn) is wired in after construction, since Npcs itself
// needs *task.Respawn to schedule respawns in the first place.
type npcRespawnEffects struct {
	hook atomic.Pointer[func(slot task.SlotID)]
}

func (e *npcRespawnEffects) Respawn(slot task.SlotID) {
	if hook := e.hook.Load(); hook != nil {
		(*hook)(slot)
	}
}

// SetHook records the callback that re-instantiates a due spawn slot. Call
// it once, before fx starts the respawn ticker.
func (e *npcRespawnEffects) SetHook(f func(slot task.SlotID)) {
	if f == nil {
		e.hook.Store(nil)
		return
	}
	e.hook.Store(&f)
}

func provideRespawnTask() (*task.Respawn, *npcRespawnEffects, error) {
	effects := &npcRespawnEffects{}
	r, err := task.NewRespawn(effects, time.Now)
	return r, effects, err
}

// doorTimerEffects applies one door's scheduled auto open/close change once
// its deadline elapses. Like npcRespawnEffects, its real resolution
// (manager.WorldObjects.SetDoorOpen) is wired in after construction, since
// WorldObjects itself needs *task.Door to schedule door timers in the first
// place.
type doorTimerEffects struct {
	hook atomic.Pointer[func(id int, open bool) bool]
}

func (e *doorTimerEffects) SetDoorOpen(id int, open bool) bool {
	hook := e.hook.Load()
	return hook != nil && (*hook)(id, open)
}

// SetHook records the callback that applies a due door change. Call it
// once, before fx starts the door-timer ticker.
func (e *doorTimerEffects) SetHook(f func(id int, open bool) bool) {
	if f == nil {
		e.hook.Store(nil)
		return
	}
	e.hook.Store(&f)
}

func provideDoorTask() (*task.Door, *doorTimerEffects, error) {
	effects := &doorTimerEffects{}
	d, err := task.NewDoor(effects, time.Now)
	return d, effects, err
}

func startDoorTask(lc fx.Lifecycle, d *task.Door, log zerolog.Logger) {
	startTicker(lc, log, d.Start)
}

func provideDoorRegen() *task.DoorRegen {
	return task.NewDoorRegen(time.Now)
}

// startDoorRegen runs damaged doors' regeneration ticks through the world
// objects that own them.
func startDoorRegen(lc fx.Lifecycle, r *task.DoorRegen, objs *manager.WorldObjects, log zerolog.Logger) {
	startTicker(lc, log, func(log zerolog.Logger) *scheduler.Ticker { return r.Start(objs, log) })
}

func startRespawnTask(lc fx.Lifecycle, r *task.Respawn, log zerolog.Logger) {
	startTicker(lc, log, r.Start)
}

func provideAI(state *world.State, log zerolog.Logger) *task.AI {
	return task.NewAI(state, log)
}

func startAI(lc fx.Lifecycle, ai *task.AI, log zerolog.Logger) {
	startTicker(lc, log, ai.Start)
}

func provideInventoryUpdates() *task.InventoryUpdates {
	return task.NewInventoryUpdates()
}

func startInventoryUpdates(lc fx.Lifecycle, updates *task.InventoryUpdates, log zerolog.Logger) {
	startTicker(lc, log, updates.Start)
}

// provideItemInstances builds the lazy item persistence task over the real
// items, augmentations and pets tables, flushed in chunks that each commit
// atomically (task.ItemInstanceSaveChunkSize).
func provideItemInstances(pool *sql.DB, data *app.Data, worker *persist.Worker, writes *persist.Order, log zerolog.Logger) *task.ItemInstances {
	return task.NewItemInstances(gamesql.NewItemFlushStore(pool), data.Items, worker, writes, log)
}

// provideCharacterSaves holds the character saves a session's end could not
// land, written again through roster on the characters' persistence lanes.
func provideCharacterSaves(roster *manager.Roster, worker *persist.Worker, log zerolog.Logger) *manager.CharacterSaves {
	return manager.NewCharacterSaves(roster, worker, log)
}

// startItemInstances launches the persistence tick and, at shutdown, forces
// one final save of whatever is still pending. Beside it, the quest
// journals that left the world still owing writes get their last drain, and
// the held character saves their last retry, both of which the persistence
// worker's close runs.
func startItemInstances(lc fx.Lifecycle, items *task.ItemInstances, journals *script.Quests, held *manager.CharacterSaves, worker *persist.Worker, log zerolog.Logger) {
	// Appended first so fx's reverse stop order runs it after the ticker
	// has stopped: the final save then sees a pending set nothing else is
	// still draining.
	lc.Append(fx.Hook{
		OnStop: func(ctx context.Context) error {
			journals.DrainSealed()
			held.Retry()
			return drainItemInstances(ctx, items, worker, log, task.ItemInstanceSaveTimeout)
		},
	})
	startTicker(lc, log, items.Start)
	startTicker(lc, log, held.Start)
}

// drainItemInstances runs the shutdown item flush: a final save, a drain of
// the persistence worker, then a second save for items that owner jobs which
// gave up on a backed-up lane returned to pending. This is the last chance to
// write these rows, so each step gets its own budget detached from ctx rather
// than whatever the earlier stop hooks left of it. The drain still has to
// finish inside fx's stop deadline, after which the process exits;
// gameServerStopTimeout counts all three steps. A failure is reported rather
// than swallowed.
func drainItemInstances(ctx context.Context, items *task.ItemInstances, worker *persist.Worker, log zerolog.Logger, budget time.Duration) error {
	detached := context.WithoutCancel(ctx)
	save := func() error {
		saveCtx, cancel := context.WithTimeout(detached, budget)
		defer cancel()
		return items.Save(saveCtx)
	}
	firstErr := save()
	closeCtx, cancel := context.WithTimeout(detached, budget)
	defer cancel()
	if err := worker.Close(closeCtx); err != nil {
		// Jobs are still running, so a save here could land ahead of them.
		log.Error().Err(err).Msg("drain persistence worker")
		return err
	}
	if err := save(); err != nil {
		log.Error().Err(err).Msg("save pending item instances")
		return err
	}
	if firstErr != nil {
		log.Warn().Err(firstErr).Msg("final item save before drain; retried after it")
	}
	return nil
}

func providePositionUpdates(state *world.State) *task.PositionUpdates {
	return task.NewPositionUpdates(state)
}

func startPositionUpdates(lc fx.Lifecycle, positions *task.PositionUpdates, log zerolog.Logger) {
	startTicker(lc, log, positions.Start)
}

func provideEffects() *task.Effects {
	return task.NewEffects()
}

// provideEffectEnv builds the context every effect list on this server
// shares: the effect ticker, the CancelLesserEffect switch, and the in-game
// clock <game night=.../> stat conditions and melee hit chance read.
func provideEffectEnv(effects *task.Effects, clock *task.GameClock, gameplay app.GameplayConfig) effect.Env {
	return effect.Env{Activity: effects, KeepLesser: !gameplay.CancelLesserEffect, Night: clock}
}

func startEffects(lc fx.Lifecycle, effects *task.Effects, log zerolog.Logger) {
	startTicker(lc, log, effects.Start)
}

func provideNPCRegen(state *world.State) *task.NPCRegen {
	return task.NewNPCRegen(state)
}

func startNPCRegen(lc fx.Lifecycle, regen *task.NPCRegen, log zerolog.Logger) {
	startTicker(lc, log, regen.Start)
}

func provideAttackStance(state *world.State) (*task.AttackStance, error) {
	return task.NewAttackStance(network.NewAttackStanceEffects(state), time.Now)
}

func startAttackStance(lc fx.Lifecycle, a *task.AttackStance, log zerolog.Logger) {
	startTicker(lc, log, a.Start)
}

// provideMerchant builds the merchant service over the loaded buylists,
// with each limited product's count restored from the buylists rows saved
// before the last shutdown.
func provideMerchant(ctx app.BootContext, data *app.Data, pool *sql.DB, worker *persist.Worker, ids *idfactory.Allocator, gameplay app.GameplayConfig, log zerolog.Logger) (*merchant.Service, *merchant.Stock, error) {
	stock := merchant.NewStock(data.BuyLists, gamesql.NewBuyListStore(pool), worker, time.Now, log)
	if err := stock.Restore(ctx); err != nil {
		return nil, nil, err
	}
	return merchant.NewService(data.BuyLists, stock, ids, gameplay.Merchant), stock, nil
}

// startBuyListRestock runs the limited-stock restock task.
func startBuyListRestock(lc fx.Lifecycle, stock *merchant.Stock, log zerolog.Logger) {
	startTicker(lc, log, stock.Start)
}
