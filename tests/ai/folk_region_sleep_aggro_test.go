package ai

import (
	"testing"
)

// TestFolkRegionSleepClearsItsAggro pins Npc.onInactiveRegion for a
// civilian NPC: once the last player leaves its region, the NPC forgets its
// aggro list, as a monster does; while a player stays near, it keeps it.
func TestFolkRegionSleepClearsItsAggro(t *testing.T) {
	t.Parallel()
	srv, at := bootSleepLatch(t)
	needsDrivenClock(t, srv)
	target := characterOf(t, srv)
	f := srv.SpawnFolkNPCAt(t, folkFighterTemplate(folkPatrolID), offset(at, 40))
	if !f.Queue().Post(func() { f.AddAttackDesireDamage(target, 5, 10) }) {
		t.Fatal("the folk's queue is closed")
	}
	srv.Settle(t)
	if hated, ok := f.MostHated(); !ok || hated.ObjectID() != target.ObjectID() {
		t.Fatalf("most hated is not the character %d (found one %v)", target.ObjectID(), ok)
	}
	cycle(t, srv)
	if _, ok := f.MostHated(); !ok {
		t.Fatal("an AI cycle with a player in the region emptied the aggro list")
	}

	logOut(t, srv, f)
	if hated, ok := f.MostHated(); ok {
		t.Fatalf("most hated after its region went quiet = %d, want none", hated.ObjectID())
	}
}
