package clan

import (
	"testing"
	"time"
)

// TestLeaderOffRosterHoldsPrivileges has the clan's leader still answer every
// privilege once the roster no longer lists it, as it does while its clan is
// being destroyed; anyone else off the roster holds none.
func TestLeaderOffRosterHoldsPrivileges(t *testing.T) {
	table := NewTable()
	table.Restore(Snapshot{Clans: []Row{{ID: 1, Name: "Emptied", LeaderID: 10}}}, time.Now(), 1)
	cl, _ := table.Get(1)
	if cl.IsMember(10) {
		t.Fatal("the leader is on the roster; want it unlisted")
	}
	if !cl.HasPrivilege(10, PrivDismiss) {
		t.Error("the unlisted leader lost its privileges")
	}
	if cl.HasPrivilege(11, PrivDismiss) {
		t.Error("an unlisted non-leader holds a privilege")
	}
}
