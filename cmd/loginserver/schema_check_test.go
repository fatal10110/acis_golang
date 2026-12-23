package main

import (
	"cmp"
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"

	"github.com/fatal10110/acis_golang/internal/dbtest"
)

// The login server's two tables, as the shipped schema defines them.
const (
	bootAccountsTable = "CREATE TABLE accounts (login VARCHAR(45) NOT NULL DEFAULT '', " +
		"password VARCHAR(60) NOT NULL DEFAULT '', last_active BIGINT NOT NULL DEFAULT 0, " +
		"access_level INT(3) NOT NULL DEFAULT 0, last_server INT(4) NOT NULL DEFAULT 1, PRIMARY KEY (login))"
	bootGameServersTable = "CREATE TABLE gameservers (server_id int(11) NOT NULL default '0', " +
		"hexid varchar(50) NOT NULL default '', host varchar(50) NOT NULL default '', PRIMARY KEY (server_id))"
)

// bootLoginServer starts the real login server graph against the test
// database db is connected to, on ephemeral ports, and returns the start's
// error. A server that started is stopped again.
func bootLoginServer(t *testing.T, db *sql.DB) error {
	t.Helper()
	var name string
	if err := db.QueryRow("SELECT DATABASE()").Scan(&name); err != nil {
		t.Fatalf("read database name: %v", err)
	}
	server, err := mysql.ParseDSN(cmp.Or(os.Getenv("ACIS_TEST_MARIADB_DSN"), "root:test@tcp(127.0.0.1:3307)/"))
	if err != nil {
		t.Fatalf("parse test database address: %v", err)
	}
	dir := t.TempDir()
	writeUnreachableDBConfig(t, dir, 0, 0)
	config := "URL = jdbc:mariadb://" + server.Addr + "/" + name + "\nLogin = " + server.User +
		"\nPassword = " + server.Passwd + "\nLoginserverHostname = 127.0.0.1\nLoginserverPort = 0\n" +
		"LoginHostname = 127.0.0.1\nLoginPort = 0\n"
	if err := os.WriteFile(filepath.Join(dir, "loginserver.properties"), []byte(config), 0o644); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	app := newLoginServerApp(unreachableDBPaths(dir))
	if err := app.Start(ctx); err != nil {
		return err
	}
	if err := app.Stop(ctx); err != nil {
		t.Fatalf("stop login server: %v", err)
	}
	return nil
}

// TestBootAcceptsACompleteSchema boots on the login server's tables, beside
// a table and a column it does not know.
func TestBootAcceptsACompleteSchema(t *testing.T) {
	db := dbtest.NewDB(t, bootAccountsTable, bootGameServersTable,
		"ALTER TABLE accounts ADD COLUMN extra INT", "CREATE TABLE extra_table (id INT)")
	if err := bootLoginServer(t, db); err != nil {
		t.Fatalf("boot on a complete schema: %v", err)
	}
}

// TestBootRefusesAnIncompleteSchema pins that the boot refuses a database
// lacking tables or columns with one error naming all of them, ahead of the
// registered game servers being read.
func TestBootRefusesAnIncompleteSchema(t *testing.T) {
	db := dbtest.NewDB(t, bootAccountsTable, "ALTER TABLE accounts DROP COLUMN last_server")

	err := bootLoginServer(t, db)
	if err == nil {
		t.Fatal("boot accepted an incomplete schema")
	}
	want := "database schema lacks column accounts.last_server, table gameservers; " +
		"add them as the datapack's sql/<table>.sql files define them"
	if !strings.Contains(err.Error(), want) {
		t.Errorf("boot error = %q, want it to contain %q", err, want)
	}
}
