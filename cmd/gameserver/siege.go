package main

import (
	"context"
	"time"

	"github.com/rs/zerolog"
	"go.uber.org/fx"

	"github.com/fatal10110/acis_golang/internal/config"
	"github.com/fatal10110/acis_golang/internal/gameserver/app"
	"github.com/fatal10110/acis_golang/internal/gameserver/clanhall"
	"github.com/fatal10110/acis_golang/internal/gameserver/network"
	"github.com/fatal10110/acis_golang/internal/gameserver/siege"
	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
)

// loadSiegeConfig reads the siege.properties castle siege settings, with
// the shipped defaults for a missing key.
func loadSiegeConfig(paths app.Paths, log zerolog.Logger) (siege.Config, error) {
	props, err := config.LoadFile(paths.SiegeConfigPath, log)
	if err != nil {
		return siege.Config{}, err
	}
	f := config.NewFields(props, "siege")
	def := siege.DefaultConfig()
	cfg := siege.Config{
		Length:          time.Duration(f.Int("SiegeLength", int(def.Length/time.Minute))) * time.Minute,
		MinClanLevel:    f.Int("SiegeClanMinLevel", def.MinClanLevel),
		MaxAttackers:    f.Int("AttackerMaxClans", def.MaxAttackers),
		MaxDefenders:    f.Int("DefenderMaxClans", def.MaxDefenders),
		AttackerRespawn: time.Duration(f.Int("AttackerRespawn", int(def.AttackerRespawn/time.Millisecond))) * time.Millisecond,
	}
	return cfg, f.Err()
}

// loadHallSiegeConfig reads the siege.properties siegable clan hall
// settings, with the shipped defaults for a missing key.
func loadHallSiegeConfig(paths app.Paths, log zerolog.Logger) (clanhall.SiegeConfig, error) {
	props, err := config.LoadFile(paths.SiegeConfigPath, log)
	if err != nil {
		return clanhall.SiegeConfig{}, err
	}
	f := config.NewFields(props, "siege")
	def := clanhall.DefaultSiegeConfig()
	cfg := clanhall.SiegeConfig{
		MinClanLevel: f.Int("ChSiegeClanMinLevel", def.MinClanLevel),
		MaxAttackers: f.Int("ChAttackerMaxClans", def.MaxAttackers),
	}
	return cfg, f.Err()
}

// startSieges runs the siege calendars, telling the world through link,
// before any character can log in; on shutdown it stops them.
func startSieges(lc fx.Lifecycle, sieges *siege.Engine, link *network.GameClientLink, pool *sim.Pool) {
	queue := pool.NewQueue("sieges")
	lc.Append(fx.Hook{
		OnStart: func(context.Context) error {
			sieges.Start(queue, network.SiegeNotifier(link))
			return nil
		},
		OnStop: func(context.Context) error {
			queue.Close()
			return nil
		},
	})
}
