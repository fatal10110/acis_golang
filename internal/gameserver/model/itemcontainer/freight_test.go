package itemcontainer

import (
	"slices"
	"testing"

	"github.com/fatal10110/acis_golang/shared/model/item"
)

func TestFreight_AddNew_TagsCurrentTown(t *testing.T) {
	f := newFreight(0x10000001, freightTestTemplates())

	untagged := f.AddNew(0, freightTestItemID, 1, 0x20000001)
	if untagged.LocationData != 0 {
		t.Errorf("AddNew() with no town LocationData = %d, want 0", untagged.LocationData)
	}

	tagged := f.AddNew(5, freightTestItemID, 1, 0x20000002)
	if tagged.LocationData != 5 {
		t.Errorf("AddNew() at town 5 LocationData = %d, want 5", tagged.LocationData)
	}
}

func TestFreight_AddNew_MergesOnlyVisibleStacks(t *testing.T) {
	f := newFreight(0x10000001, freightTestTemplates())

	townOne := f.AddNew(1, freightTestStackableID, 10, 0x20000001)
	townTwo := f.AddNew(2, freightTestStackableID, 5, 0x20000002)

	if townTwo == townOne {
		t.Fatalf("AddNew() merged a town-2 stack into a hidden town-1 stack")
	}
	if townOne.Count != 10 || townOne.LocationData != 1 {
		t.Errorf("town-1 stack = count %d location %d, want count 10 location 1", townOne.Count, townOne.LocationData)
	}
	if townTwo.Count != 5 || townTwo.LocationData != 2 {
		t.Errorf("town-2 stack = count %d location %d, want count 5 location 2", townTwo.Count, townTwo.LocationData)
	}

	merged := f.AddNew(2, freightTestStackableID, 3, 0x20000003)
	if merged != townTwo {
		t.Fatalf("AddNew() at the same town returned %+v, want the town-2 stack", merged)
	}
	if townTwo.Count != 8 || townTwo.LocationData != 2 {
		t.Errorf("merged town-2 stack = count %d location %d, want count 8 location 2", townTwo.Count, townTwo.LocationData)
	}
}

func TestFreight_AddNew_MergesUntaggedStackWithoutRetagging(t *testing.T) {
	f := newFreight(0x10000001, freightTestTemplates())

	untagged := f.AddNew(0, freightTestStackableID, 10, 0x20000001)
	merged := f.AddNew(2, freightTestStackableID, 5, 0x20000002)

	if merged != untagged {
		t.Fatalf("AddNew() should merge into a visible untagged stack")
	}
	if untagged.Count != 15 || untagged.LocationData != 0 {
		t.Errorf("untagged stack = count %d location %d, want count 15 location 0", untagged.Count, untagged.LocationData)
	}
}

func TestFreight_VisibleItems_FiltersByTown(t *testing.T) {
	f := newFreight(0x10000001, freightTestTemplates())

	townOne := f.AddNew(1, freightTestItemID, 1, 0x20000001)
	townTwo := f.AddNew(2, freightTestItemID, 1, 0x20000002)
	untagged := f.AddNew(0, freightTestItemID, 1, 0x20000003)

	// Underlying container always sees every item regardless of town.
	if f.Size() != 3 {
		t.Fatalf("Size() = %d, want 3 (unfiltered)", f.Size())
	}

	visible := f.VisibleItems(1)
	if len(visible) != 2 {
		t.Fatalf("VisibleItems() at town 1 = %d items, want 2 (town-1 item + untagged item)", len(visible))
	}
	var sawTownOne, sawUntagged bool
	for _, inst := range visible {
		switch inst.ObjectID {
		case townOne.ObjectID:
			sawTownOne = true
		case untagged.ObjectID:
			sawUntagged = true
		case townTwo.ObjectID:
			t.Errorf("VisibleItems() at town 1 must not include the town-2 item")
		}
	}
	if !sawTownOne || !sawUntagged {
		t.Errorf("VisibleItems() at town 1 missing expected items: sawTownOne=%v sawUntagged=%v", sawTownOne, sawUntagged)
	}
	if f.VisibleSize(1) != 2 {
		t.Errorf("VisibleSize() = %d, want 2", f.VisibleSize(1))
	}

	if got := f.VisibleSize(0); got != 3 {
		t.Errorf("VisibleSize() at town 0 (none selected) = %d, want 3 (everything visible)", got)
	}
}

func TestFreight_VisibleItems_ZeroTownReturnsOnlyUntagged(t *testing.T) {
	f := newFreight(0x10000001, freightTestTemplates())

	tagged := f.AddNew(1, freightTestItemID, 1, 0x20000001)
	untagged := f.AddNew(0, freightTestStackableID, 1, 0x20000002)

	visible := f.VisibleItems(0)
	if len(visible) != 1 {
		t.Fatalf("VisibleItems() at town 0 = %d items, want 1 (untagged only)", len(visible))
	}
	if visible[0] != untagged {
		t.Fatalf("VisibleItems() at town 0 returned object %d, want untagged %d", visible[0].ObjectID, untagged.ObjectID)
	}
	if got := f.VisibleSize(0); got != 2 {
		t.Errorf("VisibleSize() at town 0 = %d, want 2 (zero-location wildcard)", got)
	}
	if got := f.ItemByTemplateID(0, freightTestItemID); got != tagged {
		t.Errorf("ItemByTemplateID(town-tagged) at town 0 = %v, want tagged item (zero-location wildcard)", got)
	}
	if got := f.ItemByTemplateID(0, freightTestStackableID); got != untagged {
		t.Errorf("ItemByTemplateID(untagged) at town 0 = %v, want untagged item", got)
	}
}

