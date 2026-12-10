package main

import (
	"context"
	"database/sql"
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
	"github.com/fatal10110/acis_golang/internal/gameserver/task"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
	"github.com/rs/zerolog"
	"go.uber.org/fx"
)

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

// startGroundItems clears the previous shutdown's items_on_ground snapshot
// once fx confirms every constructor in the graph succeeded, then starts
// the ticker. Clearing inside app.NewGroundItems instead would run even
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
	return sevensigns.NewState(gamesql.NewSevenSignsStore(db), network.NewSevenSignsBroadcaster(state), log, nil, queue.Queue, worker, nil)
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

// startPlayerClock forces PlayerClock construction before startGameClock
// launches the ticker; PlayerClock itself registers listeners on GameClock.
func startPlayerClock(_ *task.PlayerClock) {}

func startWalker(lc fx.Lifecycle, walker *task.Walker, log zerolog.Logger) {
	startTicker(lc, log, walker.Start)
}

func startWater(lc fx.Lifecycle, water *task.Water, log zerolog.Logger) {
	startTicker(lc, log, water.Start)
}

func startShadowItems(lc fx.Lifecycle, items *task.ShadowItems, log zerolog.Logger) {
	startTicker(lc, log, items.Start)
}

func startAutosave(lc fx.Lifecycle, a *task.Autosave, log zerolog.Logger) {
	startTicker(lc, log, a.Start)
}

func startDecay(lc fx.Lifecycle, d *task.Decay, log zerolog.Logger) {
	startTicker(lc, log, d.Start)
}

func startDoorTask(lc fx.Lifecycle, d *task.Door, log zerolog.Logger) {
	startTicker(lc, log, d.Start)
}

// startDoorRegen runs damaged doors' regeneration ticks through the world
// objects that own them.
func startDoorRegen(lc fx.Lifecycle, r *task.DoorRegen, objs *manager.WorldObjects, log zerolog.Logger) {
	startTicker(lc, log, func(log zerolog.Logger) *scheduler.Ticker { return r.Start(objs, log) })
}

func startRespawnTask(lc fx.Lifecycle, r *task.Respawn, log zerolog.Logger) {
	startTicker(lc, log, r.Start)
}

func startAI(lc fx.Lifecycle, ai *task.AI, log zerolog.Logger) {
	startTicker(lc, log, ai.Start)
}

func startInventoryUpdates(lc fx.Lifecycle, updates *task.InventoryUpdates, log zerolog.Logger) {
	startTicker(lc, log, updates.Start)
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

func startPositionUpdates(lc fx.Lifecycle, positions *task.PositionUpdates, log zerolog.Logger) {
	startTicker(lc, log, positions.Start)
}

func startEffects(lc fx.Lifecycle, effects *task.Effects, log zerolog.Logger) {
	startTicker(lc, log, effects.Start)
}

func startNPCRegen(lc fx.Lifecycle, regen *task.NPCRegen, log zerolog.Logger) {
	startTicker(lc, log, regen.Start)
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
