package task

import (
	"context"
	"slices"
	"testing"

	"github.com/rs/zerolog"

	"github.com/fatal10110/acis_golang/internal/gameserver/persist"
	"github.com/fatal10110/acis_golang/shared/model/item"
)

// adenaStack is row 1 in ownerID's inventory.
func adenaStack(ownerID int32, count int) *item.Instance {
	return &item.Instance{ObjectID: 1, TemplateID: item.AdenaID, OwnerID: ownerID, Count: count, Location: item.LocationInventory}
}

// lastSave is the only state the newest flush saved.
func lastSave(t *testing.T, flusher *chunkTrackingFlusher) item.InstanceState {
	t.Helper()
	calls := flusher.calls()
	if len(calls) == 0 || len(calls[len(calls)-1].Saves) != 1 {
		t.Fatalf("flushes = %+v, want the newest to save one row", calls)
	}
	return calls[len(calls)-1].Saves[0]
}

// TestItemInstancesLandPending pins that LandPending writes a row once while
// its change is outstanding, naming it twice included, and leaves a row that
// has landed alone.
func TestItemInstancesLandPending(t *testing.T) {
	ctx := context.Background()
	flusher := &chunkTrackingFlusher{}
	instances := NewItemInstances(flusher, item.NewTable(nil), nil, persist.NewOrder(), zerolog.Nop())
	stack := adenaStack(100, 60)
	instances.Add(stack)

	if err := instances.LandPending(ctx, 1, 2, 1); err != nil {
		t.Fatalf("LandPending: %v", err)
	}
	if st := lastSave(t, flusher); st.Count != 60 || st.OwnerID != 100 {
		t.Fatalf("saved %+v, want the outstanding change", st)
	}

	if err := instances.Save(ctx); err != nil {
		t.Fatalf("Save: %v", err)
	}
	before := len(flusher.calls())
	stack.Count = 1 // What a stale instance would still say.
	if err := instances.LandPending(ctx, 1); err != nil {
		t.Fatalf("LandPending of a landed row: %v", err)
	}
	if got := len(flusher.calls()); got != before {
		t.Fatalf("LandPending of a landed row flushed %d times, want none", got-before)
	}
}

// TestItemInstancesLandPendingFollowsTheHolder pins that a row whose item
// was restored by its new holder's login is written from the restored
// instance, whether the login came before the call or inside it, before the
// row's place was taken.
func TestItemInstancesLandPendingFollowsTheHolder(t *testing.T) {
	for _, during := range []bool{false, true} {
		flusher := &chunkTrackingFlusher{}
		instances := NewItemInstances(flusher, item.NewTable(nil), nil, persist.NewOrder(), zerolog.Nop())
		instances.Add(adenaStack(200, 60)) // Traded whole: the instance the giver's write remembers.
		login := func() {
			instances.afterWiden = nil
			restored := instances.ClaimRestoredItems(200, []int32{1})[1]
			if restored == nil {
				t.Fatal("the pending stack was not restored")
			}
			restored.Count = 10
		}
		if during {
			instances.afterWiden = login
		} else {
			login()
		}

		if err := instances.LandPending(context.Background(), 1); err != nil {
			t.Fatalf("LandPending: %v", err)
		}
		if got := len(flusher.calls()); got != 1 {
			t.Fatalf("login during the call %v: %d flushes, want 1", during, got)
		}
		if st := lastSave(t, flusher); st.Count != 10 {
			t.Fatalf("login during the call %v: saved count %d, want the restored stack's 10", during, st.Count)
		}
	}
}

// TestItemInstancesPendingInstanceIsTheNewest pins which instance stands for
// a row two outstanding saves hold: the one the later save took.
func TestItemInstancesPendingInstanceIsTheNewest(t *testing.T) {
	instances := NewItemInstances(nil, item.NewTable(nil), nil, nil, zerolog.Nop())
	older, newer := adenaStack(100, 60), adenaStack(200, 10)
	for n, inst := range []*item.Instance{older, newer} {
		instances.rounds[&saveRound{seq: uint64(n + 1), inflight: map[int32]pendingItem{1: {inst: inst}}}] = struct{}{}
	}
	for range 32 { // The rounds are a map: each walk may start at either.
		if got := instances.pendingInstances([]int32{1}); !slices.Equal(got, []*item.Instance{newer}) {
			t.Fatal("pendingInstances returned the older save's instance")
		}
	}
}
