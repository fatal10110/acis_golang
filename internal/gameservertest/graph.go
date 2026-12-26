package gameservertest

import (
	"context"
	"database/sql"
	"sync"
	"testing"
	"time"

	"github.com/rs/zerolog"
	"go.uber.org/fx"

	"github.com/fatal10110/acis_golang/internal/gameserver/announcement"
	"github.com/fatal10110/acis_golang/internal/gameserver/app"
	"github.com/fatal10110/acis_golang/internal/gameserver/boat"
	"github.com/fatal10110/acis_golang/internal/gameserver/castle"
	"github.com/fatal10110/acis_golang/internal/gameserver/castlemanor"
	"github.com/fatal10110/acis_golang/internal/gameserver/clan"
	"github.com/fatal10110/acis_golang/internal/gameserver/clanhall"
	"github.com/fatal10110/acis_golang/internal/gameserver/craft"
	"github.com/fatal10110/acis_golang/internal/gameserver/cursedweapon"
	datacache "github.com/fatal10110/acis_golang/internal/gameserver/data/cache"
	gamemanager "github.com/fatal10110/acis_golang/internal/gameserver/data/manager"
	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	"github.com/fatal10110/acis_golang/internal/gameserver/derby"
	"github.com/fatal10110/acis_golang/internal/gameserver/doors"
	"github.com/fatal10110/acis_golang/internal/gameserver/festival"
	"github.com/fatal10110/acis_golang/internal/gameserver/fishchamp"
	"github.com/fatal10110/acis_golang/internal/gameserver/gatekeeper"
	"github.com/fatal10110/acis_golang/internal/gameserver/hero"
	"github.com/fatal10110/acis_golang/internal/gameserver/inventory"
	"github.com/fatal10110/acis_golang/internal/gameserver/killreward"
	"github.com/fatal10110/acis_golang/internal/gameserver/lottery"
	"github.com/fatal10110/acis_golang/internal/gameserver/merchant"
	petmodel "github.com/fatal10110/acis_golang/internal/gameserver/model/actor/pet"
	"github.com/fatal10110/acis_golang/internal/gameserver/multisell"
	"github.com/fatal10110/acis_golang/internal/gameserver/network"
	"github.com/fatal10110/acis_golang/internal/gameserver/olympiad"
	"github.com/fatal10110/acis_golang/internal/gameserver/persist"
	"github.com/fatal10110/acis_golang/internal/gameserver/playersave"
	"github.com/fatal10110/acis_golang/internal/gameserver/raidpoint"
	"github.com/fatal10110/acis_golang/internal/gameserver/request"
	"github.com/fatal10110/acis_golang/internal/gameserver/roster"
	"github.com/fatal10110/acis_golang/internal/gameserver/schemebuffer"
	"github.com/fatal10110/acis_golang/internal/gameserver/script"
	"github.com/fatal10110/acis_golang/internal/gameserver/sevensigns"
	"github.com/fatal10110/acis_golang/internal/gameserver/siege"
	"github.com/fatal10110/acis_golang/internal/gameserver/signspriest"
	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
	skillstate "github.com/fatal10110/acis_golang/internal/gameserver/skill"
	"github.com/fatal10110/acis_golang/internal/gameserver/skill/effect"
	"github.com/fatal10110/acis_golang/internal/gameserver/social/petition"
	"github.com/fatal10110/acis_golang/internal/gameserver/social/relation"
	"github.com/fatal10110/acis_golang/internal/gameserver/symbolmaker"
	"github.com/fatal10110/acis_golang/internal/gameserver/task"
	"github.com/fatal10110/acis_golang/internal/gameserver/wedding"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
	"github.com/fatal10110/acis_golang/shared/skill/conditions"
)

