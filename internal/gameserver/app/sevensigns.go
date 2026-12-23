package app

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/rs/zerolog"
	"go.uber.org/fx"

	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	"github.com/fatal10110/acis_golang/internal/gameserver/festival"
	"github.com/fatal10110/acis_golang/internal/gameserver/network"
	"github.com/fatal10110/acis_golang/internal/gameserver/persist"
	"github.com/fatal10110/acis_golang/internal/gameserver/sevensigns"
	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
)

// calendar provides the Seven Signs and the Festival of Darkness on their
// shared queue. Neither is wired, restored or started here: each composition
// root wires both with WireSevenSigns, then restores and starts them once
// the rows they read are in place.
var calendar = fx.Provide(
	NewSevenSignsQueue,
	NewServiceTimers,
	NewSevenSignsState,
	NewFestival,
)

// SevenSignsQueue is the service queue the Seven Signs period changes and
// the festival's timers share, so the period changes driving the festival
// stay in order with its own steps.
type SevenSignsQueue struct{ *sim.Queue }

// NewSevenSignsQueue opens the Seven Signs and festival queue.
func NewSevenSignsQueue(queues Executor) SevenSignsQueue {
	return SevenSignsQueue{queues.NewQueue("sevensigns")}
}

// ServiceTimers schedule the next step of the Seven Signs and of the
// festival; nil runs each on its queue's timers.
type ServiceTimers struct {
	SevenSigns func(time.Duration, func()) sevensigns.Timer
	Festival   func(time.Duration, func()) festival.Timer
}

// NewServiceTimers returns the queues' own timers.
func NewServiceTimers() ServiceTimers { return ServiceTimers{} }

// NewSevenSignsState returns the Seven Signs state persisting through the
// gameserver database on worker, announcing period changes to every player
// in state and running them on queue.
func NewSevenSignsState(db *sql.DB, queue SevenSignsQueue, timers ServiceTimers, clocks Clocks, worker *persist.Worker, state *world.State, log zerolog.Logger) *sevensigns.State {
	return sevensigns.NewState(gamesql.NewSevenSignsStore(db), network.NewSevenSignsBroadcaster(state), log, clocks.SevenSigns, queue.Queue, worker, timers.SevenSigns)
}

// NewFestival returns the Festival of Darkness, persisting through the
// gameserver database on worker, following the Seven Signs calendar and
// running its steps on the Seven Signs' queue.
func NewFestival(cfg festival.Config, db *sql.DB, queue SevenSignsQueue, timers ServiceTimers, clocks Clocks, worker *persist.Worker, sevenSigns *sevensigns.State, log zerolog.Logger) *festival.Manager {
	return festival.New(cfg, gamesql.NewFestivalStore(db), sevenSigns, log, clocks.Festival, queue.Queue, worker, timers.Festival)
}

// SevenSignsCollaborators is what the Seven Signs period changes and the
// festival act on besides each other. Every one is required.
type SevenSignsCollaborators struct {
	// World is the players, clans and arenas the festival reaches.
	World festival.World
	// Online, Castles and Spawns are what the period changes act on.
	Online  sevensigns.Online
	Castles sevensigns.Castles
	Spawns  sevensigns.Spawns
}

// WireSevenSigns hands the period changes of state to fest and c, and fest
// the world it reaches. Each composition root calls it once, before it
// restores either: a restore without it fails.
func WireSevenSigns(state *sevensigns.State, fest *festival.Manager, c SevenSignsCollaborators) error {
	if err := fest.Wire(c.World); err != nil {
		return fmt.Errorf("wire seven signs: %w", err)
	}
	if err := state.Wire(sevensigns.Collaborators{Festival: fest, Online: c.Online, Castles: c.Castles, Spawns: c.Spawns}); err != nil {
		return fmt.Errorf("wire seven signs: %w", err)
	}
	return nil
}
