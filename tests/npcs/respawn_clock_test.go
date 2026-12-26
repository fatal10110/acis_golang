package npcs

import (
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameservertest"
)

// TestRespawnIsDatedByTheServerClock has the wolf of a 60 s spawn leave the
// world some time into the server's run: its respawn comes due 60 s later on
// the server clock.
func TestRespawnIsDatedByTheServerClock(t *testing.T) {
	t.Parallel()
	w := bootFolkWorld(t, map[string]string{},
		gameservertest.WithNPCs(batch1Templates(idReleaseWolfID)),
		gameservertest.WithNpcSpawns(batch1Table(t, idReleaseList)),
	)
	wolves := (&makerWorld{srv: w.srv}).inWorld(idReleaseWolfID)
	if len(wolves) != 1 {
		t.Fatalf("wolves = %d, want 1", len(wolves))
	}
	w.srv.Advance(t, 5*time.Second)

	before := w.srv.Now()
	wolves[0].DeleteMe()
	w.srv.Settle(t)
	after := w.srv.Now()
	due, ok := w.srv.RespawnDeadline(t, idReleaseSlot)
	if !ok {
		t.Fatal("no respawn armed for the wolf that left")
	}
	if due.Before(before.Add(time.Minute)) || due.After(after.Add(time.Minute)) {
		t.Fatalf("respawn due at %v, want 60 s after the wolf left (%v..%v)", due, before, after)
	}
}
