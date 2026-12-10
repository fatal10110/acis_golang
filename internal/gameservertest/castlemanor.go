package gameservertest

import (
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/castlemanor"
	"github.com/fatal10110/acis_golang/internal/gameserver/network"
	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
)

// castleManorOptions is the manor WithCastleManor asks for.
type castleManorOptions struct {
	cfg   castlemanor.Config
	start time.Time
	opts  []castlemanor.Option
}

// WithCastleManor runs the castles' manor with cfg over the WithCastles
// castles and the WithManor seeds, restored from the database once the
// castles are, its cycle on an inline clock reading start that only
// Server.CastleManorClock moves; without it the server runs no manor.
func WithCastleManor(cfg castlemanor.Config, start time.Time, opts ...castlemanor.Option) Option {
	return func(o *options) { o.castleManor = &castleManorOptions{cfg: cfg, start: start, opts: opts} }
}

// startCastleManor starts the manor's cycle on a fresh inline clock, as the
// boot path does once the lists are restored. It returns the clock, nil
// without a manor.
func startCastleManor(t *testing.T, m *castlemanor.Manager, o *options, gcl *network.GameClientLink) *sim.Inline {
	t.Helper()
	if m == nil {
		return nil
	}
	clock := sim.NewInline(o.castleManor.start)
	queue := clock.NewQueue("castle-manor")
	cleanup(t, queue.Close)
	m.Start(queue, network.CastleManorEffects(gcl))
	return clock
}
