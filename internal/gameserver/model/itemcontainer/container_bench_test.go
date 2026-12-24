package itemcontainer

import (
	"testing"

	"github.com/fatal10110/acis_golang/shared/model/item"
)

// ---- from container_bench_test.go ----
func newFullFreight(size int) *Freight {
	f := NewFreightWithPersister(0x10000001, testTemplates(), nil, func() int { return 256 })
	for i := 0; i < size; i++ {
		inst := addFreight(f, 1, daggerTemplateID, 1, int32(0x20000000+i))
		if i%2 == 0 {
			inst.LocationData = 2
		}
	}
	return f
}

func newWeightedInventory(size int) *Inventory {
	templates := item.NewTable([]*item.Template{
		{ID: daggerTemplateID, Kind: item.KindWeapon, Slot: item.SlotRHand, Weight: 3, Weapon: &item.WeaponDetail{}},
	})
	inv := NewPlayerInventory(0x10000001, templates)
	for i := 0; i < size; i++ {
		inv.AddNew(daggerTemplateID, 1, int32(0x20000000+i))
	}
	return inv
}

// TestTownFreight_ItemsAllocationsDoNotScaleWithSize guards what the
// allocation budget is actually for: TownFreight.Items must not allocate per item.
// It allocates twice — the result slice, and the ordering-key slice
// sortContainerOrder copies entry times into so the comparison never reads
// live state — and both are one allocation each however many items are held.
// Comparing two sizes pins that, where a bare count would quietly admit a
// per-item allocation the next time the budget is raised.
func TestTownFreight_ItemsAllocationsDoNotScaleWithSize(t *testing.T) {
	measure := func(size int) float64 {
		f := newFullFreight(size)
		return testing.AllocsPerRun(100, func() {
			_ = f.At(1).Items()
		})
	}

	small, large := measure(8), measure(64)
	if small != large {
		t.Fatalf("Items() allocs/run = %.0f at 8 items, %.0f at 64; allocations must not scale with size", small, large)
	}
	if large > 2 {
		t.Fatalf("Items() allocs/run = %.0f, want at most the result slice plus the ordering-key slice", large)
	}
}

func TestInventory_UpdateWeightDoesNotAllocateForIteration(t *testing.T) {
	inv := newWeightedInventory(64)

	allocs := testing.AllocsPerRun(100, func() {
		_ = inv.UpdateWeight()
	})
	if allocs != 0 {
		t.Fatalf("UpdateWeight() allocs/run = %.0f, want 0", allocs)
	}
}

func BenchmarkFreightValidateCapacity(b *testing.B) {
	f := newFullFreight(128)

	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = f.At(1).ValidateCapacity(1)
	}
}

func BenchmarkInventoryUpdateWeight(b *testing.B) {
	inv := newWeightedInventory(128)

	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = inv.UpdateWeight()
	}
}
