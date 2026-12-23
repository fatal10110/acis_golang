package lottery

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	"github.com/fatal10110/acis_golang/internal/gameserver/data/sql/sqltest"
	"github.com/fatal10110/acis_golang/internal/gameserver/lottery"
	"github.com/fatal10110/acis_golang/internal/gameserver/persist"
	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
	"github.com/rs/zerolog"
)

// refusingStore refuses every write of a round while down; with lands set
// the write reaches the table all the same, unreported.
type refusingStore struct {
	*gamesql.LotteryStore
	down  atomic.Bool
	lands bool
}

func (s *refusingStore) write(run func() error) error {
	if !s.down.Load() {
		return run()
	}
	if s.lands {
		if err := run(); err != nil {
			return err
		}
	}
	return errors.New("connection lost")
}

func (s *refusingStore) InsertRound(ctx context.Context, id int32, endDate int64, prize int32) error {
	return s.write(func() error { return s.LotteryStore.InsertRound(ctx, id, endDate, prize) })
}

func (s *refusingStore) SavePrize(ctx context.Context, id, prize int32) error {
	return s.write(func() error { return s.LotteryStore.SavePrize(ctx, id, prize) })
}

func (s *refusingStore) FinishRound(ctx context.Context, id, prize, newPrize int32, draw lottery.Draw) error {
	return s.write(func() error { return s.LotteryStore.FinishRound(ctx, id, prize, newPrize, draw) })
}

// TestHeldLotteryWritesLandInOrder pins #5734 for the lottery: with every
// write of its rounds refused, from the first round's insert on, tickets
// still sell, the round is drawn from the tickets stored and the next one
// goes on sale; the held writes then land in the order they were made, on a
// retry as at shutdown, whether or not each had landed unreported before.
func TestHeldLotteryWritesLandInOrder(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		lands bool
		land  func(*persist.Worker) error
	}{
		{"retry", false, func(w *persist.Worker) error { return w.Flush(context.Background(), persist.LotteryOwner) }},
		{"shutdown", false, func(w *persist.Worker) error { return w.Close(context.Background()) }},
		{"landed unreported", true, func(w *persist.Worker) error { return w.Flush(context.Background(), persist.LotteryOwner) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			db := sqltest.SharedDB(t)
			seedTicket(t, db, 1, 68, 11)
			store := &refusingStore{LotteryStore: gamesql.NewLotteryStore(db), lands: tc.lands}
			store.down.Store(true)
			worker := persist.New(zerolog.Nop())
			t.Cleanup(func() { _ = worker.Close(context.Background()) })
			loop := sim.NewInline(parseInstant(t, "2026-10-07T10:00:00Z"))
			out := &drawnRecorder{}
			rolls := 0
			roll := func(int) int { rolls++; return rollsA[(rolls-1)%len(rollsA)] }
			l := lottery.New(lottery.DefaultConfig(), store, worker, out, loop.NewQueue("lottery"), zerolog.Nop(), lottery.WithRoll(roll))
			defer l.Stop()
			if err := l.Restore(context.Background()); err != nil {
				t.Fatal(err)
			}
			settle := func() {
				t.Helper()
				if err := worker.Flush(context.Background()); err != nil {
					t.Fatal(err)
				}
				loop.Run()
			}
			l.Start()
			loop.Run()
			settle()
			first := l.Status()
			l.IncreasePrize(2000)
			settle()

			// The drawing reads its ticket although older writes are held.
			loop.Advance(time.UnixMilli(first.EndDate).Sub(loop.Now()))
			settle()
			if len(out.drawn) != 1 || out.drawn[0] != [3]int32{1, first.Prize + 2000, 1} {
				t.Fatalf("drawings = %v, want round 1 with its winner", out.drawn)
			}
			loop.Advance(time.Minute)
			settle()
			second := l.Status()
			if second.Round != 2 || !second.Selling {
				t.Fatalf("status after the drawing = %+v, want round 2 on sale", second)
			}
			if got := worker.Held(); got != 4 {
				t.Fatalf("held writes = %d, want insert, jackpot, drawing and the next insert", got)
			}

			store.down.Store(false)
			if err := tc.land(worker); err != nil {
				t.Fatal(err)
			}
			if got := worker.Held(); got != 0 {
				t.Fatalf("held writes = %d after they could land", got)
			}
			rounds, err := gamesql.NewLotteryStore(db).LoadRounds(context.Background())
			if err != nil || len(rounds) != 2 {
				t.Fatalf("stored rounds = %+v, %v; want two", rounds, err)
			}
			if r := rounds[0]; !r.Finished || r.Prize != first.Prize+2000 || r.NewPrize != second.Prize || r.Draw.Numbers != (lottery.Numbers{Low: 68, High: 11}) || r.Draw.Prize1 == 0 || r.EndDate != first.EndDate {
				t.Errorf("round 1 = %+v, want it drawn, passing %d on", r, second.Prize)
			}
			if r := rounds[1]; r.Finished || r.Prize != second.Prize || r.NewPrize != second.Prize || r.EndDate != second.EndDate {
				t.Errorf("round 2 = %+v, want it on sale at %+v", r, second)
			}
		})
	}
}
