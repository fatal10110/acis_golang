package sql

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/cursedweapon"
	"github.com/fatal10110/acis_golang/internal/gameserver/data/sql/sqltest"
	"github.com/fatal10110/acis_golang/internal/gameserver/festival"
	"github.com/fatal10110/acis_golang/internal/gameserver/fishchamp"
	"github.com/fatal10110/acis_golang/internal/gameserver/merchant"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/spawn"
	"github.com/fatal10110/acis_golang/internal/gameserver/raidpoint"
	"github.com/fatal10110/acis_golang/internal/gameserver/sevensigns"
)

// tableRows reads every row of tables as text, in no order.
func tableRows(t *testing.T, db *sql.DB, tables ...string) []string {
	t.Helper()
	var out []string
	for _, table := range tables {
		rows, err := db.QueryContext(context.Background(), "SELECT * FROM "+table)
		if err != nil {
			t.Fatalf("read %s: %v", table, err)
		}
		columns, err := rows.Columns()
		if err != nil {
			t.Fatal(err)
		}
		for rows.Next() {
			values := make([]sql.NullString, len(columns))
			into := make([]any, len(columns))
			for i := range values {
				into[i] = &values[i]
			}
			if err := rows.Scan(into...); err != nil {
				t.Fatal(err)
			}
			out = append(out, fmt.Sprint(table, values))
		}
		if err := rows.Close(); err != nil {
			t.Fatal(err)
		}
	}
	slices.Sort(out)
	return out
}

// TestHeldServiceWritesRunAgain runs every queued write of the raid points,
// cursed weapons, festival, fishing championship, Seven Signs, spawn rows and
// merchant stock a second time, as a write that landed unreported is: it
// reports nothing and the rows stay as the first run left them (#5734). The
// cases run in order on one database, so a delete has a row to remove.
func TestHeldServiceWritesRunAgain(t *testing.T) {
	ctx := context.Background()
	db := sqltest.SharedDB(t)
	raid, cursed, fest, fish := NewRaidPointStore(db), NewCursedWeaponStore(db), NewFestivalStore(db), NewFishingChampionshipStore(db)
	signs, spawns, stock := NewSevenSignsStore(db), NewSpawnStore(db), NewBuyListStore(db)
	at := time.UnixMilli(1_800_000_000_000)

	holder := testCharacter(0x10000001, "Holder")
	if err := NewCharacterStore(db).Create(ctx, holder); err != nil {
		t.Fatal(err)
	}
	c := holder.ID
	if err := signs.InsertPlayer(ctx, sevensigns.PlayerRow{ObjectID: c, Cabal: sevensigns.Dawn, Seal: sevensigns.Avarice}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, "INSERT INTO items (owner_id, object_id, item_id, count, loc) VALUES (?, 7001, 8190, 1, 'INVENTORY')", c); err != nil {
		t.Fatal(err)
	}
	held := cursedweapon.Row{ItemID: 8190, PlayerID: c, PlayerKarma: 100, PlayerPKKills: 3, CurrentStage: 1, NumberBeforeNextStage: 5, HungryTime: 60, EndTime: at.UnixMilli()}
	progress := held
	progress.NbKills, progress.HungryTime = 2, 30
	alive := spawn.State{Name: "boss", Status: spawn.StatusAlive, CurrentHP: 30, CurrentMP: 10, DBValue: 4}
	gone := alive
	gone.Status = spawn.StatusUninitialized
	status := sevensigns.StatusRow{Cycle: 2, Period: sevensigns.Competition, LastSave: at, DawnStoneScore: 5}

	for _, tc := range []struct {
		name   string
		run    func() error
		tables string
	}{
		{"raid points save", func() error { return raid.Save(ctx, raidpoint.Row{CharID: c, BossID: 25001, Points: 9}) }, "character_raid_points"},
		{"raid points clear", func() error { return raid.Clear(ctx) }, "character_raid_points"},
		{"cursed weapon insert", func() error { return cursed.Insert(ctx, held) }, "cursed_weapons"},
		{"cursed weapon update", func() error { return cursed.Update(ctx, progress) }, "cursed_weapons"},
		{"cursed weapon delete", func() error { return cursed.Delete(ctx, held.ItemID) }, "cursed_weapons"},
		{"cursed weapon release", func() error { return cursed.ReleaseHolder(ctx, c, held.ItemID, 100, 3) }, "items characters"},
		{"cursed weapon taken", func() error { return cursed.TakeWeapon(ctx, c, held.ItemID) }, "items characters"},
		{"festival scores", func() error {
			return fest.SaveScores(ctx, []festival.Score{{FestivalID: 1, Cabal: sevensigns.Dawn, Cycle: 2, Score: 12, Members: "Ann"}})
		}, "seven_signs_festival"},
		{"festival status", func() error { return fest.SaveStatus(ctx, festival.Status{FestivalCycle: 3, Bonuses: [5]int{1, 2}}) }, "seven_signs_status"},
		{"fishing championship", func() error {
			return fish.Save(ctx, at.UnixMilli(), []fishchamp.Entry{{Name: "Ann", Length: 70.5, Reward: fishchamp.RewardUnclaimed}, {Name: "Bob", Length: 60}})
		}, "fishing_championship server_memo"},
		{"seven signs players", func() error {
			return signs.SavePlayers(ctx, []sevensigns.PlayerRow{{ObjectID: c, Cabal: sevensigns.Dawn, Seal: sevensigns.Strife, RedStones: 4}})
		}, "seven_signs"},
		{"seven signs status", func() error { return signs.SaveStatus(ctx, status) }, "seven_signs_status"},
		{"spawn row", func() error { return spawns.SaveState(ctx, alive) }, "spawn_data"},
		{"spawn row gone", func() error { return spawns.SaveState(ctx, gone) }, "spawn_data"},
		{"spawn rows", func() error { return spawns.SaveStates(ctx, map[string]*spawn.State{"boss": &alive}) }, "spawn_data"},
		{"stock save", func() error {
			return stock.SaveStock(ctx, merchant.StockRow{ListID: 1, ItemID: 17, Count: 2, NextRestock: at})
		}, "buylists"},
		{"stock delete", func() error { return stock.DeleteStock(ctx, 1, 17) }, "buylists"},
	} {
		tables := strings.Fields(tc.tables)
		before := tableRows(t, db, tables...)
		if err := tc.run(); err != nil {
			t.Fatalf("%s: first run: %v", tc.name, err)
		}
		landed := tableRows(t, db, tables...)
		if slices.Equal(before, landed) && tc.name != "cursed weapon taken" {
			t.Fatalf("%s: the first run changed no row", tc.name)
		}
		if err := tc.run(); err != nil {
			t.Fatalf("%s: second run: %v", tc.name, err)
		}
		if got := tableRows(t, db, tables...); !slices.Equal(got, landed) {
			t.Fatalf("%s: rows after the second run = %q, want %q", tc.name, got, landed)
		}
	}
}
