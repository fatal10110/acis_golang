package main

import (
	"context"

	"github.com/rs/zerolog"
	"go.uber.org/fx"

	"github.com/fatal10110/acis_golang/internal/gameserver/app"
	"github.com/fatal10110/acis_golang/internal/gameserver/clanhall"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/zone"
	"github.com/fatal10110/acis_golang/internal/gameserver/network"
	"github.com/fatal10110/acis_golang/internal/gameserver/script"
	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
)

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

// startClanHalls runs the clan hall leases and auctions, paid and refunded
// through the clan warehouses of link, and the hall sieges with the
// siege.properties hall settings, each over its hall's siege zone and run
// by the hall script that binds it, before any character can log in; on
// shutdown it stops them.
func startClanHalls(lc fx.Lifecycle, files app.ConfigFiles, data *app.Data, halls *clanhall.Halls, scripts *script.Registry, link *network.GameClientLink, pool *sim.Pool, log zerolog.Logger) error {
	cfg, err := loadHallSiegeConfig(files)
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
