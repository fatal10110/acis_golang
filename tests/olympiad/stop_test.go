package olympiad

import (
	"context"
	"slices"
	"testing"
	"time"

	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	"github.com/fatal10110/acis_golang/internal/gameserver/data/sql/sqltest"
	"github.com/fatal10110/acis_golang/internal/gameserver/olympiad"
	"github.com/fatal10110/acis_golang/internal/gameserver/persist"
	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
	"github.com/rs/zerolog"
)

// electRecorder records each election among the database writes.
type electRecorder struct{ tr *trace }

func (h electRecorder) Elect(election int64) error {
	h.tr.add("DB elect %d", election)
	return nil
}

// TestOlympiadStopRunsQueuedWritesAndDropsUnstartedSteps pins what a stop
// does with work under way: the writes of an Olympiad's end that already ran,
// the election included, all land before Stop returns, its own save behind
// them, while an end asked for but not started never runs.
func TestOlympiadStopRunsQueuedWritesAndDropsUnstartedSteps(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db := sqltest.SharedDB(t)
	seedNobles(t, db, 2, map[int32]int{1001: 5})
	worker := persist.New(zerolog.Nop())
	t.Cleanup(func() { _ = worker.Close(context.Background()) })
	// The announcements are made on the loop, the writes on the worker.
	announced, written := &trace{}, &trace{}
	loop := sim.NewInline(time.Date(2026, 10, 7, 20, 0, 0, 0, time.UTC))
	queue := loop.NewQueue("olympiad")
	o := olympiad.New(olympiad.DefaultConfig(), traceStore{gamesql.NewOlympiadStore(db), written}, worker,
		traceAnnouncer{announced}, electRecorder{written}, queue, zerolog.Nop())
	if err := o.Restore(ctx); err != nil {
		t.Fatal(err)
	}
	o.Start()
	loop.Run()

	// The persistence lane is held, so the first end's writes are still
	// queued when the Olympiad stops.
	release := make(chan struct{})
	worker.Enqueue(persist.OlympiadOwner, func() { <-release })
	o.SelectHeroes()
	loop.Run()
	o.SelectHeroes()

	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		o.Stop(ctx)
	}()
	for queue.Post(func() {}) { // until Stop closed the queue
		time.Sleep(time.Millisecond)
	}
	close(release)
	<-stopped

	const validation = "2026-10-08T20:00:00Z"
	want := []string{
		"DB save_nobles 1001:5", "DB save_status 2 " + validation, "DB save_nobles 1001:5",
		"DB elect 1", "DB snapshot_month", "DB save_status 2 " + validation,
		"DB save_status 2 " + validation, "DB save_nobles 1001:5",
	}
	if !slices.Equal(written.lines, want) {
		t.Fatalf("writes when Stop returned = %q, want %q", written.lines, want)
	}
	loop.Advance(48 * time.Hour)
	if err := worker.Flush(ctx); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(written.lines, want) {
		t.Fatalf("writes after the stop = %q, want %q", written.lines, want)
	}
	if want := []string{"ANN game_started", "ANN cycle_ended 2"}; !slices.Equal(announced.lines, want) {
		t.Fatalf("announcements = %q, want %q", announced.lines, want)
	}
}
