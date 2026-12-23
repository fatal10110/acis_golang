package gameservertest

import (
	"context"
	"strings"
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

// NarrowText stores table's text columns as latin1 until cleanup, so the
// database refuses a row with any other character in them, as one created
// with that character set would. The database is shared with later tests
// (dbtest.Pool), which only has its rows emptied.
func (s *Server) NarrowText(tb testing.TB, table string) {
	tb.Helper()
	ctx := context.Background()
	var collation string
	if err := s.DB.QueryRowContext(ctx, `SELECT table_collation FROM information_schema.tables
		WHERE table_schema = DATABASE() AND table_name = ?`, table).Scan(&collation); err != nil {
		tb.Fatalf("read the collation of %s: %v", table, err)
	}
	charset, _, _ := strings.Cut(collation, "_")
	convert := func(to string) error {
		_, err := s.DB.ExecContext(ctx, "ALTER TABLE "+table+" CONVERT TO CHARACTER SET "+to)
		return err
	}
	cleanup(tb, func() {
		if err := convert(charset + " COLLATE " + collation); err != nil {
			tb.Errorf("restore the text columns of %s: %v", table, err)
		}
	})
	if err := convert("latin1"); err != nil {
		tb.Fatalf("narrow the text columns of %s: %v", table, err)
	}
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
