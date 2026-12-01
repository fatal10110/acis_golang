package gameservertest

import (
	"context"
	"testing"
	"time"

	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	"github.com/fatal10110/acis_golang/internal/gameserver/persist"
	"github.com/fatal10110/acis_golang/internal/gameserver/social/petition"
	"github.com/rs/zerolog"
)

// WithPetitionConfig replaces the shipped petition settings.
func WithPetitionConfig(cfg petition.Config) Option {
	return func(o *options) { o.petitionConfig = &cfg }
}

// bootPetitions loads the petitions stored in store as the boot path does,
// writing each change on worker's lanes.
func bootPetitions(t *testing.T, store *gamesql.PetitionStore, chars *gamesql.CharacterStore, ids petition.IDs, cfg *petition.Config, worker *persist.Worker, log zerolog.Logger) *petition.Manager {
	t.Helper()
	records, err := store.Load(context.Background())
	if err != nil {
		t.Fatalf("load petitions: %v", err)
	}
	names, err := chars.Names(context.Background(), petition.People(records))
	if err != nil {
		t.Fatalf("petition names: %v", err)
	}
	config := petition.DefaultConfig()
	if cfg != nil {
		config = *cfg
	}
	return petition.NewManager(config, ids, time.Now, records, names, petition.WithStore(store, worker, log))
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
