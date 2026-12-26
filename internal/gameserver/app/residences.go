package app

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/rs/zerolog"
	"go.uber.org/fx"

	"github.com/fatal10110/acis_golang/internal/gameserver/castle"
	"github.com/fatal10110/acis_golang/internal/gameserver/castlemanor"
	"github.com/fatal10110/acis_golang/internal/gameserver/clan"
	"github.com/fatal10110/acis_golang/internal/gameserver/clanhall"
	datacache "github.com/fatal10110/acis_golang/internal/gameserver/data/cache"
	"github.com/fatal10110/acis_golang/internal/gameserver/data/manager"
	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/zone"
	"github.com/fatal10110/acis_golang/internal/gameserver/persist"
	"github.com/fatal10110/acis_golang/internal/gameserver/siege"
	skillstate "github.com/fatal10110/acis_golang/internal/gameserver/skill"
	"github.com/fatal10110/acis_golang/shared/model/skill"
)

// residences provides the clans and what they hold: castles, clan halls,
// sieges and the manor. Like worldCore, it only builds them; each
// composition root starts their calendars itself.
var residences = fx.Provide(
	NewRestorer,
	NewClans,
	NewCastles,
	NewClanHallFunctions,
	NewClanHalls,
	NewSieges,
	NewCastleManorOptions,
	NewCastleManor,
)

// Restorer runs the database restore a provider makes of the service it
// builds, where that restore reads rows tied to characters: clans, what
// they hold, and the community board. The server restores as each service
// is built; the test harness holds the restores until it has stored the
// rows its scenario seeds, then runs them in the order the services were
// built, which puts each after those it depends on.
type Restorer interface {
	Restore(restore func(context.Context) error) error
}

type bootRestorer struct{ ctx BootContext }

func (r bootRestorer) Restore(restore func(context.Context) error) error { return restore(r.ctx) }

// NewRestorer restores at once, under the boot deadline.
func NewRestorer(ctx BootContext) Restorer { return bootRestorer{ctx: ctx} }

// NewClans restores every clan from the database, after the id factory
// has dropped the clans whose leader no longer exists and the war
// penalties that ran out while the server was down, gives each owning clan
// its clan hall among the loaded halls (every stored hall when no clan
// hall data is loaded), clears the crest ids whose image the crest cache
// does not hold and the alliances whose leading clan no longer exists, and
// returns the clan service writing through the persistence worker; a
// member's removal writes the member's held row save ahead of it. A stored
// clan skill whose definition is not loaded is skipped.
func NewClans(restorer Restorer, db *sql.DB, ids ObjectIDs, worker *persist.Worker, held *manager.CharacterSaves, cfg SocialConfig, crests *datacache.Crests, data *Data, skills *skillstate.Persistence, clocks Clocks, log zerolog.Logger) (*clan.Service, error) {
	store := gamesql.NewClanStore(db)
	table := clan.NewTable()
	service := clan.NewService(table, store, worker, ids, cfg.Clan, clocks.Clans, log)
	service.SetHeldSaves(held)
	err := restorer.Restore(func(ctx context.Context) error {
		now := time.Now()
		if err := store.DeleteExpiredWars(ctx, now.UnixMilli()); err != nil {
			return fmt.Errorf("restore clans: %w", err)
		}
		snap, err := store.Load(ctx)
		if err != nil {
			return fmt.Errorf("restore clans: %w", err)
		}
		snap.KeepSkills(func(sk clan.Skill) bool {
			return skills.HasDefinition(skill.Ref{ID: skill.ID(sk.ID), Level: sk.Level})
		})
		clamped := table.Restore(snap, now, cfg.Clan.JoinDays)
		halls, err := store.LoadHallOwners(ctx)
		if err != nil {
			return fmt.Errorf("restore clans: %w", err)
		}
		var knownHall func(int32) bool
		if data.ClanHalls != nil {
			knownHall = func(id int32) bool {
				_, ok := data.ClanHalls.Get(int(id))
				return ok
			}
		}
		table.RestoreHalls(halls, knownHall)
		log.Info().Int("clans", table.Len()).Msg("clans loaded")
		service.StoreRestoredReputations(clamped)
		service.DropMissingCrests(crests)
		service.DropDanglingAlliances()
		return nil
	})
	if err != nil {
		return nil, err
	}
	return service, nil
}

