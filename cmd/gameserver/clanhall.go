package main

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/fatal10110/acis_golang/internal/gameserver/app"
	"github.com/fatal10110/acis_golang/internal/gameserver/clan"
	"github.com/fatal10110/acis_golang/internal/gameserver/clanhall"
	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/zone"
	"github.com/fatal10110/acis_golang/internal/gameserver/network"
	"github.com/fatal10110/acis_golang/internal/gameserver/persist"
	"github.com/fatal10110/acis_golang/internal/gameserver/script"
	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
	"github.com/rs/zerolog"
	"go.uber.org/fx"
)

// provideClanHallFunctions restores the functions each owned clan hall
// rents, once the clans own their halls, writing through the persistence
// worker.
func provideClanHallFunctions(ctx app.BootContext, pool *sql.DB, worker *persist.Worker, data *app.Data, clans *clan.Service, log zerolog.Logger) (*clanhall.Functions, error) {
	fns := clanhall.New(data.ClanHalls, data.ClanHallDecos, clans.Table(), gamesql.NewClanHallFunctionStore(pool), worker, log)
	if err := fns.Restore(ctx); err != nil {
		return nil, fmt.Errorf("restore clan hall functions: %w", err)
	}
	return fns, nil
}

// startClanHallFunctions charges the clan hall function fees from the
// clan warehouses through link before any character can log in; on
// shutdown it stops them.
func startClanHallFunctions(lc fx.Lifecycle, fns *clanhall.Functions, link *network.GameClientLink, pool *sim.Pool) {
	queue := pool.NewQueue("clanhall-functions")
	lc.Append(fx.Hook{
		OnStart: func(context.Context) error {
			fns.Start(queue, network.ClanHallBank(link))
			return nil
		},
		OnStop: func(context.Context) error {
			queue.Close()
			return nil
		},
	})
}

// provideClanHalls restores the clan halls' owners, leases and auctions,
// and the hall sieges' attackers and Rainbow Springs decrees, once the
// clans own their halls, writing through the persistence worker.
func provideClanHalls(ctx app.BootContext, pool *sql.DB, worker *persist.Worker, data *app.Data, clans *clan.Service, fns *clanhall.Functions, log zerolog.Logger) (*clanhall.Halls, error) {
	store := gamesql.NewClanHallStore(pool)
	halls := clanhall.NewHalls(data.ClanHalls, clans.Table(), fns, store, worker, log)
	if err := halls.Restore(ctx); err != nil {
		return nil, fmt.Errorf("restore clan halls: %w", err)
	}
	if err := halls.RestoreSieges(ctx, store); err != nil {
		return nil, fmt.Errorf("restore clan hall sieges: %w", err)
	}
	return halls, nil
}

// startClanHalls runs the clan hall leases and auctions, paid and refunded
// through the clan warehouses of link, and the hall sieges with the
// siege.properties hall settings, each over its hall's siege zone and run
// by the hall script that binds it, before any character can log in; on
// shutdown it stops them.
func startClanHalls(lc fx.Lifecycle, paths app.Paths, data *app.Data, halls *clanhall.Halls, scripts *script.Registry, link *network.GameClientLink, pool *sim.Pool, log zerolog.Logger) error {
	cfg, err := loadHallSiegeConfig(paths, log)
	if err != nil {
		return err
	}
	var fields []*zone.Siege
	if data.Zones != nil {
		fields = zone.OfKind[*zone.Siege](data.Zones)
	}
	queue := pool.NewQueue("clanhalls")
	lc.Append(fx.Hook{
		OnStart: func(context.Context) error {
			halls.Start(queue, network.ClanHallBank(link), network.ClanHallNotifier(link), network.ClanHallGrounds(link))
			scripts.BindHallSieges()
			halls.RunSieges(cfg, network.ClanHallSiegeNotifier(link), fields)
			return nil
		},
		OnStop: func(context.Context) error {
			queue.Close()
			return nil
		},
	})
	return nil
}
