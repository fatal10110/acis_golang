package main

import (
	"cmp"
	"context"
	"database/sql"
	"os"
	"strings"
	"testing"

	"github.com/go-sql-driver/mysql"
	"go.uber.org/fx/fxtest"

	commonsdb "github.com/fatal10110/acis_golang/internal/commons/db"
	"github.com/fatal10110/acis_golang/internal/gameserver/app"
	"github.com/fatal10110/acis_golang/internal/gameserver/data/sql/sqltest"
)

// bootDatabase runs the boot's database step against the test database db is
// connected to, and returns its error.
func bootDatabase(t *testing.T, db *sql.DB) error {
	t.Helper()
	var name string
	if err := db.QueryRow("SELECT DATABASE()").Scan(&name); err != nil {
		t.Fatalf("read database name: %v", err)
	}
	server, err := mysql.ParseDSN(cmp.Or(os.Getenv("ACIS_TEST_MARIADB_DSN"), "root:test@tcp(127.0.0.1:3307)/"))
	if err != nil {
		t.Fatalf("parse test database address: %v", err)
	}
	cfg := app.ServerConfig{Database: commonsdb.Config{
		URL:      "jdbc:mariadb://" + server.Addr + "/" + name,
		Login:    server.User,
		Password: server.Passwd,
	}}

	lc := fxtest.NewLifecycle(t)
	lc.RequireStart()
	t.Cleanup(lc.RequireStop)
	_, err = provideGameServerDatabase(lc, app.BootContext{Context: context.Background()}, cfg)
	return err
}

// TestBootAcceptsAFreshSchema boots on a newly installed database, which does
// not carry the table the server creates itself.
func TestBootAcceptsAFreshSchema(t *testing.T) {
	db := sqltest.NewDB(t)
	if _, err := db.Exec("DROP TABLE retired_object_ids"); err != nil {
		t.Fatalf("drop the server's own table: %v", err)
	}
	if err := bootDatabase(t, db); err != nil {
		t.Fatalf("boot on a fresh schema: %v", err)
	}
}

// TestBootRefusesAnIncompleteSchema pins that the boot refuses a database
// lacking tables or columns with one error naming all of them, the
// characters table the letter-case check reads included.
func TestBootRefusesAnIncompleteSchema(t *testing.T) {
	db := sqltest.NewDB(t)
	for _, stmt := range []string{
		"DROP TABLE characters",
		"DROP TABLE heroes",
		"ALTER TABLE items DROP COLUMN loc_data",
	} {
		if _, err := db.Exec(stmt); err != nil {
			t.Fatalf("%s: %v", stmt, err)
		}
	}

	err := bootDatabase(t, db)
	if err == nil {
		t.Fatal("boot accepted an incomplete schema")
	}
	for _, missing := range []string{"table characters", "table heroes", "column items.loc_data"} {
		if !strings.Contains(err.Error(), missing) {
			t.Errorf("boot error %q does not name %s", err, missing)
		}
	}
}
