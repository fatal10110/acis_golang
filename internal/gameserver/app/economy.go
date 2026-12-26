package app

import (
	"database/sql"
	"math/rand/v2"
	"time"

	"github.com/rs/zerolog"
	"go.uber.org/fx"

	"github.com/fatal10110/acis_golang/internal/gameserver/castle"
	"github.com/fatal10110/acis_golang/internal/gameserver/clan"
	"github.com/fatal10110/acis_golang/internal/gameserver/cursedweapon"
	"github.com/fatal10110/acis_golang/internal/gameserver/data/manager"
	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	"github.com/fatal10110/acis_golang/internal/gameserver/derby"
	"github.com/fatal10110/acis_golang/internal/gameserver/fishchamp"
	"github.com/fatal10110/acis_golang/internal/gameserver/hero"
	"github.com/fatal10110/acis_golang/internal/gameserver/lottery"
	"github.com/fatal10110/acis_golang/internal/gameserver/merchant"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/network"
	"github.com/fatal10110/acis_golang/internal/gameserver/olympiad"
	"github.com/fatal10110/acis_golang/internal/gameserver/persist"
	"github.com/fatal10110/acis_golang/internal/gameserver/raidpoint"
	"github.com/fatal10110/acis_golang/internal/gameserver/task"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
)

// economy provides the competitions and the money: heroes, the Olympiad,
// raid points, the cursed weapons, the lottery, the fishing championship,
// the monster race track and the shops. What the test harness replaces
// under them are the hero store, the lottery's and the championship's
// options, and the race runners and their draw.
var economy = fx.Provide(
	NewHeroStore,
	NewHeroes,
	NewOlympiad,
	NewRaidPoints,
	NewRaidKills,
	NewCursedWeapons,
	NewCursedDrops,
	NewLotteryOptions,
	NewLottery,
	NewFishingChampionshipOptions,
	NewFishingChampionship,
	NewDerbyField,
	NewDerbyTrack,
	NewMerchant,
)

// NewHeroStore returns the heroes table.
func NewHeroStore(db *sql.DB) hero.Store { return gamesql.NewHeroStore(db) }

// NewHeroes returns the heroes, persisting through store on worker's
// lanes, showing the clans clans holds and naming the raid bosses and
// castles of their diaries from data and castles.
func NewHeroes(cfg SocialConfig, store hero.Store, clans *clan.Service, data *Data, castles *castle.Manager, worker *persist.Worker, log zerolog.Logger) *hero.Manager {
	names := hero.TableNames{NPCs: data.NPCs, Castles: castles}
	return hero.New(store, clans.Table(), names, worker, cfg.HeroMinMatches, time.Now, log)
}

// NewOlympiad returns the Olympiad, persisting through the gameserver
// database on worker's lanes, announcing to every player in state,
// electing heroes at its end and running its calendar on a queue of
// queues.
func NewOlympiad(cfg SocialConfig, db *sql.DB, queues Executor, worker *persist.Worker, state *world.State, heroes *hero.Manager, log zerolog.Logger) *olympiad.Olympiad {
	return olympiad.New(cfg.Olympiad, gamesql.NewOlympiadStore(db), worker, network.NewOlympiadAnnouncer(state), heroes, queues.NewQueue("olympiad"), log)
}

// NewRaidPoints returns the players' raid points, persisting through the
// gameserver database on worker's lanes.
func NewRaidPoints(db *sql.DB, worker *persist.Worker, log zerolog.Logger) *raidpoint.Points {
	return raidpoint.New(gamesql.NewRaidPointStore(db), worker, log)
}

// NewRaidKills returns the credit of raid and grand boss kills: raid points
// to the killer's party, and entries in its nobles' hero diaries.
func NewRaidKills(points *raidpoint.Points, parties *network.Parties, heroes *hero.Manager) *raidpoint.Kills {
	return raidpoint.NewKills(points, parties, heroes)
}

// NewCursedWeapons returns the cursed weapons' lifecycle, persisting
// through the gameserver database on worker's lanes, or nil when cursed
// weapons are disabled. A former holder's release writes the holder's held
// row save ahead of it.
func NewCursedWeapons(db *sql.DB, data *Data, worker *persist.Worker, held *manager.CharacterSaves, clocks Clocks, log zerolog.Logger) *cursedweapon.Manager {
	if data.CursedWeapons == nil {
		return nil
	}
	weapons := cursedweapon.New(data.CursedWeapons, gamesql.NewCursedWeaponStore(db), worker, log, clocks.CursedWeapons)
	weapons.SetHeldSaves(held)
	return weapons
}

