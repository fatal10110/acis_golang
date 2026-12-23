package npcs

import (
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/lottery"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
)

// TestLotteryDrawingCountsUnsavedTickets pins #5734 for the drawing: a ticket
// whose row the database has refused since its sale is counted with the
// stored ones, once each, whether or not the row lands before the drawing.
func TestLotteryDrawingCountsUnsavedTickets(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		lands bool
	}{{"still refused", false}, {"saved since", true}} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			start := time.Date(2026, time.November, 18, 12, 0, 0, 0, time.Local)
			endDate := start.Add(20 * time.Minute).UnixMilli()
			rolls := 0
			// The stored ticket and the bought one both hold 1 to 5, the
			// numbers drawn.
			w, _ := bootLotteryWith(t, []gameservertest.Option{gameservertest.WithDrivenClockStart(start)},
				seedRounds(t, []any{5, 0, 0, 70000, 70000, 0, 0, 0, endDate, 0}), 10000, []heldTicket{{5, 31, 0}},
				lottery.WithRoll(func(int) int { rolls++; return (rolls - 1) % 5 }))
			if !w.srv.DrivesClock() {
				t.Skip("waiting out a drawing needs the driven clock")
			}
			allow := w.srv.RefuseWrites(t, "items", "INSERT")
			w.talkTo(t, w.seller)
			w.loto(t, 0)
			w.loto(t, 21)
			for n := 1; n <= 5; n++ {
				w.loto(t, n)
			}
			w.loto(t, 22)
			held := w.heldTickets(t)
			if len(held) != 2 {
				t.Fatalf("tickets after buying = %v, want 2", held)
			}
			stored := func() (n int) {
				t.Helper()
				if err := w.srv.DB.QueryRow("SELECT COUNT(*) FROM items WHERE object_id = ?", held[1][0]).Scan(&n); err != nil {
					t.Fatal(err)
				}
				return n
			}
			if tc.lands {
				allow()
				w.srv.FlushItems(t)
				if stored() != 1 {
					t.Fatal("the bought ticket has no row")
				}
			}

			w.srv.Advance(t, 20*time.Minute)
			w.srv.AdvanceUntil(t, "the drawing", func() bool { return w.srv.Lottery.Status().Round == 6 })
			if !tc.lands && stored() != 0 {
				t.Fatal("the bought ticket was stored before the drawing")
			}
			// 60% of the 72,000 jackpot, shared by two tickets.
			if place, prize := w.srv.Lottery.Check(5, lottery.Numbers{Low: 31}); place != 1 || prize != 21600 {
				t.Fatalf("winning ticket checks as place %d prize %d, want 1 and 21600", place, prize)
			}
		})
	}
}
