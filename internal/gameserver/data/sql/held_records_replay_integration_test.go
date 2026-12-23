package sql

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/data/sql/sqltest"
	"github.com/fatal10110/acis_golang/internal/gameserver/hero"
	"github.com/fatal10110/acis_golang/internal/gameserver/lottery"
	"github.com/fatal10110/acis_golang/internal/gameserver/olympiad"
)

// TestHeldRecordWritesRunAgain runs every queued write of the lottery, the
// heroes and the Olympiad a second time, as a write that landed unreported
// is: it reports nothing and the rows stay as the first run left them
// (#5734). The cases run in order on one database, so an update has a row to
// change.
func TestHeldRecordWritesRunAgain(t *testing.T) {
	ctx := context.Background()
	db := sqltest.SharedDB(t)
	loto, heroes, oly := NewLotteryStore(db), NewHeroStore(db), NewOlympiadStore(db)
	if _, err := db.ExecContext(ctx, "INSERT INTO items (owner_id, object_id, item_id, count, loc) VALUES (301, 7001, 6611, 1, 'INVENTORY')"); err != nil {
		t.Fatal(err)
	}
	one := hero.Hero{ClassID: 88, Count: 1, Played: true}
	claimed := one
	claimed.Active = true
	fight := olympiad.Fight{CharOneID: 301, CharTwoID: 302, CharOneClass: 88, CharTwoClass: 89, Winner: 1, Start: 1_800_000_000_000, Time: 60_000, Classed: true}
	rematch, swapped := fight, fight
	rematch.Start++
	swapped.CharOneID, swapped.CharTwoID = 302, 301
	const at = 1_800_000_000_123

	for _, tc := range []struct {
		name   string
		run    func() error
		tables string
	}{
		{"new round", func() error { return loto.InsertRound(ctx, 3, 1_800_000_000_000, 50000) }, "games"},
		{"jackpot", func() error { return loto.SavePrize(ctx, 3, 52000) }, "games"},
		{"drawing", func() error {
			return loto.FinishRound(ctx, 3, 52000, 60000, lottery.Draw{Numbers: lottery.Numbers{Low: 68, High: 11}, Prize1: 9})
		}, "games"},
		{"nobles", func() error {
			return oly.SaveNobles(ctx, map[int32]olympiad.Noble{301: {ClassID: 88, Points: 20, CompDone: 6, CompWon: 2}, 302: {ClassID: 89, Points: 5}})
		}, "olympiad_nobles"},
		{"status", func() error {
			return oly.SaveStatus(ctx, olympiad.Status{Cycle: 4, ValidationEnd: 7, End: 8, NextPoints: 9, Election: 1, Electing: true})
		}, "server_memo"},
		{"election", func() error { return heroes.StoreElection(ctx, map[int32]hero.Hero{301: one}, 1) }, "heroes items server_memo"},
		{"month's standings", func() error { return oly.SnapshotMonth(ctx) }, "olympiad_nobles_eom"},
		{"fight", func() error { return oly.SaveFight(ctx, fight) }, "olympiad_fights"},
		{"the same two again", func() error { return oly.SaveFight(ctx, rematch) }, "olympiad_fights"},
		{"the same start, other sides", func() error { return oly.SaveFight(ctx, swapped) }, "olympiad_fights"},
		{"diary entry", func() error { return heroes.AddDiaryEntry(ctx, 301, at, hero.DiaryRaidKilled, 25001) }, "heroes_diary"},
		{"diary, another hero", func() error { return heroes.AddDiaryEntry(ctx, 302, at, hero.DiaryRaidKilled, 25001) }, "heroes_diary"},
		{"diary, another boss", func() error { return heroes.AddDiaryEntry(ctx, 301, at, hero.DiaryRaidKilled, 25002) }, "heroes_diary"},
		{"diary, another action", func() error { return heroes.AddDiaryEntry(ctx, 301, at, hero.DiaryHeroGained, 25001) }, "heroes_diary"},
		{"diary, a later kill", func() error { return heroes.AddDiaryEntry(ctx, 301, at+1, hero.DiaryRaidKilled, 25001) }, "heroes_diary"},
		{"heroes", func() error { return heroes.SaveHeroes(ctx, map[int32]hero.Hero{301: claimed}) }, "heroes"},
		{"messages", func() error { return heroes.SaveMessages(ctx, map[int32]string{301: "Glory"}) }, "heroes"},
		{"nobles delete", func() error { return oly.DeleteNobles(ctx) }, "olympiad_nobles"},
	} {
		tables := strings.Fields(tc.tables)
		before := tableRows(t, db, tables...)
		if err := tc.run(); err != nil {
			t.Fatalf("%s: first run: %v", tc.name, err)
		}
		landed := tableRows(t, db, tables...)
		if slices.Equal(before, landed) {
			t.Fatalf("%s: the first run changed no row", tc.name)
		}
		if err := tc.run(); err != nil {
			t.Fatalf("%s: second run: %v", tc.name, err)
		}
		if got := tableRows(t, db, tables...); !slices.Equal(got, landed) {
			t.Fatalf("%s: rows after the second run = %q, want %q", tc.name, got, landed)
		}
	}
	if got := len(tableRows(t, db, "heroes_diary")); got != 5 {
		t.Fatalf("diary rows = %d, want one per entry", got)
	}
	if got := len(tableRows(t, db, "olympiad_fights")); got != 3 {
		t.Fatalf("fight rows = %d, want one per match", got)
	}
}
