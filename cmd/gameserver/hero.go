package main

import (
	"context"

	"go.uber.org/fx"

	"github.com/fatal10110/acis_golang/internal/gameserver/hero"
	"github.com/fatal10110/acis_golang/internal/gameserver/network"
)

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
