package castle

import (
	"slices"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/clan"
)

// goneOwner gives Gludio to a clan the manager's registry does not hold,
// as a clan destroyed while it held the castle stands (#5145).
func goneOwner(t *testing.T) (*Manager, *recordingStore, *Castle, int32) {
	t.Helper()
	const gone int32 = 0x10000009
	elsewhere := clan.NewTable()
	elsewhere.Restore(clan.Snapshot{Clans: []clan.Row{{ID: gone, Name: "Gone"}}}, time.Now(), 1)
	cl, _ := elsewhere.Get(gone)
	m, store, _ := newTestManager(t, 0, kings)
	gludio := castleOf(t, m, 1)
	if _, ok := m.SetOwner(gludio, cl); !ok || gludio.OwnerID() != gone {
		t.Fatalf("Gludio owner = %#x, want %#x", gludio.OwnerID(), gone)
	}
	gludio.restore(Row{ID: 1, CurrentTaxPercent: 10, NextTaxPercent: 20, Treasury: 100, TaxRevenue: 30, SeedIncome: 7})
	store.take()
	return m, store, gludio, gone
}

func wantReleased(t *testing.T, store *recordingStore, gludio *Castle, finances string) {
	t.Helper()
	if !gludio.IsFree() {
		t.Fatalf("Gludio still owned by %#x", gludio.OwnerID())
	}
	if gludio.Treasury() != 0 || gludio.TaxRevenue() != 0 || gludio.SeedIncome() != 0 || gludio.CurrentTaxPercent() != 15 || gludio.NextTaxPercent() != 15 {
		t.Fatal("finances not reset to the defaults")
	}
	if got, want := store.take(), []string{finances, "owner 1=0"}; !slices.Equal(got, want) {
		t.Fatalf("writes = %q, want %q", got, want)
	}
}

// TestRemoveOwnerClearsAnUnknownOwner pins #5145: an owner id naming no
// clan is cleared, the finances reset and stored, with no clan returned.
func TestRemoveOwnerClearsAnUnknownOwner(t *testing.T) {
	m, store, gludio, _ := goneOwner(t)
	cl, ok := m.RemoveOwner(gludio)
	if !ok || cl != nil {
		t.Fatalf("RemoveOwner = %v, %v, want nil, true", cl, ok)
	}
	wantReleased(t, store, gludio, "finances 1=0/0/0/15/15")
	if _, ok := m.RemoveOwner(gludio); ok {
		t.Fatal("a free castle lost an owner")
	}
}

// TestReleaseOwnerTakesOnlyTheNamedOwner pins #5145: a destroyed clan's
// castle is released only while that clan still owns it. Its row is stored
// with no tax (RESET_CASTLE_TAX).
func TestReleaseOwnerTakesOnlyTheNamedOwner(t *testing.T) {
	m, store, gludio, gone := goneOwner(t)
	if m.ReleaseOwner(gludio, lords) || gludio.OwnerID() != gone {
		t.Fatal("another clan's id released Gludio")
	}
	if got := store.take(); len(got) != 0 {
		t.Fatalf("a refused release wrote %q", got)
	}
	if !m.ReleaseOwner(gludio, gone) {
		t.Fatal("the owner's id did not release Gludio")
	}
	wantReleased(t, store, gludio, "finances 1=0/0/0/0/0")
	if m.ReleaseOwner(gludio, gone) {
		t.Fatal("a free castle was released again")
	}
}
