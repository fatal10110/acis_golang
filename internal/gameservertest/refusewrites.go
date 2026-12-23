package gameservertest

import (
	"context"
	"testing"
)

// RefuseWrites makes the database refuse every op ("INSERT", "UPDATE",
// "DELETE") on a row of table until allow is called (also on cleanup), so a
// suite can have queued writes of one table held while the rest of the
// database works.
func (s *Server) RefuseWrites(tb testing.TB, table string, ops ...string) (allow func()) {
	tb.Helper()
	name := func(op string) string { return "refuse_" + table + "_" + op }
	for _, op := range ops {
		if _, err := s.DB.ExecContext(context.Background(), "CREATE TRIGGER "+name(op)+" BEFORE "+op+" ON "+table+" FOR EACH ROW SIGNAL SQLSTATE '45000'"); err != nil {
			tb.Fatalf("refuse %s on %s: %v", op, table, err)
		}
	}
	allow = func() {
		for _, op := range ops {
			if _, err := s.DB.ExecContext(context.Background(), "DROP TRIGGER IF EXISTS "+name(op)); err != nil {
				tb.Errorf("allow %s on %s: %v", op, table, err)
			}
		}
	}
	cleanup(tb, allow)
	return allow
}

// RequireHeld fails the test unless exactly want refused writes wait for
// their next retry, once every queued write has had its attempts.
func (s *Server) RequireHeld(tb testing.TB, want int) {
	tb.Helper()
	s.FlushPersistence(tb)
	if got := s.HeldWrites(); got != want {
		tb.Fatalf("held writes = %d, want %d", got, want)
	}
}
