package fishchamp

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	"github.com/fatal10110/acis_golang/internal/gameserver/data/sql/sqltest"
	"github.com/fatal10110/acis_golang/internal/gameserver/fishchamp"
	"github.com/fatal10110/acis_golang/internal/gameserver/persist"
	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
	"github.com/rs/zerolog"
)

// countingStore counts the saves that reached the database.
type countingStore struct {
	*gamesql.FishingChampionshipStore
	saves atomic.Int32
}

func (s *countingStore) Save(ctx context.Context, end int64, entries []fishchamp.Entry) error {
	s.saves.Add(1)
	return s.FishingChampionshipStore.Save(ctx, end, entries)
}

// TestFishingChampionshipStopSavesAndEndsNoWeek pins what a stop does with
// work under way: Stop stores the catches itself, a save queued before it
// still lands when the writer drains, and the running week no longer ends.
func TestFishingChampionshipStopSavesAndEndsNoWeek(t *testing.T) {
	ctx := context.Background()
	store := &countingStore{FishingChampionshipStore: gamesql.NewFishingChampionshipStore(sqltest.SharedDB(t))}
	worker := persist.New(zerolog.Nop())
	t.Cleanup(func() { _ = worker.Close(context.Background()) })
	loop := sim.NewInline(parseInstant(t, "2026-10-07T10:00:00Z"))
	c := fishchamp.New(fishchamp.DefaultConfig(), store, worker, loop.NewQueue("fishchamp"), zerolog.Nop(),
		fishchamp.WithRoll(func(int) int { return 0 }))
	if err := c.Restore(ctx); err != nil {
		t.Fatal(err)
	}
	c.Start()
	loop.Run()
	if err := worker.Flush(ctx); err != nil {
		t.Fatal(err)
	}

	release := make(chan struct{})
	worker.Enqueue(persist.FishingOwner, func() { <-release })
	before := store.saves.Load()
	if catch, ok := c.NewFish("Angler", 0); !ok || !catch.Registered {
		t.Fatalf("catch = %+v, %v; want it registered", catch, ok)
	}
	if err := c.Stop(ctx); err != nil {
		t.Fatal(err)
	}
	if got := store.saves.Load() - before; got != 1 {
		t.Fatalf("saves when Stop returned = %d, want its own", got)
	}
	check := func(when string) (end int64) {
		t.Helper()
		end, entries, err := store.Load(ctx)
		if err != nil || len(entries) != 1 || entries[0].Name != "Angler" || entries[0].Reward != fishchamp.RewardNone {
			t.Fatalf("stored fishers %s = %+v, %v; want Angler in the running week", when, entries, err)
		}
		return end
	}
	end := check("at the stop")

	loop.Advance(14 * 24 * time.Hour)
	close(release)
	if err := worker.Close(ctx); err != nil {
		t.Fatal(err)
	}
	if got := store.saves.Load() - before; got != 2 {
		t.Fatalf("saves once the writer drained = %d, want Stop's and the queued one", got)
	}
	if got := check("after the week's end"); got != end {
		t.Fatalf("stored week end = %d, want %d still", got, end)
	}
}
