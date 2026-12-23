package character

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/bookmark"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/macro"
	"github.com/fatal10110/acis_golang/internal/gameserver/sevensigns"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
)

// queryRows returns query's rows, each as its columns joined by spaces.
func queryRows(t *testing.T, db *sql.DB, query string, args ...any) []string {
	t.Helper()
	rows, err := db.QueryContext(context.Background(), query, args...)
	if err != nil {
		t.Fatalf("%s: %v", query, err)
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		t.Fatal(err)
	}
	out := []string{}
	for rows.Next() {
		vals, dest := make([]sql.NullString, len(cols)), make([]any, len(cols))
		for i := range vals {
			dest[i] = &vals[i]
		}
		if err := rows.Scan(dest...); err != nil {
			t.Fatal(err)
		}
		texts := make([]string, len(vals))
		for i, v := range vals {
			texts[i] = v.String
		}
		out = append(out, strings.Join(texts, " "))
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// TestHeldRowWritesRunAgain runs every write of the macros, the hennas, the
// recommendations, the bookmarks and a Seven Signs sign-up a second time, as
// a write that landed unreported is: it reports nothing and the rows stay as
// the first run left them (#5734). The cases run in order on one database, so
// a delete has a row to remove.
func TestHeldRowWritesRunAgain(t *testing.T) {
	t.Parallel()
	srv := gameservertest.Boot(t, gameservertest.WithCharacter("Newbie", 20, 0), gameservertest.WithWantChars(1))
	id, db, ctx := srv.SoleObjectID(t), srv.DB, context.Background()
	macros, hennas, recs := gamesql.NewMacroStore(db), gamesql.NewHennaStore(db), gamesql.NewRecommendationStore(db)
	marks, signs := gamesql.NewBookmarkStore(db), gamesql.NewSevenSignsStore(db)
	const (
		macroRows  = "SELECT * FROM character_macroses"
		hennaRows  = "SELECT * FROM character_hennas"
		recRows    = "SELECT * FROM character_recommends"
		countRows  = "SELECT rec_have, rec_left FROM characters"
		markRows   = "SELECT * FROM bookmarks"
		signupRows = "SELECT * FROM seven_signs"
	)
	m := macro.Macro{ID: 1000, Icon: 1, Name: "One", Commands: []macro.Command{{Type: macro.CommandAction, D1: 2}}}
	edited := m
	edited.Name = "Two"
	for _, tc := range []struct {
		name string
		run  func() error
		rows []string
	}{
		{"macro", func() error { return macros.Save(ctx, id, m) }, []string{macroRows}},
		{"macro edit", func() error { return macros.Save(ctx, id, edited) }, []string{macroRows}},
		{"macro delete", func() error { return macros.Delete(ctx, id, m.ID) }, []string{macroRows}},
		{"henna", func() error { return hennas.Insert(ctx, id, 1, 7, 2) }, []string{hennaRows}},
		{"henna delete", func() error { return hennas.Delete(ctx, id, 1, 2) }, []string{hennaRows}},
		{"recommendation given", func() error { return recs.Give(ctx, id, id+1, 5) }, []string{recRows, countRows}},
		{"recommendation received", func() error { return recs.Receive(ctx, id, 4) }, []string{countRows}},
		{"bookmark", func() error { return marks.Insert(ctx, id, bookmark.Bookmark{Name: "Home", X: 1, Y: -2, Z: 3}) }, []string{markRows}},
		{"bookmark delete", func() error { return marks.Delete(ctx, id, "Home") }, []string{markRows}},
		{"sign-up", func() error {
			return signs.InsertPlayer(ctx, sevensigns.PlayerRow{ObjectID: id, Cabal: sevensigns.Dawn, Seal: sevensigns.Avarice})
		}, []string{signupRows}},
	} {
		dump := func() []string {
			var out []string
			for _, q := range tc.rows {
				out = append(append(out, q), queryRows(t, db, q)...)
			}
			return out
		}
		before := dump()
		if err := tc.run(); err != nil {
			t.Fatalf("%s: first run: %v", tc.name, err)
		}
		landed := dump()
		if slices.Equal(before, landed) {
			t.Fatalf("%s: the first run changed no row", tc.name)
		}
		if err := tc.run(); err != nil {
			t.Fatalf("%s: second run: %v", tc.name, err)
		}
		if got := dump(); !slices.Equal(got, landed) {
			t.Fatalf("%s: rows after the second run = %q, want %q", tc.name, got, landed)
		}
	}

	// A sign-up inserted again leaves what was saved since alone.
	if err := signs.SavePlayers(ctx, []sevensigns.PlayerRow{{ObjectID: id, Cabal: sevensigns.Dusk, Seal: sevensigns.Strife, BlueStones: 3, ContributionScore: 9}}); err != nil {
		t.Fatal(err)
	}
	saved := queryRows(t, db, signupRows)
	if err := signs.InsertPlayer(ctx, sevensigns.PlayerRow{ObjectID: id, Cabal: sevensigns.Dawn, Seal: sevensigns.Avarice}); err != nil {
		t.Fatal(err)
	}
	if got := queryRows(t, db, signupRows); !slices.Equal(got, saved) {
		t.Fatalf("sign-up after a late insert = %q, want the saved %q", got, saved)
	}
}

// bootMacros enters the world as the sole character with an empty macro list.
func bootMacros(t *testing.T) (*gameservertest.Server, int32) {
	t.Helper()
	srv := gameservertest.Boot(t,
		gameservertest.WithCharacter("Newbie", 1, 0),
		gameservertest.WithWantChars(1),
		gameservertest.WithReuseDelays(0, 0),
	)
	enterSlot0(t, srv)
	return srv, srv.SoleObjectID(t)
}

const macroNames = "SELECT id, name FROM character_macroses WHERE char_obj_id = ? ORDER BY id"

// TestHeldMacrosLandInOrder pins #5734 for the macro list: a macro made, its
// edit, and another one made and deleted while the database refuses the rows
// are answered as ever, kept, and land in the order they were made.
func TestHeldMacrosLandInOrder(t *testing.T) {
	t.Parallel()
	srv, objID := bootMacros(t)
	c := srv.Client
	allow := srv.RefuseWrites(t, "character_macroses", "INSERT", "UPDATE", "DELETE")
	for _, send := range [][]byte{
		encodeRequestMakeMacro(0, "First", "", "", 0),
		encodeRequestMakeMacro(1000, "Edited", "", "", 0),
		encodeRequestMakeMacro(0, "Gone", "", "", 0),
		encodeRequestDeleteMacro(1001),
	} {
		c.Send(send)
		readMacroList(t, c)
	}
	srv.RequireHeld(t, 4)
	if got := queryRows(t, srv.DB, macroNames, objID); len(got) != 0 {
		t.Fatalf("stored macros while refused = %q, want none", got)
	}

	allow()
	srv.RetryHeldWrites(t)
	srv.RequireHeld(t, 0)
	if got, want := queryRows(t, srv.DB, macroNames, objID), []string{"1000 Edited"}; !slices.Equal(got, want) {
		t.Fatalf("stored macros after the retry = %q, want %q", got, want)
	}
}

// TestUnstorableMacroIsNotHeld: a database whose text columns lack a
// character refuses a macro named with it for good. The macro is answered and
// stays in the list, but its row is not held, so the character's later writes
// land and it can be selected again.
func TestUnstorableMacroIsNotHeld(t *testing.T) {
	t.Parallel()
	srv, objID := bootMacros(t)
	c := srv.Client
	if _, err := srv.DB.ExecContext(context.Background(), "ALTER TABLE character_macroses CONVERT TO CHARACTER SET latin1"); err != nil {
		t.Fatal(err)
	}
	const name = "\U0001F5E1"
	c.Send(encodeRequestMakeMacro(0, name, "", "", 0))
	if list := readMacroList(t, c); len(list) != 1 || list[0].name != name {
		t.Fatalf("macro list = %+v, want the macro %q", list, name)
	}
	c.Send(encodeRequestMakeMacro(0, "Plain", "", "", 0))
	readMacroList(t, c)
	srv.RequireHeld(t, 0)
	if got, want := queryRows(t, srv.DB, macroNames, objID), []string{"1001 Plain"}; !slices.Equal(got, want) {
		t.Fatalf("stored macros = %q, want %q", got, want)
	}
	toCharacterSelect(t, srv)
	enterSlot0(t, srv)
}

// refuseRecommendations refuses both halves of a recommendation's writes.
func refuseRecommendations(t *testing.T, srv *gameservertest.Server) (allow func()) {
	t.Helper()
	records := srv.RefuseWrites(t, "character_recommends", "INSERT")
	counts := srv.RefuseWrites(t, "characters", "UPDATE")
	return func() { records(); counts() }
}

// stored returns the stored record count of a giver's recommendation of the
// taker, the giver's remaining count and the taker's count.
func (r recommendationTrio) stored(t *testing.T, giverID int32) string {
	t.Helper()
	_, left := recommendationColumns(t, r.srv, giverID)
	have, _ := recommendationColumns(t, r.srv, r.tID)
	return fmt.Sprintf("records %d left %d have %d", recommendationRows(t, r.srv, giverID, r.tID), left, have)
}

func (r recommendationTrio) requireStored(t *testing.T, what string, giverID int32, want string) {
	t.Helper()
	if got := r.stored(t, giverID); got != want {
		t.Fatalf("%s: stored %s, want %s", what, got, want)
	}
}

// TestHeldRecommendationsLand pins #5734 for the recommendations: the
// records and counts the database refuses are kept and land, each counted
// once.
func TestHeldRecommendationsLand(t *testing.T) {
	t.Parallel()
	r := bootRecommendationTrio(t)
	allow := refuseRecommendations(t, r.srv)
	r.recommendTaker(t, r.first)
	r.recommendTaker(t, r.second)
	r.srv.RequireHeld(t, 4)
	r.requireStored(t, "while refused", r.firstID, "records 0 left 3 have 0")

	allow()
	r.srv.RetryHeldWrites(t)
	r.srv.RequireHeld(t, 0)
	r.requireStored(t, "first giver", r.firstID, "records 1 left 2 have 2")
	r.requireStored(t, "second giver", r.secondID, "records 1 left 2 have 2")
}

// TestHeldRecommendationsAcrossDailyRefresh: recommendations still held when
// the daily refresh is stored are part of what it refreshes. The taker's
// stored count loses its daily part of the two it held, not of the stored
// none, and running the held writes later neither brings the emptied records
// back nor undoes the reset counts. A recommendation given after the refresh
// lands behind them.
func TestHeldRecommendationsAcrossDailyRefresh(t *testing.T) {
	t.Parallel()
	r := bootRecommendationTrio(t)
	allow := refuseRecommendations(t, r.srv)
	r.recommendTaker(t, r.first)
	r.recommendTaker(t, r.second)
	r.srv.RequireHeld(t, 4)
	allow()

	r.srv.RefreshDailyRecommendations(t)
	r.drain(t)
	if held := onlineChar(t, r.srv, r.tID).RecommendationsHave(); held != 1 {
		t.Fatalf("taker holds %d after the refresh, want 1 of 2", held)
	}
	r.requireStored(t, "after the refresh", r.firstID, "records 0 left 6 have 1")

	r.recommendTaker(t, r.first)
	r.srv.RetryHeldWrites(t)
	r.srv.RequireHeld(t, 0)
	r.requireStored(t, "first giver, once all ran", r.firstID, "records 1 left 5 have 2")
	r.requireStored(t, "second giver, once all ran", r.secondID, "records 0 left 6 have 2")
}

// TestFailedDailyRefreshLeavesHeldRecommendations: a daily refresh the
// database refuses changes no stored row, so the recommendation held from
// before it still lands, and the next day's refresh applies to it.
func TestFailedDailyRefreshLeavesHeldRecommendations(t *testing.T) {
	w := bootRecommendationTask(t, gameservertest.WithCapturedLog())
	clock := w.srv.ScheduleClock
	const records = "SELECT char_id, target_id FROM character_recommends ORDER BY char_id"
	sleeper := fmt.Sprintf("%d %d", w.sleeperID, w.giverID)
	given := fmt.Sprintf("%d %d", w.giverID, w.takerID)
	requireCounts := func(what string, want map[int32][2]int) {
		t.Helper()
		for id, c := range want {
			if have, left := recommendationColumns(t, w.srv, id); have != c[0] || left != c[1] {
				t.Fatalf("%s: stored rec_have %d rec_left %d of %d, want %d and %d", what, have, left, id, c[0], c[1])
			}
		}
	}

	allow := refuseRecommendations(t, w.srv)
	w.giver.Send(encodeRequestEvaluate(w.takerID))
	drainQuiet(t, w.giver)
	drainQuiet(t, w.taker)
	w.srv.RequireHeld(t, 2)

	clock.Advance(recommendationTaskDue.Sub(clock.Now()))
	w.srv.Settle(t)
	if log := w.srv.LogText(); !strings.Contains(log, "scheduled refresh: recommendations") {
		t.Fatalf("the refused refresh logged no failure:\n%s", log)
	}
	if got := queryRows(t, w.srv.DB, records); !slices.Equal(got, []string{sleeper}) {
		t.Fatalf("records after the failed refresh = %q, want %q kept", got, sleeper)
	}

	allow()
	w.srv.RetryHeldWrites(t)
	w.srv.RequireHeld(t, 0)
	if got := queryRows(t, w.srv.DB, records); len(got) != 2 || !slices.Contains(got, sleeper) || !slices.Contains(got, given) {
		t.Fatalf("records after the retry = %q, want %q and %q", got, sleeper, given)
	}
	requireCounts("after the retry", map[int32][2]int{w.giverID: {7, 1}, w.takerID: {1, 0}, w.sleeperID: {10, 0}})

	clock.Advance(24 * time.Hour)
	w.srv.Settle(t)
	w.srv.FlushPersistence(t)
	if got := queryRows(t, w.srv.DB, records); len(got) != 0 {
		t.Fatalf("records after the next refresh = %q, want none", got)
	}
	requireCounts("after the next refresh", map[int32][2]int{w.giverID: {5, 6}, w.takerID: {0, 3}, w.sleeperID: {7, 9}})
}
