package itemcontainer

import "testing"

// TestInventoryAddMarkedWritesTheItemComplete proves a marked item is never
// half built where persistence can read it: adding it schedules one write,
// whose snapshot already carries every mark.
func TestInventoryAddMarkedWritesTheItemComplete(t *testing.T) {
	rec := &recordingPersister{}
	inv := NewPlayerInventory(0x10000001, testTemplates())
	inv.persist = rec

	marks := Marks{Enchant: 5, CustomType1: 3, CustomType2: 100}
	inst, err := inv.AddMarked(daggerTemplateID, marks, func() (int32, error) { return 0x20000001, nil })
	if err != nil || inst == nil {
		t.Fatalf("AddMarked() = %v, %v, want an item", inst, err)
	}

	if len(rec.states) != 1 {
		t.Fatalf("AddMarked scheduled %d writes, want 1", len(rec.states))
	}
	st := rec.states[0]
	if got := (Marks{Enchant: st.EnchantLevel, CustomType1: st.CustomType1, CustomType2: st.CustomType2}); got != marks {
		t.Errorf("written marks = %+v, want %+v", got, marks)
	}
}
