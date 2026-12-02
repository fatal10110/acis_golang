package gameservertest

import (
	"context"
	"database/sql"
	"sync"
	"testing"
	"time"

	"github.com/rs/zerolog"
	"go.uber.org/fx"

	"github.com/fatal10110/acis_golang/internal/gameserver/app"
	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	"github.com/fatal10110/acis_golang/internal/gameserver/network"
	"github.com/fatal10110/acis_golang/internal/gameserver/persist"
	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
	"github.com/fatal10110/acis_golang/internal/gameserver/skill/conditions"
	"github.com/fatal10110/acis_golang/internal/gameserver/skill/effect"
	"github.com/fatal10110/acis_golang/internal/gameserver/task"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
)

// BootGraph is the shared provider graph Boot builds its server from, with
// db, log and roots supplied in place of the production database pool,
// logger, config and datapack (#4709); Boot reads no config file, so its
// paths are empty. The production graph divergence test compares it with
// cmd/gameserver's.
func BootGraph(db *sql.DB, log zerolog.Logger, roots Roots) fx.Option {
	return fx.Options(fx.Supply(db, log, app.Paths{}, roots.Config, roots.Gameplay, roots.Data), app.Graph)
}

// graphValues are the values Boot takes from BootGraph.
type graphValues struct {
	fx.In

	Characters      *gamesql.CharacterStore
	Items           *gamesql.ItemStore
	Shortcuts       *gamesql.ShortcutStore
	Hennas          *gamesql.HennaStore
	RecipeBooks     *gamesql.RecipeBookStore
	Macros          *gamesql.MacroStore
	Bookmarks       *gamesql.BookmarkStore
	Recommendations *gamesql.RecommendationStore
	Quests          *gamesql.QuestStore
	Memos           *gamesql.MemoStore
	Subclasses      *gamesql.SubclassStore
	Pets            *gamesql.PetStore
	BossZones       *gamesql.BossZoneStore
	Couples         *gamesql.CoupleStore
	GroundItems     *gamesql.GroundItemStore
	Petitions       *gamesql.PetitionStore
	Relations       *gamesql.RelationStore
	Spawns          *gamesql.SpawnStore

	Persist    *persist.Worker
	ItemWrites *persist.Order
	Sessions   *network.SessionValidator

	State            *world.State
	Pool             *sim.Pool
	GameClock        *task.GameClock
	PlayerClock      *task.PlayerClock
	TaskEffects      *network.TaskEffects
	ShadowItems      *task.ShadowItems
	Effects          *task.Effects
	EffectEnv        effect.Env
	AI               *task.AI
	InventoryUpdates *task.InventoryUpdates
	PositionUpdates  *task.PositionUpdates
	NPCRegen         *task.NPCRegen

	Config   app.ServerConfig
	Gameplay app.GameplayConfig
	Data     *app.Data
}

// bootGraph is the started BootGraph app and the values Boot takes from it.
type bootGraph struct {
	graphValues

	// stop stops the app, running its providers' stop hooks; it runs once.
	// Boot registers it for cleanup where those hooks sit in the production
	// stop order. A Boot that fails before then still stops the app through
	// the cleanup buildGraph registers.
	stop func()
}

// clockSeams are Boot's decorations of the shared graph's clocks: the game
// clock reads now (WithGameClockNow or the driven clock; nil is the wall
// clock), and effect conditions read night (WithNight) instead of it, so a
// test's day and night never follow the wall clock unless it asks.
func clockSeams(now func() time.Time, night conditions.NightSource) fx.Option {
	return fx.Decorate(
		func(*task.GameClock) *task.GameClock { return task.NewGameClock(now) },
		func(env effect.Env) effect.Env {
			env.Night = night
			return env
		},
	)
}

// buildGraph builds and starts BootGraph over db, log and roots, with seams
// decorating its values.
func buildGraph(t *testing.T, db *sql.DB, log zerolog.Logger, roots Roots, seams ...fx.Option) bootGraph {
	t.Helper()
	var values graphValues
	graph := fx.New(BootGraph(db, log, roots), fx.Options(seams...), fx.NopLogger, fx.Invoke(func(v graphValues) { values = v }))
	if err := graph.Err(); err != nil {
		t.Fatalf("build the shared provider graph: %v", err)
	}
	if err := graph.Start(context.Background()); err != nil {
		t.Fatalf("start the shared provider graph: %v", err)
	}
	stop := sync.OnceFunc(func() {
		ctx, cancel := context.WithTimeout(context.Background(), shutdownDrainTimeout)
		defer cancel()
		if err := graph.Stop(ctx); err != nil {
			t.Errorf("stop the shared provider graph: %v", err)
		}
	})
	cleanup(t, stop)
	return bootGraph{graphValues: values, stop: stop}
}
