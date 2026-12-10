package main

import (
	"github.com/rs/zerolog"
	"go.uber.org/fx"

	"github.com/fatal10110/acis_golang/internal/gameserver/cursedweapon"
	"github.com/fatal10110/acis_golang/internal/gameserver/network"
)

// startCursedWeapons restores the held cursed weapons before any character
// can log in, then runs their timers. Their writes need no stop step: the
// persistence worker, stopped after the game server, lands whatever is
// still queued.
func startCursedWeapons(lc fx.Lifecycle, weapons *cursedweapon.Manager, link *network.GameClientLink, log zerolog.Logger) {
	if weapons == nil {
		return
	}
	lc.Append(fx.Hook{OnStart: weapons.Restore})
	startTicker(lc, log, link.StartCursedWeapons)
}
