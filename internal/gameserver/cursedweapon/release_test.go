package cursedweapon

import (
	"slices"
	"testing"
	"time"
)

// TestLateReleaseLeavesANewHoldAlone: a release run once its holder holds
// the weapon again writes nothing, or it would delete the new hold's item;
// the end of that hold is released as ever.
func TestLateReleaseLeavesANewHoldAlone(t *testing.T) {
	store := &fakeStore{}
	m, _ := newManager(t, store, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	hold := func(karma int32) {
		t.Helper()
		if _, ok := m.Activate(zariche, Holder{ObjectID: 7, Karma: karma, PKKills: 1}, always(0)); !ok {
			t.Fatal("Activate refused")
		}
	}
	hold(10)
	first, ok := m.Expire(zariche)
	if !ok || !first.Held {
		t.Fatalf("Expire = %+v %v, want the end of a held weapon", first, ok)
	}
	hold(20)
	m.ReleaseHolder(first)
	if len(store.released) != 0 {
		t.Fatalf("released %+v while the weapon is held again, want nothing", store.released)
	}
	second, _ := m.Expire(zariche)
	m.ReleaseHolder(second)
	if want := []release{{7, zariche, 20, 1}}; !slices.Equal(store.released, want) {
		t.Fatalf("released %+v, want %+v", store.released, want)
	}
}
