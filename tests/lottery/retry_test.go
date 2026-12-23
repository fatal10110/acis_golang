package lottery

import (
	"context"
	"errors"
	"testing"
	"time"

	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	"github.com/fatal10110/acis_golang/internal/gameserver/data/sql/sqltest"
	"github.com/fatal10110/acis_golang/internal/gameserver/lottery"
	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
	"github.com/rs/zerolog"
)

// flakyStore fails its first fails ticket reads, the first of them partway
// through: it hands back the tickets read so far with the error.
type flakyStore struct {
	*gamesql.LotteryStore
	fails int
	reads int
}

func (s *flakyStore) Tickets(ctx context.Context, id int32) ([]lottery.StoredTicket, error) {
	s.reads++
	tickets, err := s.LotteryStore.Tickets(ctx, id)
	if err != nil || s.reads > s.fails {
		return tickets, err
	}
	if s.reads == 1 && len(tickets) > 1 {
		return tickets[1:], errors.New("connection lost while reading tickets")
	}
	return nil, errors.New("connection refused")
}

// laneWriter runs each job at once on the caller, refusing the first refuse
// of them as a closed writer does.
type laneWriter struct {
	refuse int
	jobs   int
}

func (w *laneWriter) Enqueue(_ int32, job func()) bool {
	w.jobs++
	if w.jobs <= w.refuse {
		return false
	}
	job()
	return true
}

// drawnRecorder records the drawings announced.
type drawnRecorder struct{ drawn [][3]int32 }

func (*drawnRecorder) OnSale(int32) {}
func (*drawnRecorder) SalesClosed() {}
func (a *drawnRecorder) Drawn(round, prize, winners int32) {
	a.drawn = append(a.drawn, [3]int32{round, prize, winners})
}

// TestLotteryDrawingWaitsForTheTicketRead draws round 7, its jackpot 64000,
// while its tickets cannot be read: nothing settles, the round stays on with
// its jackpot, and once a later read succeeds with the same numbers the
// five-number ticket takes the first place's prize.
func TestLotteryDrawingWaitsForTheTicketRead(t *testing.T) {
	// rollsA draw 3, 7, 17, 18 and 20 in six rolls; ticket 68/11 holds
	// exactly those, ticket 1/3 matches 17 and 18 only.
	winning := lottery.Numbers{Low: 68, High: 11}
	for _, tc := range []struct {
		name    string
		fails   int
		refuse  int
		writer  bool
		retries int
	}{
		{name: "read fails partway, then fails, read inline", fails: 2, retries: 2},
		{name: "read fails partway on the persistence lane", fails: 1, writer: true, retries: 1},
		{name: "read job refused, then read fails", fails: 1, refuse: 1, writer: true, retries: 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := sqltest.SharedDB(t)
			if _, err := db.Exec("INSERT INTO games (id, idnr, number1, number2, prize, newprize, prize1, prize2, prize3, enddate, finished) VALUES (1, 7, 0, 0, 64000, 64000, 0, 0, 0, ?, 0)",
				parseInstant(t, "2026-10-10T19:00:00Z").UnixMilli()); err != nil {
				t.Fatalf("seed round: %v", err)
			}
			seedTicket(t, db, 7, 68, 11)
			seedTicket(t, db, 7, 1, 3)

			rolls := 0
			roll := func(n int) int {
				if n != 20 || rolls == len(rollsA) {
					t.Fatalf("roll(%d) after %d rolls", n, rolls)
				}
				rolls++
				return rollsA[rolls-1]
			}
			store := &flakyStore{LotteryStore: gamesql.NewLotteryStore(db), fails: tc.fails}
			out := &drawnRecorder{}
			var writes lottery.Writer
			if tc.writer {
				writes = &laneWriter{refuse: tc.refuse}
			}
			loop := sim.NewInline(parseInstant(t, "2026-10-10T18:55:00Z"))
			l := lottery.New(lottery.DefaultConfig(), store, writes, out, loop.NewQueue("lottery"), zerolog.Nop(), lottery.WithRoll(roll))
			defer l.Stop()
			if err := l.Restore(context.Background()); err != nil {
				t.Fatalf("restore: %v", err)
			}
			l.Start()
			loop.Run()

			row := func() (finished, prize, newPrize, prize1 int32) {
				t.Helper()
				if err := db.QueryRow("SELECT finished, prize, newprize, prize1 FROM games WHERE idnr = 7").Scan(&finished, &prize, &newPrize, &prize1); err != nil {
					t.Fatalf("read round 7: %v", err)
				}
				return
			}
			drawing := parseInstant(t, "2026-10-10T19:00:00Z")
			next := func(want time.Time) {
				t.Helper()
				at, ok := loop.NextTimer()
				if !ok || !at.Equal(want) {
					t.Fatalf("next step at %v (%t), want %v", at, ok, want)
				}
				loop.Advance(at.Sub(loop.Now()))
			}

			// The drawing at 19:00 and every retry a minute apart find no
			// tickets to read: the round stays unsettled.
			for i := range tc.retries {
				next(drawing.Add(time.Duration(i) * time.Minute))
				if len(out.drawn) != 0 {
					t.Fatalf("attempt %d announced %v", i+1, out.drawn)
				}
				if st := l.Status(); st.Round != 7 || st.Prize != 64000 || !st.Started {
					t.Fatalf("attempt %d status %+v, want round 7 running with jackpot 64000", i+1, st)
				}
				if place, prize := l.Check(7, winning); place != 0 || prize != 0 {
					t.Fatalf("attempt %d: winning ticket checks as place %d prize %d before the drawing settles", i+1, place, prize)
				}
				if finished, prize, newPrize, _ := row(); finished != 0 || prize != 64000 || newPrize != 64000 {
					t.Fatalf("attempt %d stored finished=%d prize=%d newprize=%d, want the round unfinished at 64000", i+1, finished, prize, newPrize)
				}
				if rolls != 6 {
					t.Fatalf("attempt %d rolled %d times, want the six of the drawing only", i+1, rolls)
				}
			}

			// The next retry reads every ticket and settles the round.
			next(drawing.Add(time.Duration(tc.retries) * time.Minute))
			if want := [][3]int32{{7, 64000, 1}}; len(out.drawn) != 1 || out.drawn[0] != want[0] {
				t.Fatalf("announced %v, want %v", out.drawn, want)
			}
			if rolls != 6 {
				t.Fatalf("rolled %d times, want the six of the drawing only", rolls)
			}
			// 60% of 64000 less the fourth place's 200 goes to the one
			// five-number ticket; the next round gets 50000 + 64000 less
			// both payouts.
			if place, prize := l.Check(7, winning); place != 1 || prize != 38280 {
				t.Fatalf("winning ticket checks as place %d prize %d, want place 1 prize 38280", place, prize)
			}
			if place, prize := l.Check(7, lottery.Numbers{Low: 1, High: 3}); place != 4 || prize != 200 {
				t.Fatalf("two-number ticket checks as place %d prize %d, want place 4 prize 200", place, prize)
			}
			if finished, prize, newPrize, prize1 := row(); finished != 1 || prize != 64000 || newPrize != 75520 || prize1 != 38280 {
				t.Fatalf("stored finished=%d prize=%d newprize=%d prize1=%d, want 1 64000 75520 38280", finished, prize, newPrize, prize1)
			}
			if st := l.Status(); st.Round != 8 || st.Started {
				t.Fatalf("status %+v, want round 8 waiting to start", st)
			}
			if store.reads != tc.fails+1 {
				t.Fatalf("read the tickets %d times, want %d", store.reads, tc.fails+1)
			}
		})
	}
}
