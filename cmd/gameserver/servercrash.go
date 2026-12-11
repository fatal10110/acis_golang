package main

import (
	"context"

	"github.com/fatal10110/acis_golang/internal/gameserver/app"
	"github.com/rs/zerolog"
	"go.uber.org/fx"
)

// clearServerSessionOnStop registers the stop hook that records a clean
// shutdown. It is registered before every hook that saves, so, stop hooks
// running in reverse, it runs after all of them, the last write before the
// database closes: a shutdown cut off in its saves leaves the flag set. A
// boot that failed before markServerSession ran leaves the flag as the
// previous session left it.
func clearServerSessionOnStop(lc fx.Lifecycle, s *app.ServerSession, log zerolog.Logger) {
	lc.Append(fx.Hook{
		OnStop: func(ctx context.Context) error {
			if !s.Marked {
				return nil
			}
			saveOnStop(ctx, shutdownSaveTimeout, log, "clear server crash flag", s.Store.MarkStopped)
			return nil
		},
	})
}

// markServerSession, the last start hook before the game listener opens,
// logs a crash of the previous session or else sets the crash flag for this
// one. A database error is logged and does not fail boot.
func markServerSession(lc fx.Lifecycle, s *app.ServerSession, log zerolog.Logger) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			s.Marked = true
			crashed, err := s.Store.MarkRunning(ctx)
			switch {
			case err != nil:
				log.Error().Err(err).Msg("server crash flag")
			case crashed:
				log.Info().Msg("Server crashed on last session!")
			}
			return nil
		},
	})
}
