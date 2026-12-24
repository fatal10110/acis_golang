package inventory

import (
	"errors"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/itemcontainer"
	"github.com/fatal10110/acis_golang/shared/model/item"
)

// TestTakeIgnoresTheDestroyRequestRules pins the difference between the two
// ways items leave: a rule takes an item its owner may not destroy, whole or
// in part, while the owner's own request is refused.
func TestTakeIgnoresTheDestroyRequestRules(t *testing.T) {
	const questID = 40
	templates := item.NewTable([]*item.Template{
		{ID: questID, Kind: item.KindEtcItem, Stackable: true, Duration: -1, EtcItem: &item.EtcItemDetail{Type: item.EtcItemQuest}},
	})
	inv := itemcontainer.NewPlayerInventory(1, templates)
	stack := inv.AddNew(questID, 5, 500)
	svc := NewService(nil)

	if _, failure := svc.DestroyItemResult(inv, stack.ObjectID, 2); failure != DestroyNotDestroyable {
		t.Fatalf("DestroyItemResult = %v, want DestroyNotDestroyable", failure)
	}
	if res, ok := svc.Take(inv, stack, 6); ok || res.Item != nil || stack.CountValue() != 5 {
		t.Fatalf("Take of too many = %+v, %v leaving %d, want refused with 5 left", res, ok, stack.CountValue())
	}
	if res, ok := svc.TakeByTemplateID(inv, questID, 2); !ok || res.Item != stack || stack.CountValue() != 3 {
		t.Fatalf("TakeByTemplateID = %+v, %v leaving %d, want the stack with 3 left", res, ok, stack.CountValue())
	}
	if res, ok := svc.Take(inv, stack, 3); !ok || res.Item != stack || res.EquipmentChanged || len(res.Persist) != 0 {
		t.Fatalf("Take of the rest = %+v, %v, want the stack with no equipment change or explicit write", res, ok)
	}
	if inv.ItemByObjectID(stack.ObjectID) != nil {
		t.Fatal("stack still held after all of it was taken")
	}
	if _, ok := svc.Take(inv, stack, 1); ok {
		t.Fatal("Take of an item no longer held succeeded")
	}
	if _, ok := svc.TakeByTemplateID(inv, questID, 1); ok {
		t.Fatal("TakeByTemplateID of an item not held succeeded")
	}
}

// TestTakeReportsWornItem pins the change set of taking a worn item.
func TestTakeReportsWornItem(t *testing.T) {
	templates := testTemplates()
	inv := itemcontainer.NewPlayerInventory(1, templates)
	sword := inv.AddNew(30, 1, 500)
	tmpl, _ := templates.Get(30)
	inv.EquipItem(sword, tmpl)

	res, ok := NewService(nil).Take(inv, sword, 1)
	if !ok || !res.EquipmentChanged || len(res.Changed) != 1 || res.Changed[0] != sword {
		t.Fatalf("Take of a worn sword = %+v, %v, want it reported as changed", res, ok)
	}
	if inv.ItemAt(itemcontainer.RHand) != nil {
		t.Fatal("sword still worn after it was taken")
	}
}

// TestPayAndGive pins what each reports, and that an id is asked only for a
// new instance.
func TestPayAndGive(t *testing.T) {
	inv := itemcontainer.NewPlayerInventory(1, testTemplates())
	svc := NewService(nil)
	ids := &testIDs{next: 900}

	first, err := svc.Give(inv, item.AdenaID, 100, ids.NextID)
	if err != nil || first.Item == nil {
		t.Fatalf("Give = %+v, %v", first, err)
	}
	if joined, err := svc.Give(inv, item.AdenaID, 50, ids.NextID); err != nil || joined.Item != first.Item || ids.next != 901 {
		t.Fatalf("Give onto the stack = %+v, %v with last id %d, want the held stack and id 901", joined, err, ids.next)
	}
	dry := errors.New("no ids")
	if res, err := svc.Give(inv, 20, 1, func() (int32, error) { return 0, dry }); !errors.Is(err, dry) || res.Item != nil {
		t.Fatalf("Give without an id = %+v, %v, want the id error", res, err)
	}

	if res, ok := svc.Pay(inv, 151); ok || res.Item != nil {
		t.Fatalf("Pay above the balance = %+v, %v, want refused", res, ok)
	}
	if res, ok := svc.Pay(inv, 0); !ok || res.Item != nil {
		t.Fatalf("Pay of nothing = %+v, %v, want accepted with no item", res, ok)
	}
	if res, ok := svc.Pay(inv, 150); !ok || res.Item != first.Item || inv.Adena() != 0 {
		t.Fatalf("Pay = %+v, %v leaving %d, want the stack spent", res, ok, inv.Adena())
	}
}
