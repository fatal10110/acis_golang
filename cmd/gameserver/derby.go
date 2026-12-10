package main

import (
	"github.com/rs/zerolog"
	"go.uber.org/fx"

	"github.com/fatal10110/acis_golang/internal/gameserver/derby"
)

// startDerbyTrack runs the race countdown while the server runs.
func startDerbyTrack(lc fx.Lifecycle, track *derby.Track, log zerolog.Logger) {
	startTicker(lc, log, track.Start)
}