// BootGraph is the shared provider graph Boot builds its server from, with
// db, log and roots supplied in place of the production database pool,
// logger, config and datapack (#4709); Boot reads no config file, so its
// paths are empty. The production graph divergence test compares it with
// cmd/gameserver's.
func BootGraph(db *sql.DB, log zerolog.Logger, roots Roots) fx.Option {
	return fx.Options(
		fx.Supply(db, log, app.Paths{}, roots.Config, roots.Gameplay, roots.Social, roots.Data, roots.PvPFlags, roots.GroundItems, roots.BufferSkills, roots.Announcements),
		fx.Supply(roots.SpawnList, roots.BoatRoutes, roots.KillRewards, roots.Pet, roots.Spellbooks, roots.Festival, roots.SignsPriest),
		fx.Supply(roots.Scripts, roots.EventRules, roots.QuestRates),
		// Boot reads no file: its properties files are nil, the //reload hooks
		// are WithDataReloads', and the audit, item and chat logs stay
		// off (Boot's link configuration takes its own).
		fx.Supply(roots.Reloads, app.ConfigFiles{}, app.GMAuditLog{}, app.ChatLog{}, app.ItemLog{}),
		app.Graph,
		// The caches the graph loads from Paths are the fixtures' instead; the
		// loaders never run.
		fx.Decorate(
			func() *datacache.HTML { return roots.HTML },
			func() *datacache.Crests { return roots.Crests },
		),
	)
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

	Roster         *roster.Roster
	CharacterSaves *gamemanager.CharacterSaves
	PlayerSaves    *playersave.Service
	Skills         *skillstate.Persistence

	Clocks           app.Clocks
	Executor         app.Executor
	Ground           *task.GroundItems
	ItemInstances    *task.ItemInstances
	PvPFlags         *task.PvPFlags
	Water            *task.Water
	AttackStance     *task.AttackStance
	Autosave         *task.Autosave
	Walker           *task.Walker
	Decay            *task.Decay
	Respawn          *task.Respawn
	DoorTimers       *task.Door
	DoorTimerEffects *app.DoorTimerEffects
	DoorRegen        *task.DoorRegen

	Config   app.ServerConfig
	Gameplay app.GameplayConfig
	Data     *app.Data

	Registry   *script.Registry
	Journals   *script.Quests
	Env        *script.Env
	Events     *script.EventBook
	QuestRates *script.RateBook
	HTML       *datacache.HTML

	// The services only their option asks for: nil without it.
	Sieges      *siege.Engine
	CastleManor *castlemanor.Manager
	Lottery     *lottery.Lottery
	FishChamp   *fishchamp.Championship
	Derby       *derby.Track

	Clans         *clan.Service
	Castles       *castle.Manager
	WorldObjects  *doors.WorldObjects
	Boats         *boat.Fleet
	HallFunctions *clanhall.Functions
	Halls         *clanhall.Halls

	SevenSigns  *sevensigns.State
	Festival    *festival.Manager
	KillRewards killreward.Config
	Pet         petmodel.Config
	Spellbooks  modelskill.BookPolicy
	SignsPriest signspriest.Config

	Friends       *relation.Manager
	PetitionBook  *petition.Manager
	Wedding       *wedding.Manager
	Board         app.CommunityBoard
	Announcements *announcement.Registry
	SchemeBuffer  *schemebuffer.Manager

	Heroes        *hero.Manager
	Olympiad      *olympiad.Olympiad
	RaidPoints    *raidpoint.Points
	RaidKills     *raidpoint.Kills
	CursedWeapons *cursedweapon.Manager
	CursedDrops   *cursedweapon.MonsterDrops
	Merchant      *merchant.Service
	BuyListStock  *merchant.Stock

	PlayerServices app.PlayerServiceOptions
	Inventory      *inventory.Service
	Trades         *request.Book
	Parties        *network.Parties
	Duels          *network.Duels
	Craft          *craft.Service
	Symbols        *symbolmaker.Service
	Gatekeeper     *gatekeeper.Service
	Multisell      *multisell.Service
}

