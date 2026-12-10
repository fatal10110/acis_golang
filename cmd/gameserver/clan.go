package main

import (
	"context"

	"github.com/rs/zerolog"
	"go.uber.org/fx"

	"github.com/fatal10110/acis_golang/internal/config"
	"github.com/fatal10110/acis_golang/internal/gameserver/app"
	"github.com/fatal10110/acis_golang/internal/gameserver/clan"
	"github.com/fatal10110/acis_golang/internal/gameserver/network"
	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
)

// loadClanConfig reads the clans.properties clan and alliance penalties,
// dissolution delay, alliance size and clan warehouse withdrawal right the
// clan core uses and the players.properties clan skill item switch,
// with the shipped defaults for a missing key.
func loadClanConfig(paths app.Paths, log zerolog.Logger) (clan.Config, error) {
	props, err := config.LoadFile(paths.ClansConfigPath, log)
	if err != nil {
		return clan.Config{}, err
	}
	players, err := config.LoadFile(paths.PlayersConfigPath, log)
	if err != nil {
		return clan.Config{}, err
	}
	f := config.NewFields(props, "clans")
	cfg := clan.Config{
		JoinDays:                        f.Int("DaysBeforeJoinAClan", 5),
		CreateDays:                      f.Int("DaysBeforeCreateAClan", 10),
		MembersForWar:                   f.Int("ClanMembersForWar", 15),
		WarPenaltyDays:                  f.Int("ClanWarPenaltyWhenEnded", 5),
		LifeCrystalNeeded:               players.Bool("LifeCrystalNeeded", true),
		MembersCanWithdrawFromWarehouse: f.Bool("MembersCanWithdrawFromClanWH", false),
		AllyJoinDaysWhenLeft:            f.Int("DaysBeforeJoinAllyWhenLeaved", 1),
		AllyJoinDaysWhenDismissed:       f.Int("DaysBeforeJoinAllyWhenDismissed", 1),
		AcceptClanDaysWhenDismissed:     f.Int("DaysBeforeAcceptNewClanWhenDismissed", 1),
		CreateAllyDaysWhenDissolved:     f.Int("DaysBeforeCreateNewAllyWhenDissolved", 10),
		MaxClansInAlly:                  f.Int("MaxNumOfClansInAlly", 3),
		DissolveDays:                    f.Int("DaysToPassToDissolveAClan", 7),
	}
	return cfg, f.Err()
}

// startClanDissolutions arms the pending clan dissolutions before any
// character can log in, each destroying its clan through link once it comes
// due; on shutdown it stops them.
func startClanDissolutions(lc fx.Lifecycle, clans *clan.Service, link *network.GameClientLink, pool *sim.Pool) {
	queue := pool.NewQueue("clan-dissolution")
	lc.Append(fx.Hook{
		OnStart: func(context.Context) error {
			clans.StartDissolutions(queue, link)
			return nil
		},
		OnStop: func(context.Context) error {
			queue.Close()
			return nil
		},
	})
}
