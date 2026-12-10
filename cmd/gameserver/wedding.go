package main

import (
	"context"

	"github.com/rs/zerolog"
	"go.uber.org/fx"

	"github.com/fatal10110/acis_golang/internal/config"
	"github.com/fatal10110/acis_golang/internal/gameserver/app"
	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	"github.com/fatal10110/acis_golang/internal/gameserver/wedding"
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