// NewCursedDrops returns the monster drops of weapons, landing by the NPCs'
// geodata, numbered from opts and announced to every player in state. A nil
// weapons drops none.
func NewCursedDrops(weapons *cursedweapon.Manager, state *world.State, ground *task.GroundItems, resources NpcResources, data *Data, opts PlayerServiceOptions, log zerolog.Logger) *cursedweapon.MonsterDrops {
	return cursedweapon.NewMonsterDrops(weapons, state, ground, resources.Geo, data.Items, opts.IDs.NextID, network.NewCursedDropAnnouncer(state), log)
}

// LotteryOptions adjust the lottery; the test harness replaces them.
type LotteryOptions []lottery.Option

// NewLotteryOptions adjusts nothing.
func NewLotteryOptions() LotteryOptions { return nil }

// NewLottery returns the Lucky Lottery, persisting through the gameserver
// database on worker's lanes, announcing to every player in state, running
// its calendar on a queue of queues and counting the tickets items has yet to
// save.
func NewLottery(cfg SocialConfig, db *sql.DB, queues Executor, worker *persist.Worker, state *world.State, items *task.ItemInstances, opts LotteryOptions, log zerolog.Logger) *lottery.Lottery {
	return lottery.New(cfg.Lottery, gamesql.NewLotteryStore(db), worker, network.NewLotteryAnnouncer(state), queues.NewQueue("lottery"), log, append([]lottery.Option{lottery.WithUnsavedItems(items)}, opts...)...)
}

// FishingChampionshipOptions adjust the fishing championship; the test
// harness replaces them.
type FishingChampionshipOptions []fishchamp.Option

// NewFishingChampionshipOptions adjusts nothing.
func NewFishingChampionshipOptions() FishingChampionshipOptions { return nil }

// NewFishingChampionship returns the fishing championship, saving through
// the gameserver database on worker's lanes and running its calendar on a
// queue of queues.
func NewFishingChampionship(cfg SocialConfig, db *sql.DB, queues Executor, worker *persist.Worker, opts FishingChampionshipOptions, log zerolog.Logger) *fishchamp.Championship {
	return fishchamp.New(cfg.FishingChampionship, gamesql.NewFishingChampionshipStore(db), worker, queues.NewQueue("fishchamp"), log, opts...)
}

// DerbyField is the monster race track's runners and the source its races
// are drawn from; the test harness replaces them.
type DerbyField struct {
	Runners []derby.Template
	Rand    derby.Rand
}

// NewDerbyField returns the loaded templates of npcs 31003 to 31026,
// drawn at random.
func NewDerbyField(data *Data) DerbyField {
	return DerbyField{Runners: derbyRunnerTemplates(data.NPCs), Rand: rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))}
}

// derbyRunnerTemplates returns the loaded runner templates in npc id
// order; an id with no template is left out.
func derbyRunnerTemplates(npcs *npc.Table) []derby.Template {
	var out []derby.Template
	for id := derby.FirstRunnerID; id <= derby.LastRunnerID; id++ {
		tpl, ok := npcs.Get(id)
		if !ok {
			continue
		}
		out = append(out, derby.Template{NpcID: tpl.ID, Name: tpl.Name, CollisionHeight: tpl.CollisionHeight, CollisionRadius: tpl.CollisionRadius})
	}
	return out
}

// NewDerbyTrack builds the monster race track: its race records and stakes
// restored from mdt_history and mdt_bets, and its runners field's,
// numbered from ids.
func NewDerbyTrack(ctx BootContext, db *sql.DB, field DerbyField, data *Data, ids ObjectIDs, state *world.State, log zerolog.Logger) (*derby.Track, error) {
	return derby.New(ctx, gamesql.NewDerbyStore(db), field.Runners, ids, network.DerbySink(state, data.Zones), field.Rand, log)
}

// NewMerchant builds the merchant service over the loaded buylists, with
// each limited product's count restored from the buylists rows saved
// before the last shutdown.
func NewMerchant(ctx BootContext, data *Data, db *sql.DB, worker *persist.Worker, ids ObjectIDs, gameplay GameplayConfig, clocks Clocks, log zerolog.Logger) (*merchant.Service, *merchant.Stock, error) {
	stock := merchant.NewStock(data.BuyLists, gamesql.NewBuyListStore(db), worker, clocks.BuyLists, log)
	if err := stock.Restore(ctx); err != nil {
		return nil, nil, err
	}
	return merchant.NewService(data.BuyLists, stock, ids, gameplay.Merchant), stock, nil
}
