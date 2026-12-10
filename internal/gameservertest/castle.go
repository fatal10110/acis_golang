package gameservertest

import (
	"testing"

	castledata "github.com/fatal10110/acis_golang/internal/gameserver/model/residence/castle"
	"github.com/fatal10110/acis_golang/internal/gameserver/network"
	"github.com/fatal10110/acis_golang/internal/gameserver/siege"
	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
)

// WithCastles loads castles as the castle data; without it the server has
// no castle.
func WithCastles(castles *castledata.Table) Option {
	return func(o *options) { o.castles = castles }
}

// WithSieges runs the castle sieges with cfg over the WithCastles castles,
// each turning on the WithZones siege zone of its castle; without it the
// server runs no siege.
func WithSieges(cfg siege.Config) Option {
	return func(o *options) { o.sieges = &cfg }
}

// startSieges runs the calendars of the sieges WithSieges asked for on
// queue, as the boot path does once their registrations are restored.
func startSieges(t *testing.T, sieges *siege.Engine, queue *sim.Queue, gcl *network.GameClientLink) {
	t.Helper()
	if sieges == nil {
		return
	}
	cleanup(t, queue.Close)
	sieges.Start(queue, network.SiegeNotifier(gcl))
}

// PlayerSiegeState returns the siege state of the online player objID.
func (s *Server) PlayerSiegeState(tb testing.TB, objID int32) int32 {
	tb.Helper()
	return s.onlineCharacter(tb, objID).SiegeState()
}

// PlayerSkillLevel returns the level the online player objID knows skillID
// at, 0 when it does not know it.
func (s *Server) PlayerSkillLevel(tb testing.TB, objID int32, skillID int) int {
	tb.Helper()
	return s.onlineCharacter(tb, objID).SkillLevel(skillID)
}
