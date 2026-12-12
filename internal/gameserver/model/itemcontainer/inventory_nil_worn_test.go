package itemcontainer_test

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/itemcontainer"
	"github.com/fatal10110/acis_golang/shared/model/armorset"
)

// A nil inventory is not a nil Doll to the armor set checks: it wears nothing.
func TestNilInventoryWearsNoArmorSet(t *testing.T) {
	t.Parallel()

	var inv *itemcontainer.Inventory
	table := armorset.NewTable([]armorset.Set{{Name: "set", Chest: 1}})

	if set, ok := table.Worn(inv); ok {
		t.Fatalf("Worn(nil inventory) = %q, want no set", set.Name)
	}
}