// bootGraph is the started BootGraph app and the values Boot takes from it.
type bootGraph struct {
	graphValues

	// link is the game client link, built from the configuration
	// bootLink's seam gives.
	link *network.GameClientLink

	// stop stops the app, running its providers' stop hooks; it runs once.
	// Boot registers it for cleanup where those hooks sit in the production
	// stop order. A Boot that fails before then still stops the app through
	// the cleanup buildGraph registers.
	stop func()
}

// clockSeams are Boot's decorations of the shared graph's clocks: the game
// clock reads now (WithGameClockNow or the harness clock), and effect conditions read night (WithNight) instead of it, so a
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

// taskClocks are the clocks of the tasks the harness also moves on their
// own, ahead of the harness clock.
type taskClocks struct {
	autosave, doorTimers, doorRegen *ownClock
}

func newTaskClocks(clock harnessClock) taskClocks {
	return taskClocks{autosave: clock.own(), doorTimers: clock.own(), doorRegen: clock.own()}
}

// subsystemClocks are every subsystem's clock without an option of its own:
// the harness clock, under the lead the harness gave the tasks in own.
func subsystemClocks(clock harnessClock, own taskClocks) app.Clocks {
	return app.Clocks{
		GroundItems:  clock.Now,
		PvPFlags:     clock.Now,
		Water:        clock.Now,
		AttackStance: clock.Now,
		Autosave:     own.autosave.Now,
		Walker:       clock.Now,
		Decay:        clock.Now,
		Respawn:      clock.Now,
		DoorTimers:   own.doorTimers.Now,
		DoorRegen:    own.doorRegen.Now,

		Clans:         clock.Now,
		ClanHalls:     clock.Now,
		CursedWeapons: clock.Now,
		Wedding:       clock.Now,
		BuyLists:      clock.Now,
		Requests:      clock.Now,
		Teleports:     clock.Now,
		Playtime:      clock.Now,
		ItemEntries:   clock.Now,

		SevenSigns: clock.Now,
		Festival:   clock.Now,
	}
}

// taskSeams are Boot's decorations under the shared graph's characters and
// timed tasks:
//   - every task and subsystem reads the harness clock, the autosave and
//     door tasks with the lead the harness gave them (taskClocks);
//   - an option replaces the clock of its own subsystem: WithWater,
//     WithAttackStanceClock, WithClanClock, WithCursedWeaponClock,
//     WithTradeClock (the requests between two players, marriage included),
//     WithTeleports, WithBuyListClock, WithSevenSignsClock and
//     WithFestivalClock;
//   - the executor is the one WithRealPool or SimExecutorEnv selects;
//   - ids numbers new characters, and the roster's store runs the
//     WithSelectionHold, WithCharacterCreateHold and WithCharacterLoadHold
//     holds;
//   - the skill persistence is WithSkills', or reads known skills through
//     WithSlowStores' delay;
//   - item flushes go through WithItemFlushFault;
//   - walkers take WithWalkerPath's paths, or straight ones over open ground.
func taskSeams(t *testing.T, o *options, ids *sequentialIDs, clock harnessClock, own taskClocks) fx.Option {
	return fx.Decorate(
		func(app.Clocks) app.Clocks {
			c := subsystemClocks(clock, own)
			if o.waterNow != nil {
				c.Water = o.waterNow
			}
			if o.attackStanceNow != nil {
				c.AttackStance = o.attackStanceNow
			}
			if o.clanClock != nil {
				c.Clans = o.clanClock
			}
			if o.cursedWeaponClock != nil {
				c.CursedWeapons = o.cursedWeaponClock
			}
			if o.tradeClock != nil {
				c.Wedding = o.tradeClock
				c.Requests = o.tradeClock
			}
			if o.teleportClock != nil {
				c.Teleports = o.teleportClock
			}
			if o.merchant.now != nil {
				c.BuyLists = o.merchant.now
			}
			if o.sevenSignsClock != nil {
				c.SevenSigns = o.sevenSignsClock
			}
			if o.festivalClock != nil {
				c.Festival = o.festivalClock
			}
			return c
		},
		func(pool *sim.Pool) app.Executor {
			return newQueues(t, pool, o.realPool, clock)
		},
		// Neither takes the value it replaces, so the graph never builds
		// the production id allocator, which would scan the database.
		func() app.ObjectIDs { return ids },
		func(store *gamesql.CharacterStore) roster.CharacterStore {
			return holdingCharacterStore{CharacterStore: store, hold: o.selectionHold, holding: &o.selectionHolds, createHold: o.characterCreateHold, loadHold: o.characterLoadHold}
		},
		func(shared *skillstate.Persistence, db *sql.DB, data *app.Data, gameplay app.GameplayConfig, worker *persist.Worker, held *gamemanager.CharacterSaves, log zerolog.Logger) (*skillstate.Persistence, error) {
			skills := o.skills
			if skills == nil {
				if o.slowStores <= 0 {
					return shared, nil
				}
				known := slowCharacterSkillStore{CharacterSkillStore: gamesql.NewCharacterSkillStore(db), delay: o.slowStores}
				skills = skillstate.NewPersistence(gamesql.NewSkillSaveStore(db), data.Skills, known)
			}
			return skills, app.ConfigureSkillPersistence(skills, data, gameplay, worker, held, log)
		},
		func(flusher task.ItemFlusher) task.ItemFlusher {
			if o.itemFlushFault == nil {
				return flusher
			}
			return faultyItemFlusher{inner: flusher, fault: o.itemFlushFault}
		},
		func() task.WalkerPath {
			if o.walkerPath != nil {
				return o.walkerPath
			}
			return task.GeoPath{Geo: Geo{}}
		},
	)
}

