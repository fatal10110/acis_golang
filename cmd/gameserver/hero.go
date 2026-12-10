package main

import (
	"context"

	"github.com/rs/zerolog"
	"go.uber.org/fx"

	"github.com/fatal10110/acis_golang/internal/config"
	"github.com/fatal10110/acis_golang/internal/gameserver/app"
	"github.com/fatal10110/acis_golang/internal/gameserver/hero"
	"github.com/fatal10110/acis_golang/internal/gameserver/network"
	"github.com/fatal10110/acis_golang/internal/gameserver/olympiad"
)

// loadHeroMinMatches reads OlyMinMatchesToBeClassed from events.properties:
// the matches a noble needs to be elected hero, by default the Olympiad's
// own default.
func loadHeroMinMatches(paths app.Paths, log zerolog.Logger) (int, error) {
	props, err := config.LoadFile(paths.EventsConfigPath, log)
	if err != nil {
		return 0, err
	}
	f := config.NewFields(props, "events")
	n := f.Int("OlyMinMatchesToBeClassed", olympiad.DefaultConfig().MinMatches)
	return n, f.Err()
}

// startHeroes restores the heroes before any character can log in and lets
// an election reach the heroes online through link. At stop the heroes'
// messages are queued for storing; the persistence worker, stopped after
// the game server, lands that and whatever else is still queued.
func startHeroes(lc fx.Lifecycle, heroes *hero.Manager, link *network.GameClientLink) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			if err := heroes.Restore(ctx); err != nil {
				return err
			}
			heroes.Start(link)
			return nil
		},
		OnStop: func(context.Context) error {
			heroes.Shutdown()
			return nil
		},
	})
}
