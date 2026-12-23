package character

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/dbtest"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/shared/network/clientpackets"
)

const recommendationRecords = "SELECT char_id, target_id FROM character_recommends ORDER BY char_id"

// requireCounts fails unless each character's row holds want, its rec_have
// and rec_left.
func (w *recommendationTaskWorld) requireCounts(t *testing.T, what string, want map[int32][2]int) {
	t.Helper()
	for id, c := range want {
		if have, left := recommendationColumns(t, w.srv, id); have != c[0] || left != c[1] {
			t.Fatalf("%s: stored rec_have %d rec_left %d of %d, want %d and %d", what, have, left, id, c[0], c[1])
		}
	}
}

func (w *recommendationTaskWorld) requireRecords(t *testing.T, what string, want ...string) {
	t.Helper()
	if got := queryRows(t, w.srv.DB, recommendationRecords); !slices.Equal(got, want) {
		t.Fatalf("%s: records = %q, want %q", what, got, want)
	}
}

func (w *recommendationTaskWorld) recommend(t *testing.T) {
	t.Helper()
	w.giver.Send(encodeRequestEvaluate(w.takerID))
	if got := parseSystemMessage(t, w.giver.Read()); got.id != 830 {
		t.Fatalf("recommend message %d, want 830", got.id)
	}
	drainQuiet(t, w.giver)
	drainQuiet(t, w.taker)
}

// refresh advances to the next 13:00 start and lets it run.
func (w *recommendationTaskWorld) refresh(t *testing.T) {
	t.Helper()
	clock := w.srv.ScheduleClock
	due := recommendationTaskDue
	for !due.After(clock.Now()) {
		due = due.Add(24 * time.Hour)
	}
	clock.Advance(due.Sub(clock.Now()))
	w.srv.Settle(t)
	drainQuiet(t, w.giver)
	drainQuiet(t, w.taker)
}

// TestFailedDailyRefreshIsHeld pins #5734 for the daily refresh: one the
// database refuses changes no stored row, is held and lands once it can. A
// recommendation held from before it is counted in, and one given after it
// waits for it, so neither is subtracted from twice or left out.
func TestFailedDailyRefreshIsHeld(t *testing.T) {
	for _, tc := range []struct {
		name string
		land func(*testing.T, *gameservertest.Server)
	}{
		{"retry", func(t *testing.T, srv *gameservertest.Server) { srv.RetryHeldWrites(t); srv.RequireHeld(t, 0) }},
		{"shutdown", func(t *testing.T, srv *gameservertest.Server) { srv.Shutdown(t) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := bootRecommendationTask(t, gameservertest.WithCapturedLog())
			sleeper := fmt.Sprintf("%d %d", w.sleeperID, w.giverID)
			given := fmt.Sprintf("%d %d", w.giverID, w.takerID)

			allow := refuseRecommendations(t, w.srv)
			w.recommend(t)
			w.srv.RequireHeld(t, 2)
			w.refresh(t)
			w.srv.RequireHeld(t, 3)
			if log := w.srv.LogText(); !strings.Contains(log, "scheduled refresh: recommendations") {
				t.Fatalf("the refused refresh logged no failure:\n%s", log)
			}
			w.recommend(t)
			w.srv.RequireHeld(t, 5)
			w.requireRecords(t, "while refused", sleeper)
			w.requireCounts(t, "while refused", map[int32][2]int{w.giverID: {7, 2}, w.takerID: {0, 0}, w.sleeperID: {10, 0}})

			allow()
			tc.land(t, w.srv)
			w.requireRecords(t, "once landed", given)
			w.requireCounts(t, "once landed", map[int32][2]int{w.giverID: {5, 5}, w.takerID: {1, 3}, w.sleeperID: {7, 9}})
		})
	}
}

// TestHeldDailyRefreshesLandInOrder: a refresh still held when the next
// day's begins is stored ahead of it, each once.
func TestHeldDailyRefreshesLandInOrder(t *testing.T) {
	w := bootRecommendationTask(t)
	allow := w.srv.RefuseWrites(t, "characters", "UPDATE")
	w.refresh(t)
	w.recommend(t)
	allow()
	w.refresh(t)
	w.srv.RetryHeldWrites(t)
	w.srv.RequireHeld(t, 0)
	w.requireRecords(t, "after two refreshes")
	w.requireCounts(t, "after two refreshes", map[int32][2]int{w.giverID: {3, 6}, w.takerID: {0, 3}, w.sleeperID: {4, 9}})
}

// TestDailyRefreshLandedUnreportedIsStoredOnce: a refresh whose commit lands
// but is reported failed is not subtracted again when it is run again, and a
// recommendation held from before it does not put back what it took, though
// it is the first to run once the database is back: the taker's selection
// runs its held writes.
func TestDailyRefreshLandedUnreportedIsStoredOnce(t *testing.T) {
	fault := &dbtest.Fault{}
	w := bootRecommendationTask(t, gameservertest.WithCapturedLog(), gameservertest.WithDBFault(fault))
	allow := refuseRecommendations(t, w.srv)
	w.recommend(t)
	w.srv.RequireHeld(t, 2)
	allow()

	fault.LoseCommitReply()
	w.refresh(t)
	if log := w.srv.LogText(); !strings.Contains(log, "scheduled refresh: recommendations") {
		t.Fatalf("the unreported refresh logged no failure:\n%s", log)
	}
	w.srv.RequireHeld(t, 3)
	fault.Disarm()
	w.taker.Send(encodeSingleOpcode(clientpackets.OpcodeRequestRestart))
	drainQuiet(t, w.taker)
	enterWorldQuiet(t, w.taker)
	if c := onlineChar(t, w.srv, w.takerID); c.RecommendationsHave() != 0 || c.RecommendationsLeft() != 3 {
		t.Fatalf("Taker entered holding %d with %d left, want 0 and 3", c.RecommendationsHave(), c.RecommendationsLeft())
	}
	w.srv.RetryHeldWrites(t)
	w.srv.RequireHeld(t, 0)
	w.requireRecords(t, "after the refresh")
	w.requireCounts(t, "after the refresh", map[int32][2]int{w.giverID: {5, 6}, w.takerID: {0, 3}, w.sleeperID: {7, 9}})
}

// TestEnteringWhileTheDailyRefreshIsHeld: a character selected while the
// refresh is held enters with the counters its row will have, so what it
// gives and gets from then on is stored on top of them.
func TestEnteringWhileTheDailyRefreshIsHeld(t *testing.T) {
	w := bootRecommendationTask(t)
	allow := w.srv.RefuseWrites(t, "character_recommends", "DELETE")
	w.refresh(t)
	w.srv.RequireHeld(t, 1)

	sleeper := w.srv.DialClient(t, "player3", 1)
	enterWorldQuiet(t, sleeper)
	c := onlineChar(t, w.srv, w.sleeperID)
	if c.RecommendationsHave() != 7 || c.RecommendationsLeft() != 9 {
		t.Fatalf("Sleeper entered holding %d with %d left, want 7 and 9", c.RecommendationsHave(), c.RecommendationsLeft())
	}
	if refusal := c.CheckRecommend(onlineChar(t, w.srv, w.giverID)); refusal != 0 {
		t.Fatalf("Sleeper may not recommend Giver again: refusal %d", refusal)
	}

	allow()
	w.srv.RetryHeldWrites(t)
	w.srv.RequireHeld(t, 0)
	w.requireRecords(t, "once landed")
	w.requireCounts(t, "once landed", map[int32][2]int{w.sleeperID: {7, 9}, w.giverID: {5, 6}})
}