// NewCastles restores every castle's stored state and owner, after the
// clans: an owner row naming a clan that is not loaded is skipped. Then it
// applies the stored control tower trap and gate upgrades, the gates' to
// the doors standing in the world. Each change is then written through the
// persistence worker.
func NewCastles(restorer Restorer, db *sql.DB, worker *persist.Worker, clans *clan.Service, data *Data, doors castle.Doors, log zerolog.Logger) (*castle.Manager, error) {
	store := gamesql.NewCastleStore(db)
	castles := castle.NewManager(data.Castles, clans.Table(), store, worker, log)
	err := restorer.Restore(func(ctx context.Context) error {
		rows, err := store.Load(ctx)
		if err != nil {
			return fmt.Errorf("restore castles: %w", err)
		}
		owners, err := store.LoadOwners(ctx)
		if err != nil {
			return fmt.Errorf("restore castles: %w", err)
		}
		castles.Restore(rows, owners)
		traps, err := store.LoadTrapUpgrades(ctx)
		if err != nil {
			return fmt.Errorf("restore castles: %w", err)
		}
		doorUpgrades, err := store.LoadDoorUpgrades(ctx)
		if err != nil {
			return fmt.Errorf("restore castles: %w", err)
		}
		castles.SetDoors(doors)
		castles.RestoreUpgrades(doorUpgrades, traps)
		log.Info().Int("castles", len(castles.All())).Msg("castles loaded")
		return nil
	})
	if err != nil {
		return nil, err
	}
	return castles, nil
}

// NewClanHallFunctions restores the functions each owned clan hall rents,
// once the clans own their halls, writing through the persistence worker.
func NewClanHallFunctions(restorer Restorer, db *sql.DB, worker *persist.Worker, data *Data, clans *clan.Service, log zerolog.Logger) (*clanhall.Functions, error) {
	fns := clanhall.New(data.ClanHalls, data.ClanHallDecos, clans.Table(), gamesql.NewClanHallFunctionStore(db), worker, log)
	err := restorer.Restore(func(ctx context.Context) error {
		if err := fns.Restore(ctx); err != nil {
			return fmt.Errorf("restore clan hall functions: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return fns, nil
}

// NewClanHalls restores the clan halls' owners, leases and auctions, and
// the hall sieges' attackers and Rainbow Springs decrees, once the clans
// own their halls, writing through the persistence worker.
func NewClanHalls(restorer Restorer, db *sql.DB, worker *persist.Worker, data *Data, clans *clan.Service, fns *clanhall.Functions, clocks Clocks, log zerolog.Logger) (*clanhall.Halls, error) {
	store := gamesql.NewClanHallStore(db)
	halls := clanhall.NewHalls(data.ClanHalls, clans.Table(), fns, store, worker, log)
	err := restorer.Restore(func(ctx context.Context) error {
		if err := halls.Restore(ctx, clocks.ClanHalls()); err != nil {
			return fmt.Errorf("restore clan halls: %w", err)
		}
		if err := halls.RestoreSieges(ctx, store); err != nil {
			return fmt.Errorf("restore clan hall sieges: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return halls, nil
}

// NewSieges restores the castle sieges' registrations, once the castles
// have their owners, writing through the persistence worker. Each siege
// turns on the siege zone of its castle.
func NewSieges(restorer Restorer, db *sql.DB, worker *persist.Worker, data *Data, cfg SocialConfig, clans *clan.Service, castles *castle.Manager, log zerolog.Logger) (*siege.Engine, error) {
	var fields []*zone.Siege
	if data.Zones != nil {
		fields = zone.OfKind[*zone.Siege](data.Zones)
	}
	sieges := siege.New(cfg.Siege, castles, clans.Table(), fields, gamesql.NewSiegeStore(db), worker, log)
	err := restorer.Restore(func(ctx context.Context) error {
		if err := sieges.Restore(ctx); err != nil {
			return fmt.Errorf("restore sieges: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return sieges, nil
}

// CastleManorOptions adjust the manor; the test harness replaces them.
type CastleManorOptions []castlemanor.Option

// NewCastleManorOptions adjusts nothing.
func NewCastleManorOptions() CastleManorOptions { return nil }

// NewCastleManor restores the castles' manor lists, once the castles are
// restored, saving through the persistence worker.
func NewCastleManor(restorer Restorer, cfg SocialConfig, db *sql.DB, worker *persist.Worker, castles *castle.Manager, clans *clan.Service, data *Data, opts CastleManorOptions, log zerolog.Logger) (*castlemanor.Manager, error) {
	m := castlemanor.New(cfg.CastleManor, data.Manors, castles, clans.Table(), gamesql.NewManorStore(db), worker, log, opts...)
	err := restorer.Restore(func(ctx context.Context) error {
		if err := m.Restore(ctx); err != nil {
			return fmt.Errorf("restore manor: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return m, nil
}
