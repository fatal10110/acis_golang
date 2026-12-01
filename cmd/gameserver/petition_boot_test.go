package main

import (
	"context"
	"database/sql"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/commons/idfactory"
	"github.com/fatal10110/acis_golang/internal/gameserver/app"
	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	"github.com/fatal10110/acis_golang/internal/gameserver/data/sql/sqltest"
	"github.com/fatal10110/acis_golang/internal/gameserver/persist"
	"github.com/fatal10110/acis_golang/internal/gameserver/social/petition"
	"github.com/rs/zerolog"
	"go.uber.org/fx"
)

// storedPetitionRows is every petition and petition_message row, in key
// order, as text.
func storedPetitionRows(t *testing.T, db *sql.DB) []string {
	t.Helper()
	var out []string
	for _, query := range []string{
		"SELECT CONCAT_WS('|', oid, type, petitioner_oid, submit_date, content, is_unread, state, rate, feedback, responders) FROM petition ORDER BY oid",
		"SELECT CONCAT_WS('|', id, petition_oid, player_oid, type, player_name, content) FROM petition_message ORDER BY petition_oid, id",
	} {
		rows, err := db.Query(query)
		if err != nil {
			t.Fatalf("read petitions: %v", err)
		}
		for rows.Next() {
			var row string
			if err := rows.Scan(&row); err != nil {
				t.Fatalf("read petitions: %v", err)
			}
			out = append(out, row)
		}
		if err := rows.Close(); err != nil {
			t.Fatalf("read petitions: %v", err)
		}
	}
	return out
}

// seedPetitions stores petition 9000, with one chat line, and petition 9001
// whose responders field is responders.
func seedPetitions(t *testing.T, db *sql.DB, responders string) {
	t.Helper()
	for _, table := range []string{"petition", "petition_message"} {
		if _, err := db.Exec("DELETE FROM " + table); err != nil {
			t.Fatalf("clear %s: %v", table, err)
		}
	}
	insert := "INSERT INTO petition (oid, type, petitioner_oid, submit_date, content, is_unread, state, rate, feedback, responders) VALUES (?,?,?,?,?,?,?,?,?,?)"
	if _, err := db.Exec(insert, 9000, petition.TypeOther.String(), 100, 1, "first", 1, petition.Accepted.String(), petition.Fair.String(), "", "200"); err != nil {
		t.Fatalf("seed petition 9000: %v", err)
	}
	if _, err := db.Exec(insert, 9001, petition.TypeOther.String(), 101, 2, "second", 1, petition.Pending.String(), petition.Fair.String(), "", responders); err != nil {
		t.Fatalf("seed petition 9001: %v", err)
	}
	if _, err := db.Exec("INSERT INTO petition_message (id, petition_oid, player_oid, type, player_name, content) VALUES (0, 9000, 100, 'PETITION_PLAYER', 'Player', 'hello')"); err != nil {
		t.Fatalf("seed petition message: %v", err)
	}
}

// petitionBoot runs the petition load and its shutdown save over db.
func petitionBoot(db *sql.DB, started *bool) *fx.App {
	return fx.New(
		fx.NopLogger,
		fx.Supply(app.GameplayConfig{Petition: petition.DefaultConfig()}),
		fx.Provide(
			app.NewBootContext,
			func() zerolog.Logger { return zerolog.Nop() },
			func() *sql.DB { return db },
			func() *persist.Worker { return nil },
			func() *idfactory.Allocator { return nil },
			gamesql.NewPetitionStore,
			gamesql.NewCharacterStore,
			providePetitions,
		),
		fx.Invoke(startPetitionPersistence, func(*petition.Manager) { *started = true }),
	)
}

// TestBootAbortsWhenPetitionsCannotBeRead pins the owner ruling on #5072
// (parity exception): a petition row that cannot be read stops boot, where
// the reference logs it and goes on with the petitions read before it, and
// its shutdown save then drops every row it never read. Nothing that takes
// the petitions is built, so the stored rows stay as they were.
func TestBootAbortsWhenPetitionsCannotBeRead(t *testing.T) {
	db := sqltest.SharedDB(t)
	seedPetitions(t, db, "not-an-id")
	before := storedPetitionRows(t, db)

	var started bool
	fxApp := petitionBoot(db, &started)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	err := fxApp.Start(ctx)
	if err == nil || !strings.Contains(err.Error(), "load petition 9001") {
		t.Fatalf("app.Start() error = %v, want the petition 9001 read failure", err)
	}
	_ = fxApp.Stop(context.Background())
	if started {
		t.Fatal("boot went on past the failed petition read")
	}
	if after := storedPetitionRows(t, db); !reflect.DeepEqual(after, before) {
		t.Fatalf("petition rows after the failed boot = %q, want unchanged %q", after, before)
	}
}

// TestPetitionsCleanLoadSavedAtShutdown is the other side of the #5072
// ruling: petitions that load cleanly boot, and the shutdown save writes
// them back as they were read.
func TestPetitionsCleanLoadSavedAtShutdown(t *testing.T) {
	db := sqltest.SharedDB(t)
	seedPetitions(t, db, "")
	before := storedPetitionRows(t, db)

	var started bool
	fxApp := petitionBoot(db, &started)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := fxApp.Start(ctx); err != nil {
		t.Fatalf("app.Start() = %v", err)
	}
	if !started {
		t.Fatal("petitions were not built")
	}
	if err := fxApp.Stop(ctx); err != nil {
		t.Fatalf("app.Stop() = %v", err)
	}
	if after := storedPetitionRows(t, db); !reflect.DeepEqual(after, before) {
		t.Fatalf("petition rows after the shutdown save = %q, want %q", after, before)
	}
}
