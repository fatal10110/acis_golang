package main

import (
	"context"

	"github.com/rs/zerolog"
	"go.uber.org/fx"

	"github.com/fatal10110/acis_golang/internal/gameserver/app"
	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/zone"
	"github.com/fatal10110/acis_golang/internal/gameserver/raidpoint"
)

// startRaidPoints restores the raid points before any character can log
// in. Their writes need no stop step: the persistence worker, stopped
// after the game server, lands whatever is still queued.
func startRaidPoints(lc fx.Lifecycle, points *raidpoint.Points) {
	lc.Append(fx.Hook{OnStart: points.Restore})
}

// startBossZones gives the players allowed into a boss zone before the
// last shutdown their permission back, and saves the allowed players once
// the game server has let every player go: those of the boss zones held
// then, which a zone reload may have read anew.
func startBossZones(lc fx.Lifecycle, data *app.Data, store *gamesql.BossZoneStore, log zerolog.Logger) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			return store.Restore(ctx, zone.OfKind[*zone.Boss](data.Zones))
		},
		OnStop: func(ctx context.Context) error {
			saveOnStop(ctx, shutdownSaveTimeout, log, "save boss zones", func(ctx context.Context) error {
				return store.SaveZones(ctx, zone.OfKind[*zone.Boss](data.Zones))
			})
			return nil
		},
	})
}
