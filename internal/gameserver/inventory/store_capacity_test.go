package inventory

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/admin"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/itemcontainer"
	"github.com/fatal10110/acis_golang/shared/model/item"
)

// TestDepositCannotOverfillAStore pins that a warehouse's own limit, as it is
// when the deposit is judged, bounds what any caller moves into it.
func TestDepositCannotOverfillAStore(t *testing.T) {
	templates := item.NewTable([]*item.Template{
		{ID: 30, Kind: item.KindWeapon, Slot: item.SlotRHand, Depositable: true, Tradable: true, Duration: -1, Weapon: &item.WeaponDetail{Type: item.WeaponSword}},
	})
	inv := itemcontainer.NewPlayerInventory(1, templates)
	inst := inv.AddNew(30, 1, 500)
	limit := 0
	store := itemcontainer.NewContainerWithPersister(1, item.LocationWarehouse, templates, nil, func() int { return limit })
	svc := NewService(&testIDs{next: 900})
	deposit := func() StoreOutcome {
		t.Helper()
		_, outcome, err := svc.Deposit(inv, store, []Move{{ObjectID: inst.ObjectID, Count: 1}}, Holder{}, true, 0, admin.AccessLevel{})
		if err != nil {
			t.Fatalf("Deposit: %v", err)
		}
		return outcome
	}

	if got := deposit(); got != StoreOverCapacity || store.Size() != 0 {
		t.Fatalf("deposit into a full store = %v with %d held, want StoreOverCapacity and 0", got, store.Size())
	}
	limit = 1
	if got := deposit(); got != StoreDone || store.Size() != 1 {
		t.Fatalf("deposit once a slot opened = %v with %d held, want StoreDone and 1", got, store.Size())
	}
}
