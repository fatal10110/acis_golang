package app

import (
	"database/sql"
	"time"

	"github.com/rs/zerolog"
	"go.uber.org/fx"

	"github.com/fatal10110/acis_golang/internal/commons/idfactory"
	"github.com/fatal10110/acis_golang/internal/gameserver/data/sql/objectids"
	"github.com/fatal10110/acis_golang/internal/gameserver/network"
	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
	"github.com/fatal10110/acis_golang/internal/gameserver/skill/effect"
	"github.com/fatal10110/acis_golang/internal/gameserver/task"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
)

// worldCore provides the world every live object is registered in, the
// executor its actors' queues drain on, the object id source, the game
// clock, and the registries the per-actor tickers walk. The providers only
// build them: each composition root starts the tickers itself, production
// in its invoke order, the test harness only where a test asks for them.
var worldCore = fx.Provide(
	world.New,
	NewSimPool,
	NewIDAllocator,
	NewGameClock,
	NewPlayerClock,
	network.NewTaskEffects,
	NewShadowItems,
	task.NewEffects,
	NewEffectEnv,
	task.NewAI,
	task.NewInventoryUpdates,
	task.NewPositionUpdates,
	task.NewNPCRegen,
)

// NewSimPool returns the worker pool every live actor's queue drains on,
// one worker per GOMAXPROCS. Whoever starts it also stops it.
func NewSimPool(log zerolog.Logger) *sim.Pool {
	return sim.NewPool(0, log)
}

// NewIDAllocator returns the object id source, seeded with every id the
// database already stores.
func NewIDAllocator(ctx BootContext, db *sql.DB, log zerolog.Logger) (*idfactory.Allocator, error) {
	return objectids.NewAllocator(ctx, db, log)
}

// NewGameClock returns the in-game clock over the wall clock.
func NewGameClock() *task.GameClock {
	return task.NewGameClock(time.Now)
}

// NewPlayerClock returns the per-player day/night and activity notices
// driven by clock.
func NewPlayerClock(clock *task.GameClock, state *world.State) (*task.PlayerClock, error) {
	return task.NewPlayerClock(clock, state, network.NewPlayerClockEffects(state))
}

// NewShadowItems returns the shadow-item countdown reporting through
// effects.
func NewShadowItems(effects *network.TaskEffects) (*task.ShadowItems, error) {
	return task.NewShadowItems(effects)
}

// NewEffectEnv builds the context every effect list on this server shares:
// the effect ticker, the CancelLesserEffect switch, and the in-game clock
// <game night=.../> stat conditions and melee hit chance read.
func NewEffectEnv(effects *task.Effects, clock *task.GameClock, gameplay GameplayConfig) effect.Env {
	return effect.Env{Activity: effects, KeepLesser: !gameplay.CancelLesserEffect, Night: clock}
}
