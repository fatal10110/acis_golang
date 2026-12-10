package gameservertest

import (
	"context"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/wedding"
)

// WithWeddingConfig replaces the shipped wedding settings.
func WithWeddingConfig(cfg wedding.Config) Option {
	return func(o *options) { o.weddingConfig = &cfg }
}

// SaveCouples writes every couple to mods_wedding, as the shutdown save
// does. It first waits for the couple writes already queued on the
// persistence lanes, so none of them lands after this save and before the
// caller reads the table back.
func (s *Server) SaveCouples(tb testing.TB) {
	tb.Helper()
	s.FlushPersistence(tb)
	if err := s.coupleRows.Save(context.Background(), s.Couples.Couples()); err != nil {
		tb.Fatalf("save couples: %v", err)
	}
}