// TestFreight_VisibleItems_HashSetOrder pins the withdrawal list's order:
// that of a 16-bucket hash table filled in container order (newest entry
// first, then descending object id), each item filed under 31 plus its
// object id folded with its high half. 0x20000001 and 0x20000011 share
// bucket 0 and keep their container order there; 0x20000002 and 0x20000003
// fall in buckets 1 and 2.
func TestFreight_VisibleItems_HashSetOrder(t *testing.T) {
	f := newFreight(0x10000001, freightTestTemplates())

	for _, objectID := range []int32{0x20000003, 0x20000001, 0x20000011, 0x20000002} {
		f.AddNew(1, freightTestItemID, 1, objectID)
	}
	// Pin the entry times rather than relying on four AddNew calls landing in
	// the same millisecond: 0x20000011 is the newest, the other three tie and
	// fall through to descending object id.
	for _, inst := range f.VisibleItems(1) {
		if inst.ObjectID == 0x20000011 {
			inst.SetTime(2000)
		} else {
			inst.SetTime(1000)
		}
	}

	visible := f.VisibleItems(1)
	got := make([]int32, len(visible))
	for i, inst := range visible {
		got[i] = inst.ObjectID
	}
	want := []int32{0x20000011, 0x20000001, 0x20000002, 0x20000003}
	if !slices.Equal(got, want) {
		t.Fatalf("VisibleItems() object ids = %v, want %v", got, want)
	}
}

// TestFreight_Add_MergesNewestVisibleStackAndAgreesWithLookup pins the one
// answer the freight container gives to "which stack of this template?".
//
// Two visible stacks of a template only coexist across town tags, which is
// what this fixture builds. The reference resolves the deposit's merge target
// through getItemByItemId, and PcFreight overrides exactly that method to
// walk _items in container order and return the first visible one
// (PcFreight.java:69-78) — so the newest visible stack grows, and the same
// method answers a plain lookup. Asserting both here is the point: a merge
// target and a lookup that disagreed would hand a future freight handler one
// stack from Add and a different one from ItemByTemplateID.
func TestFreight_Add_MergesNewestVisibleStackAndAgreesWithLookup(t *testing.T) {
	f := newFreight(0x10000001, freightTestTemplates())

	older := f.AddNew(1, freightTestStackableID, 10, 0x20000001)
	newer := f.AddNew(2, freightTestStackableID, 5, 0x20000002)

	// Pin the entry times instead of relying on the two AddNew calls landing
	// in different milliseconds. The newer stack also carries the higher
	// object id, so the times are what decide it: swapping them would flip
	// the expected target.
	older.SetTime(1000)
	newer.SetTime(2000)

	if got := f.ItemByTemplateID(0, freightTestStackableID); got != newer {
		t.Fatalf("ItemByTemplateID() = object %d, want the newest visible stack %d", got.ObjectID, newer.ObjectID)
	}

	merged := f.AddNew(0, freightTestStackableID, 3, 0x20000003)
	if merged != newer {
		t.Fatalf("AddNew() with multiple visible stacks merged into object %d, want the newest visible stack %d — the same one the lookup names", merged.ObjectID, newer.ObjectID)
	}
	if newer.Count != 8 || older.Count != 10 {
		t.Errorf("stack counts after merge = newer %d older %d, want newer 8 older 10", newer.Count, older.Count)
	}
}

func TestFreight_ItemByTemplateID(t *testing.T) {
	f := newFreight(0x10000001, freightTestTemplates())

	f.AddNew(1, freightTestItemID, 1, 0x20000001)

	if got := f.ItemByTemplateID(2, freightTestItemID); got != nil {
		t.Errorf("ItemByTemplateID() = %v, want nil (item belongs to a different town)", got)
	}

	if got := f.ItemByTemplateID(1, freightTestItemID); got == nil {
		t.Errorf("ItemByTemplateID() = nil, want the town-1 item")
	}
}

func TestFreight_ValidateCapacity_ScopedToVisibleItems(t *testing.T) {
	f := NewFreightWithPersister(0x10000001, freightTestTemplates(), nil, func() int { return 1 })

	f.AddNew(1, freightTestItemID, 1, 0x20000001)

	// The visible (town-2) portion is empty, so there's room even though
	// the container holds an item overall.
	if !f.ValidateCapacity(2, 1) {
		t.Errorf("ValidateCapacity(1) should pass: the town-1 item doesn't count against town-2's visible capacity")
	}

	f.AddNew(2, freightTestItemID, 1, 0x20000002)
	if f.ValidateCapacity(2, 1) {
		t.Errorf("ValidateCapacity(1) should fail once the visible (town-2) portion is at the limit")
	}
	if !f.ValidateCapacity(2, 0) {
		t.Errorf("ValidateCapacity(0) should always be true regardless of the limit")
	}
}

// newFreight returns an empty freight container for ownerID.
func newFreight(ownerID int32, templates *item.Table) *Freight {
	return NewFreightWithPersister(ownerID, templates, nil, nil)
}
