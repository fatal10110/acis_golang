package pets

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/summon"
	"github.com/fatal10110/acis_golang/internal/testsupport/clientwire"
	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/fatal10110/acis_golang/shared/network/clientpackets"
)

// requireSummonFollowsOnceOwnerAppears takes over after a script sent the
// owner and then wolf to dest, wolf landed and the owner's client still
// loading. Until that client reports Appearing the owner is out of wolf's
// sight, so a wolf think in between drops the follow
// (SummonMove.friendlyFollowTask); the owner's landing brings wolf to it
// once more and turns the follow back on (Player.onTeleported,
// SummonAI.onEvtTeleported). The think is posted here, as the AI cycle that
// ran the script leaves its own wolf think on either side of the jumps.
func requireSummonFollowsOnceOwnerAppears(t *testing.T, h *petWorld, wolf *summon.Actor, dest location.Location) {
	t.Helper()
	if wolf.Teleporting() {
		t.Fatal("wolf still marked teleporting after its own jump")
	}
	if !wolf.Queue().Post(func() { _ = wolf.Think() }) {
		t.Fatal("the wolf's queue is closed")
	}
	h.srv.Settle(t)
	if wolf.FollowActive() {
		t.Fatal("wolf follows an owner that has not appeared yet, want the follow dropped")
	}

	h.client.Send(clientwire.SingleOpcode(clientpackets.OpcodeAppearing))
	frames := drainFrames(t, h.client)
	if got, _ := teleports(frames, wolf.ObjectID()); len(got) != 1 || got[0].X != dest.X || got[0].Y != dest.Y {
		t.Fatalf("wolf teleports on the owner's landing = %v, want one to %d,%d", got, dest.X, dest.Y)
	}
	if at := positionOf(wolf); at.X != dest.X || at.Y != dest.Y {
		t.Fatalf("wolf stands at %v after the owner's landing, want %d,%d", at, dest.X, dest.Y)
	}
	if wolf.Teleporting() || !wolf.FollowActive() || wolf.Intent() != summon.IntentFollowOwner {
		t.Fatalf("wolf teleporting = %v following = %v intent = %v, want it landed and following its owner",
			wolf.Teleporting(), wolf.FollowActive(), wolf.Intent())
	}
	// The owner is in sight again: the next think keeps the follow.
	if !wolf.Queue().Post(func() { _ = wolf.Think() }) {
		t.Fatal("the wolf's queue is closed")
	}
	h.srv.Settle(t)
	if !wolf.FollowActive() {
		t.Fatal("wolf dropped the follow after its owner appeared")
	}
}
