package lifecycle

import (
	"context"
	"database/sql"
	"slices"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/dbtest"
	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	"github.com/fatal10110/acis_golang/internal/gameserver/fishchamp"
	"github.com/fatal10110/acis_golang/internal/gameserver/raidpoint"
	"github.com/fatal10110/acis_golang/internal/gameserver/sevensigns"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
)

func storedRaidPoints(t *testing.T, db *sql.DB) []raidpoint.Row {
	t.Helper()
	rows, err := gamesql.NewRaidPointStore(db).Load(context.Background())
	if err != nil {
		t.Fatalf("load raid points: %v", err)
	}
	return rows
}

// TestHeldRaidPointsLandInOrder pins #5734 for the raid points: totals and
// the monthly wipe the database refuses are held, and land in the order they
// were made, on the retry tick as at shutdown.
func TestHeldRaidPointsLandInOrder(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		land func(*testing.T, *gameservertest.Server)
	}{
		{"retry", func(t *testing.T, srv *gameservertest.Server) { srv.RetryHeldWrites(t) }},
		{"shutdown", func(t *testing.T, srv *gameservertest.Server) { srv.Shutdown(t) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			fault := &dbtest.Fault{}
			srv := gameservertest.Boot(t,
				gameservertest.WithCharacter("Newbie", 1, 0),
				gameservertest.WithWantChars(1),
				gameservertest.WithDBFault(fault),
			)
			me := srv.SoleObjectID(t)
			srv.RaidPoints.Add(me, 25002, 7)
			srv.FlushPersistence(t)

			fault.Arm()
			srv.RaidPoints.Add(me, 25001, 10)
			srv.FlushPersistence(t)
			srv.RaidPoints.CleanUp()
			srv.RaidPoints.Add(me, 25001, 3)
			srv.RaidPoints.Add(me, 25001, 2)
			srv.FlushPersistence(t)
			if got := srv.HeldWrites(); got != 4 {
				t.Fatalf("held writes = %d, want every change of the points", got)
			}
			fault.Disarm()
			tc.land(t, srv)
			if got, want := storedRaidPoints(t, srv.DB), []raidpoint.Row{{CharID: me, BossID: 25001, Points: 5}}; !slices.Equal(got, want) {
				t.Fatalf("stored points = %+v, want %+v", got, want)
			}
		})
	}
}

// TestHeldSevenSignsSavesKeepThePeriodsGoing pins #5734 for the Seven Signs
// and the festival: with the database down two period changes run to their
// end, the second behind the held save of the first, and once it is back the
// newest period and the new cycle's festival scores are stored.
func TestHeldSevenSignsSavesKeepThePeriodsGoing(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 1, 7, 12, 0, 0, 0, time.UTC)
	var change func()
	fault := &dbtest.Fault{}
	srv := gameservertest.Boot(t,
		gameservertest.WithCharacter("Newbie", 1, 0),
		gameservertest.WithWantChars(1),
		gameservertest.WithDBFault(fault),
		gameservertest.WithSevenSignsClock(func() time.Time { return now }),
		gameservertest.WithSevenSignsTimer(func(_ time.Duration, fn func()) *time.Timer { change = fn; return nil }),
		seedSevenSignsStatus(t, func(row *sevensigns.StatusRow) {
			row.Cycle, row.Period, row.LastSave = 4, sevensigns.SealValidation, now
		}),
	)

	fault.Arm()
	for _, want := range []sevensigns.Period{sevensigns.Recruiting, sevensigns.Competition} {
		fire := change
		change = nil
		fire()
		srv.SevenSigns.WaitIdle()
		if got := srv.SevenSigns.CurrentPeriod(); got != want || change == nil {
			t.Fatalf("period = %v, next change armed %v; want %v and the change over", got, change != nil, want)
		}
	}
	srv.FlushPersistence(t)
	if srv.HeldWrites() == 0 {
		t.Fatal("no save is held")
	}
	if cycle, period, _ := statusRow(t, srv.DB); cycle != 4 || period != "SEAL_VALIDATION" {
		t.Fatalf("status row with the database down = (%d, %s), want it untouched", cycle, period)
	}

	fault.Disarm()
	srv.RetryHeldWrites(t)
	if got := srv.HeldWrites(); got != 0 {
		t.Fatalf("held writes after the retry = %d, want 0", got)
	}
	if cycle, period, _ := statusRow(t, srv.DB); cycle != 5 || period != "COMPETITION" {
		t.Fatalf("status row = (%d, %s), want (5, COMPETITION)", cycle, period)
	}
	var blank int
	if err := srv.DB.QueryRow(`SELECT COUNT(*) FROM seven_signs_festival WHERE cycle = 5 AND score = 0`).Scan(&blank); err != nil || blank != 10 {
		t.Fatalf("cycle 5's blank scores = %d (%v), want 10", blank, err)
	}
}

// TestHeldFishingSaveTakesLaterCatches pins #5734 for the fishing
// championship: a catch made while a save is held is stored with it, and one
// made after it landed still queues its own save.
func TestHeldFishingSaveTakesLaterCatches(t *testing.T) {
	t.Parallel()
	const lure = 6519
	fault := &dbtest.Fault{}
	srv := gameservertest.Boot(t,
		gameservertest.WithCharacter("Newbie", 1, 0),
		gameservertest.WithWantChars(1),
		gameservertest.WithDBFault(fault),
		gameservertest.WithFishingChampionship(fishchamp.DefaultConfig(), nil, fishchamp.WithRoll(func(int) int { return 0 })),
	)
	champ := srv.FishingChampionship
	stored := func() []string {
		t.Helper()
		_, entries, err := gamesql.NewFishingChampionshipStore(srv.DB).Load(context.Background())
		if err != nil {
			t.Fatalf("load the championship: %v", err)
		}
		var names []string
		for _, e := range entries {
			names = append(names, e.Name)
		}
		slices.Sort(names)
		return names
	}
	srv.FlushPersistence(t)

	fault.Arm()
	for _, name := range []string{"Ann", "Bob"} {
		champ.NewFish(name, lure)
		srv.FlushPersistence(t)
	}
	if srv.HeldWrites() == 0 || len(stored()) != 0 {
		t.Fatalf("held writes %d, stored fishers %q; want a held save and none stored", srv.HeldWrites(), stored())
	}
	fault.Disarm()
	srv.RetryHeldWrites(t)
	if got := stored(); srv.HeldWrites() != 0 || !slices.Equal(got, []string{"Ann", "Bob"}) {
		t.Fatalf("held writes %d, stored fishers %q; want Ann and Bob", srv.HeldWrites(), got)
	}

	champ.NewFish("Cid", lure)
	srv.FlushPersistence(t)
	if got := stored(); !slices.Equal(got, []string{"Ann", "Bob", "Cid"}) {
		t.Fatalf("stored fishers after a later catch = %q, want Cid's too", got)
	}
}
