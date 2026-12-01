package character

import (
	"context"
	"database/sql"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/dbtest"
	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/zone"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
)

// bossSaveZones returns two disjoint boss zones, ids 1 and 2.
func bossSaveZones(t *testing.T) (*zone.Index, []*zone.Boss) {
	t.Helper()
	zones := zone.NewIndex()
	var bosses []*zone.Boss
	for id, minX := range map[int]int{1: 0, 2: 5000} {
		form, err := zone.NewCuboid(minX, minX+1000, -100, 100, -10_000, 10_000)
		if err != nil {
			t.Fatal(err)
		}
		boss := zone.NewBoss(id, form)
		zones.Add(boss)
		bosses = append(bosses, boss)
	}
	slices.SortFunc(bosses, func(a, b *zone.Boss) int { return a.ID() - b.ID() })
	return zones, bosses
}

// seedBossSaveRows stores players 101 and 102 for zone 1 and 201 for zone 2.
func seedBossSaveRows(t *testing.T) func(*sql.DB) {
	return func(db *sql.DB) {
		if _, err := db.Exec("INSERT INTO grandboss_list (player_id, zone) VALUES (101, 1), (102, 1), (201, 2)"); err != nil {
			t.Fatal(err)
		}
	}
}

func sortedAllowed(b *zone.Boss) []int32 {
	ids := b.AllowedPlayers()
	slices.Sort(ids)
	return ids
}

// TestBossZoneFailedSaveKeepsStoredRows pins the save as all or nothing: a
// save that fails after the old rows were cleared, or on a row the table
// refuses, leaves every stored permission as it was.
func TestBossZoneFailedSaveKeepsStoredRows(t *testing.T) {
	t.Parallel()
	zones, _ := bossSaveZones(t)
	srv := gameservertest.Boot(t,
		gameservertest.WithZones(zones),
		gameservertest.WithBossSeed(seedBossSaveRows(t)),
	)
	want := map[int][]int32{1: {101, 102}, 2: {201}}
	if got := grandbossList(t, srv.DB); !reflect.DeepEqual(got, want) {
		t.Fatalf("seeded grandboss_list = %v, want %v", got, want)
	}

	ctx := context.Background()
	fault := &dbtest.Fault{}
	store := gamesql.NewBossZoneStore(fault.Wrap(t, srv.DB))

	fault.FailNth("INSERT INTO grandboss_list", 1)
	if err := store.Save(ctx, map[int][]int32{1: {101, 103}, 3: {301}}); err == nil {
		t.Fatal("the save whose insert failed reported no error")
	}
	if got := grandbossList(t, srv.DB); !reflect.DeepEqual(got, want) {
		t.Fatalf("grandboss_list after the failed insert = %v, want %v", got, want)
	}

	if err := store.Save(ctx, map[int][]int32{1: {104, 104}}); err == nil {
		t.Fatal("the save with a refused row reported no error")
	}
	if got := grandbossList(t, srv.DB); !reflect.DeepEqual(got, want) {
		t.Fatalf("grandboss_list after the refused row = %v, want %v", got, want)
	}
}

// TestBossZoneSavedPermissionsRestoreAfterRestart pins the shutdown save and
// the next boot's restore as a round trip: every player allowed into a boss
// zone at the save, restored or granted during the run, is allowed into the
// same zone again after the restore. A save of more players than one insert
// statement carries stores them all, and a save with no allowed player
// clears the table.
func TestBossZoneSavedPermissionsRestoreAfterRestart(t *testing.T) {
	t.Parallel()
	zones, bosses := bossSaveZones(t)
	srv := gameservertest.Boot(t,
		gameservertest.WithZones(zones),
		gameservertest.WithBossSeed(seedBossSaveRows(t)),
	)
	if got := sortedAllowed(bosses[0]); !slices.Equal(got, []int32{101, 102}) {
		t.Fatalf("zone 1 restored at boot = %v, want [101 102]", got)
	}
	bosses[0].AllowEntry(103, time.Minute)

	ctx := context.Background()
	store := gamesql.NewBossZoneStore(srv.DB)
	if err := store.SaveZones(ctx, zone.OfKind[*zone.Boss](zones)); err != nil {
		t.Fatal(err)
	}
	want := map[int][]int32{1: {101, 102, 103}, 2: {201}}
	if got := grandbossList(t, srv.DB); !reflect.DeepEqual(got, want) {
		t.Fatalf("saved grandboss_list = %v, want %v", got, want)
	}

	nextZones, next := bossSaveZones(t)
	if err := store.Restore(ctx, zone.OfKind[*zone.Boss](nextZones)); err != nil {
		t.Fatal(err)
	}
	for i, boss := range bosses {
		if got, saved := sortedAllowed(next[i]), sortedAllowed(boss); !slices.Equal(got, saved) {
			t.Fatalf("zone %d restored = %v, want the saved %v", boss.ID(), got, saved)
		}
	}

	many := make([]int32, 2500)
	for i := range many {
		many[i] = int32(1000 + i)
	}
	if err := store.Save(ctx, map[int][]int32{1: many}); err != nil {
		t.Fatal(err)
	}
	if got := grandbossList(t, srv.DB); len(got) != 1 || !slices.Equal(got[1], many) {
		t.Fatalf("grandboss_list after a %d-player save holds %d zones, zone 1 %d players", len(many), len(got), len(got[1]))
	}

	if err := store.Save(ctx, nil); err != nil {
		t.Fatal(err)
	}
	if got := grandbossList(t, srv.DB); len(got) != 0 {
		t.Fatalf("grandboss_list after an empty save = %v, want empty", got)
	}
}
