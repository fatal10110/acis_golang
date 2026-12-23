package character

import (
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/dbtest"
	"github.com/fatal10110/acis_golang/internal/gameserver/persist"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
)

// TestRecommendationWaitingOutAnUnreportedRefreshStoresNothing: a refresh
// that could not pause the lanes runs beside the writes made before it. One
// of them, started before the refresh was tried and waiting while it is
// stored, does not put back what the refresh took when the commit lands but
// is reported failed.
//
// The taker's count waits on the locked table; the refresh waits for that
// write, and the giver's record and remaining count wait for the refresh.
func TestRecommendationWaitingOutAnUnreportedRefreshStoresNothing(t *testing.T) {
	fault := &dbtest.Fault{}
	w := bootRecommendationTask(t, gameservertest.WithCapturedLog(), gameservertest.WithDBFault(fault))
	lanes := map[uint32]bool{}
	for _, id := range []int32{w.giverID, w.takerID, persist.RecommendationsOwner} {
		lanes[persist.LaneIndex(id)] = true
	}
	if len(lanes) != 3 {
		t.Fatal("the giver, the taker and the refresh must have a lane each")
	}

	releaseGiver := w.srv.HoldPersistenceLane(t, w.giverID)
	releaseTaker := w.srv.HoldPersistenceLane(t, w.takerID)
	w.recommend(t)
	unlock := w.srv.LockTable(t, "characters")
	releaseTaker()
	awaitStatementOnLock(t, w, "UPDATE characters SET rec_have%")

	fault.DropCommitReply()
	w.srv.TimeOutDailyRecommendationRefresh(t)
	awaitBlockedOnMutex(t, "storeRecommendationRefreshes")
	releaseGiver()
	awaitBlockedOnMutex(t, "holdRecommendationWrite")
	unlock()

	w.srv.Settle(t)
	w.srv.FlushPersistence(t)
	w.srv.RequireHeld(t, 0)
	if log := w.srv.LogText(); !strings.Contains(log, "store recommendation refresh") {
		t.Fatalf("the unreported refresh logged no failure:\n%s", log)
	}
	w.requireRecords(t, "after the refresh")
	w.requireCounts(t, "after the refresh", map[int32][2]int{w.giverID: {5, 6}, w.takerID: {0, 3}, w.sleeperID: {7, 9}})
}

// awaitBlockedOnMutex returns once a goroutine running function waits for a
// sync.RWMutex, failing the test if none ever does.
func awaitBlockedOnMutex(t *testing.T, function string) {
	t.Helper()
	buf := make([]byte, 4<<20)
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		for _, g := range strings.Split(string(buf[:runtime.Stack(buf, true)]), "\n\n") {
			state, _, _ := strings.Cut(g, "\n")
			if strings.Contains(state, "[sync.RWMutex.") && strings.Contains(g, "."+function) {
				return
			}
		}
		runtime.Gosched()
	}
	t.Fatalf("no goroutine in %s waited for a mutex", function)
}
