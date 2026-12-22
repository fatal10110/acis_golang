package main

import (
	"bytes"
	"context"
	"database/sql"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/fatal10110/acis_golang/internal/dbtest"
	loginsql "github.com/fatal10110/acis_golang/internal/loginserver/data/sql"
)

// beforeFirstRead runs fn ahead of the first read: after run has loaded the
// registered servers and before it takes its first command.
type beforeFirstRead struct {
	io.Reader
	fn func()
}

func (r *beforeFirstRead) Read(p []byte) (int, error) {
	if r.fn != nil {
		r.fn()
		r.fn = nil
	}
	return r.Reader.Read(p)
}

// TestSQLFailureStopsWithError: a registration that could not be saved or
// removed ends the session with an error, with no success line and no hexid
// file.
func TestSQLFailureStopsWithError(t *testing.T) {
	// Takes server id 1 behind the tool's back, so its insert collides.
	const takeID = "INSERT INTO gameservers (server_id, hexid, host) VALUES (1, '1', '')"
	const dropTable = "DROP TABLE gameservers"

	for _, tc := range []struct {
		name  string
		input string
		seed  string
		fail  string
		want  string
	}{
		{"register", "1 2 exit", "", takeID, "create game server 1"},
		{"clean", "clean 1 2 exit", takeID, dropTable, "delete game server 1"},
		{"cleanall", "cleanall y 2 exit", takeID, dropTable, "delete all game servers"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := dbtest.NewDB(t, gameserversSchema)
			exec := func(db *sql.DB, query string) {
				if query == "" {
					return
				}
				if _, err := db.Exec(query); err != nil {
					t.Fatalf("exec %q: %v", query, err)
				}
			}
			exec(db, tc.seed)

			dir := t.TempDir()
			in := &beforeFirstRead{Reader: strings.NewReader(tc.input), fn: func() { exec(db, tc.fail) }}
			var out bytes.Buffer
			err := run(context.Background(), in, &out, loadTestNames(t), loginsql.NewGameServerStore(db), dir)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("run() error = %v, want one naming %q\noutput:\n%s", err, tc.want, out.String())
			}
			for _, success := range []string{"Server registered", "successfully dropped"} {
				if strings.Contains(out.String(), success) {
					t.Errorf("output reports success after a failed statement:\n%s", out.String())
				}
			}
			files, err := os.ReadDir(dir)
			if err != nil {
				t.Fatal(err)
			}
			if len(files) != 0 {
				t.Errorf("hexid files written after a failed statement: %v", files)
			}
		})
	}
}
