package itemcontainer

import (
	"testing"

	"github.com/fatal10110/acis_golang/shared/model/item"
)

// TestInventoryAddMarkedWritesTheItemComplete proves a marked item is never
// half built where persistence can read it: adding it schedules one write,
// whose snapshot already carries every mark.
func TestInventoryAddMarkedWritesTheItemComplete(t *testing.T) {
	rec := &recordingPersister{}
	inv := NewPlayerInventory(0x10000001, testTemplates())
	inv.container.persist = rec

	aug := item.Augmentation{Attributes: 0x12345, SkillID: 3203, SkillLevel: 2}
	marks := Marks{Enchant: 5, CustomType1: 3, CustomType2: 100, Augmentation: &aug}
	inst, err := inv.AddMarked(daggerTemplateID, marks, func() (int32, error) { return 0x20000001, nil })
	if err != nil || inst == nil {
		t.Fatalf("AddMarked() = %v, %v, want an item", inst, err)
	}

	if len(rec.states) != 1 {
		t.Fatalf("AddMarked scheduled %d writes, want 1", len(rec.states))
	}
	st := rec.states[0]
	if st.EnchantLevel != 5 || st.CustomType1 != 3 || st.CustomType2 != 100 {
		t.Errorf("written enchant %d, types %d and %d, want 5, 3 and 100", st.EnchantLevel, st.CustomType1, st.CustomType2)
	}
	// The item holds its own copy, so a later change to the caller's value
	// does not reach it.
	written := aug
	aug.Attributes = 0
	if got := inst.Snapshot().Augmentation; got == nil || *got != written {
		t.Errorf("augmentation = %v, want %v", got, written)
	}
	if st.Augmentation == nil || *st.Augmentation != written {
		t.Errorf("written augmentation = %v, want %v", st.Augmentation, written)
	}
}
