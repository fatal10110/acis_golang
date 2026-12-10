package gameservertest

import (
	"context"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/social/petition"
)

// WithPetitionConfig replaces the shipped petition settings.
func WithPetitionConfig(cfg petition.Config) Option {
	return func(o *options) { o.petitionConfig = &cfg }
}

// SavePetitions writes every petition to the petition tables, as the
// shutdown save does. It first waits for the per-petition writes already
// queued on the persistence lanes, so none of them lands after this save
// and before the caller reads the tables back.
func (s *Server) SavePetitions(tb testing.TB) {
	tb.Helper()
	s.FlushPersistence(tb)
	if err := s.petitionRows.Save(context.Background(), s.Petitions.Records()); err != nil {
		tb.Fatalf("save petitions: %v", err)
	}
}