// bootCalendar holds the Seven Signs and the festival for their timers,
// which wait for them to go idle. Boot sets both once the graph is built,
// before it starts either.
type bootCalendar struct {
	sevenSigns *sevensigns.State
	festival   *festival.Manager
}

// populationSeams are Boot's decorations under the shared graph's Seven
// Signs and NPC population:
//   - the Seven Signs and festival timers go through serviceTimer with
//     WithSevenSignsTimer's and WithFestivalTimer's hooks, and arm none
//     without one;
//   - the NPCs walk WithGeo's geodata and cast WithNpcSpawnSkills' skills,
//     none by default;
//   - the spawn_data rows are read and written only with WithSpawnData.
func populationSeams(o *options, calendar *bootCalendar) fx.Option {
	return fx.Decorate(
		func(_ app.ServiceTimers, queue app.SevenSignsQueue) app.ServiceTimers {
			return app.ServiceTimers{
				SevenSigns: serviceTimer[sevensigns.Timer](queue.Queue, o.sevenSignsTimer, func() { calendar.sevenSigns.WaitIdle() }),
				Festival:   serviceTimer[festival.Timer](queue.Queue, o.festivalTimer, func() { calendar.festival.WaitIdle() }),
			}
		},
		func() app.NpcResources {
			return app.NpcResources{Geo: bootGeo(o.geo), Skills: o.npcSpawnSkills}
		},
		func(shared app.SpawnData) app.SpawnData {
			if !o.spawnData {
				return app.SpawnData{}
			}
			return shared
		},
	)
}

// buildGraph builds and starts BootGraph over db, log and roots, with seams
// decorating its values, then builds what optional takes beyond them.
func buildGraph(t *testing.T, db *sql.DB, log zerolog.Logger, roots Roots, optional fx.Option, seams ...fx.Option) bootGraph {
	t.Helper()
	var values graphValues
	var link *network.GameClientLink
	graph := fx.New(BootGraph(db, log, roots), fx.Options(seams...), fx.NopLogger, fx.Invoke(func(v graphValues) { values = v }), fx.Populate(&link), optional)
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
	return bootGraph{graphValues: values, link: link, stop: stop}
}
