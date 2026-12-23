package lottery

import (
	"context"
	"testing"
	"time"

	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	"github.com/fatal10110/acis_golang/internal/gameserver/data/sql/sqltest"
	"github.com/fatal10110/acis_golang/internal/gameserver/lottery"
	"github.com/fatal10110/acis_golang/internal/gameserver/persist"
	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
	"github.com/rs/zerolog"
)

// TestLotteryStopKeepsWritesAndDropsTheUnsettledDrawing pins what a stop does
// with work under way: a jackpot save already queued lands when the writer
// drains, while a drawing whose tickets were read but which has not settled
// yet is dropped, neither announced nor stored, and is drawn at the next boot
// from that jackpot.
func TestLotteryStopKeepsWritesAndDropsTheUnsettledDrawing(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db := sqltest.SharedDB(t)
	seedTicket(t, db, 1, 68, 11)
	loop := sim.NewInline(parseInstant(t, "2026-10-07T10:00:00Z"))
	boot := func() (*lottery.Lottery, *persist.Worker, *drawnRecorder) {
		t.Helper()
		worker := persist.New(zerolog.Nop())
		t.Cleanup(func() { _ = worker.Close(context.Background()) })
		out, rolls := &drawnRecorder{}, 0
		roll := func(int) int { rolls++; return rollsA[(rolls-1)%len(rollsA)] }
		l := lottery.New(lottery.DefaultConfig(), gamesql.NewLotteryStore(db), worker, out, loop.NewQueue("lottery"), zerolog.Nop(), lottery.WithRoll(roll))
		if err := l.Restore(ctx); err != nil {
			t.Fatal(err)
		}
		l.Start()
		loop.Run()
		if err := worker.Flush(ctx); err != nil {
			t.Fatal(err)
		}
		return l, worker, out
	}
	stored := func() lottery.StoredRound {
		t.Helper()
		rounds, err := gamesql.NewLotteryStore(db).LoadRounds(ctx)
		if err != nil || len(rounds) != 1 {
			t.Fatalf("stored rounds = %+v, %v; want one", rounds, err)
		}
		return rounds[0]
	}

	l, worker, out := boot()
	first := l.Status()
	loop.Advance(time.UnixMilli(first.EndDate).Sub(loop.Now()))
	// The read has run; its continuation waits on the lottery's queue.
	if err := worker.Flush(ctx); err != nil {
		t.Fatal(err)
	}
	release := make(chan struct{})
	worker.Enqueue(persist.LotteryOwner, func() { <-release })
	l.IncreasePrize(2000)

	l.Stop()
	if got := stored().Prize; got != first.Prize {
		t.Fatalf("jackpot stored while the lane is held = %d, want %d", got, first.Prize)
	}
	loop.Advance(time.Hour)
	close(release)
	if err := worker.Close(ctx); err != nil {
		t.Fatal(err)
	}
	if len(out.drawn) != 0 {
		t.Fatalf("drawings announced after the stop: %v", out.drawn)
	}
	if r := stored(); r.Finished || r.Prize != first.Prize+2000 {
		t.Fatalf("round after the stop = %+v, want it undrawn with jackpot %d", r, first.Prize+2000)
	}

	again, _, out := boot()
	defer again.Stop()
	loop.Run()
	if len(out.drawn) != 1 || out.drawn[0] != [3]int32{1, first.Prize + 2000, 1} {
		t.Fatalf("drawings after the next boot = %v, want round 1 with its winner", out.drawn)
	}
}
