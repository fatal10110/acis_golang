package main

import (
	"context"

	"github.com/fatal10110/acis_golang/internal/commons/idfactory"
	"github.com/fatal10110/acis_golang/internal/config"
	"github.com/fatal10110/acis_golang/internal/gameserver/app"
	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	"github.com/fatal10110/acis_golang/internal/gameserver/persist"
	"github.com/fatal10110/acis_golang/internal/gameserver/wedding"
	"github.com/rs/zerolog"
	"go.uber.org/fx"
)

// loadWeddingConfig reads the npcs.properties WeddingPrice (default
// 1000000), WeddingAllowSameSex (default false) and WeddingFormalWear
// (default true) keys. A malformed price fails boot.
func loadWeddingConfig(paths app.Paths, log zerolog.Logger) (wedding.Config, error) {
	props, err := config.LoadFile(paths.NpcsConfigPath, log)
	if err != nil {
		return wedding.Config{}, err
	}
	def := wedding.DefaultConfig()
	f := config.NewFields(props, "wedding")
	cfg := wedding.Config{
		Price:      f.Int("WeddingPrice", def.Price),
		SameSex:    f.Bool("WeddingAllowSameSex", def.SameSex),
		FormalWear: f.Bool("WeddingFormalWear", def.FormalWear),
	}
	if err := f.Err(); err != nil {
		return wedding.Config{}, err
	}
	return cfg, nil
}

// provideWedding loads the couples stored in mods_wedding, numbering new
// ones from the id allocator, whose boot scan already counts the stored
// couple ids as used, and writing each couple on the persistence lanes as
// it is made or dissolved (#4706). A load that fails stops boot, so that
// the shutdown save cannot replace couples it never read.
func provideWedding(ctx app.BootContext, paths app.Paths, store *gamesql.CoupleStore, ids *idfactory.Allocator, worker *persist.Worker, log zerolog.Logger) (*wedding.Manager, error) {
	cfg, err := loadWeddingConfig(paths, log)
	if err != nil {
		return nil, err
	}
	couples, err := store.Load(ctx)
	if err != nil {
		return nil, err
	}
	log.Info().Int("count", len(couples)).Msg("wedding: loaded couples")
	return wedding.NewManager(cfg, ids, couples, nil, wedding.WithStore(store, worker, log)), nil
}

// startWedding stores every couple once more when the game server has let
// every player go: a final flush of the couples the persistence lanes
// already wrote as they were made and dissolved.
func startWedding(lc fx.Lifecycle, couples *wedding.Manager, store *gamesql.CoupleStore, log zerolog.Logger) {
	lc.Append(fx.Hook{
		OnStop: func(ctx context.Context) error {
			saveOnStop(ctx, shutdownSaveTimeout, log, "save couples", func(ctx context.Context) error {
				return store.Save(ctx, couples.Couples())
			})
			return nil
		},
	})
}
