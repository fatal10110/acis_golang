package clan

import (
	"slices"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/event"
)

// TestReputationChangesAreReported reports each change of a score once,
// naming the member whose action moved it. A deferred change is the
// caller's to show, and a clan below level 5 has no change at all.
func TestReputationChangesAreReported(t *testing.T) {
	s, cl, _, _ := orderedClan(t, 10, 0)
	rec := &event.Recorder{}
	s.SetEvents(rec)

	if !s.TakeReputation(cl, 10, 0) || !s.AddReputation(cl, 5, orderLeaderID) {
		t.Fatal("a level 5 clan's score did not move")
	}
	deferred, changed := s.AddReputationDeferred(cl, 1, orderLeaderID)
	if want := (event.ClanReputationChanged{ClanID: orderClanID, Score: 6, ActorID: orderLeaderID}); !changed || deferred != want {
		t.Fatalf("deferred change = %#v %v, want %#v", deferred, changed, want)
	}
	s.ChangeLevel(cl, 4)
	if s.AddReputation(cl, 5, 0) {
		t.Fatal("a level 4 clan's score moved")
	}

	want := []event.ClanReputationChanged{
		{ClanID: orderClanID, Score: 0, Crossed: -1},
		{ClanID: orderClanID, Score: 5, Crossed: 1, ActorID: orderLeaderID},
	}
	if got := event.Of[event.ClanReputationChanged](rec); !slices.Equal(got, want) {
		t.Fatalf("reported = %#v, want %#v", got, want)
	}
}
