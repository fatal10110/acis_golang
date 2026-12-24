package gameservertest

import (
	"context"
	"testing"
	"time"

	loginsql "github.com/fatal10110/acis_golang/internal/loginserver/data/sql"
)

// accessWriteBacklog is how many access-level writes may wait for a suite to
// take them; past it a write's report waits out the write's own timeout.
const accessWriteBacklog = 64

// accessWrite is one access-level write the login server ran.
type accessWrite struct {
	account string
	level   int
	err     error
}

// accessWrites is the account store the login server's game server link
// writes access levels to: it passes each write on and reports it once it has
// run. The link runs them on a goroutine of its own, in the order it read the
// requests.
type accessWrites struct {
	store *loginsql.AccountStore
	ran   chan accessWrite
}

// SetAccessLevel implements the link's access-level store.
func (w *accessWrites) SetAccessLevel(ctx context.Context, login string, level int) error {
	err := w.store.SetAccessLevel(ctx, login, level)
	select {
	case w.ran <- accessWrite{account: login, level: level, err: err}:
	case <-ctx.Done():
	}
	return err
}

// AwaitAccountAccessWrite returns the next access-level write the login
// server ran for this server, in the order it ran them, once it has run. It
// fails tb if that write failed, or if none comes within loginLinkSyncWait (a
// failure guard, not a pacing delay).
func (s *Server) AwaitAccountAccessWrite(tb testing.TB) (account string, level int) {
	tb.Helper()
	select {
	case w := <-s.login.accessWrites.ran:
		if w.err != nil {
			tb.Fatalf("login server set access level of %s to %d: %v", w.account, w.level, w.err)
		}
		return w.account, w.level
	case <-time.After(loginLinkSyncWait):
		tb.Fatal("login server wrote no account access level")
		return "", 0
	}
}
