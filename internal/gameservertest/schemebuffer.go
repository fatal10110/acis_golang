package gameservertest

import (
	"context"
	"database/sql"
	"testing"

	"github.com/rs/zerolog"

	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	"github.com/fatal10110/acis_golang/internal/gameserver/schemebuffer"
)

// WithSchemeBuffer wires buffer as the scheme buffer's buffs and the
// players' schemes (default: none offered, none kept).
func WithSchemeBuffer(buffer *schemebuffer.Manager) Option {
	return func(o *options) { o.schemeBuffer = buffer }
}

// WithStoredSchemeBuffer wires the scheme buffer newBuffer returns when
// given store: the fixture database's buffer_schemes written on the
// server's persistence lanes. The buffer is restored from those rows as a
// server start restores it.
func WithStoredSchemeBuffer(newBuffer func(store schemebuffer.Option) *schemebuffer.Manager) Option {
	return func(o *options) { o.newSchemeBuffer = newBuffer }
}

// restoreSchemeBuffer restores buffer's stored schemes as a server start
// does.
func restoreSchemeBuffer(tb testing.TB, buffer *schemebuffer.Manager, db *sql.DB, log zerolog.Logger) {
	tb.Helper()
	rows, err := gamesql.NewBufferSchemeStore(db).Load(context.Background())
	if err != nil {
		tb.Fatalf("load buffer schemes: %v", err)
	}
	buffer.Restore(rows, log)
}
