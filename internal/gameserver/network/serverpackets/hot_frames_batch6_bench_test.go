package serverpackets

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/itemcontainer"
	"github.com/fatal10110/acis_golang/internal/gameserver/privatestore"
	"github.com/fatal10110/acis_golang/shared/model/buylist"
	"github.com/fatal10110/acis_golang/shared/model/item"
	"github.com/fatal10110/acis_golang/shared/model/multisell"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// The item-list benchmarks use an inventory of 80 items, a warehouse of 100
// and a full multisell page.

const benchTemplateID = 2369

var (
	benchTemplates = item.NewTable([]*item.Template{
		{ID: benchTemplateID, Kind: item.KindWeapon, Weapon: &item.WeaponDetail{}, Slot: item.SlotRHand, ReferencePrice: 1000},
	})
	benchInventory = benchItems(80)
	benchStored    = benchItems(100)
)

func benchItems(n int) []*item.Instance {
	out := make([]*item.Instance, n)
	for i := range out {
		out[i] = &item.Instance{ObjectID: int32(268435456 + i), TemplateID: benchTemplateID, Count: 1, Location: item.LocationInventory, ManaLeft: -1}
	}
	return out
}

func benchFrame(b *testing.B, build func() (wire.Frame, error)) {
	b.ReportAllocs()
	for b.Loop() {
		frame, err := build()
		if err != nil {
			b.Fatal(err)
		}
		frame.Release()
	}
}

func BenchmarkFrameItemList(b *testing.B) {
	benchFrame(b, func() (wire.Frame, error) { return FrameItemList(benchInventory, benchTemplates, true) })
}

func BenchmarkFrameGMViewItemList(b *testing.B) {
	benchFrame(b, func() (wire.Frame, error) { return FrameGMViewItemList("Owner", 80, benchInventory, benchTemplates) })
}

func BenchmarkFrameInventoryUpdate(b *testing.B) {
	updates := make([]itemcontainer.Update, 20)
	for i := range updates {
		updates[i] = itemcontainer.NewUpdate(benchInventory[i].Snapshot(), itemcontainer.UpdateModified)
	}
	benchFrame(b, func() (wire.Frame, error) { return FrameInventoryUpdate(updates, benchTemplates) })
}

func BenchmarkFrameWarehouseWithdrawList(b *testing.B) {
	benchFrame(b, func() (wire.Frame, error) {
		return FrameWarehouseWithdrawList(WarehousePrivate, 5000, benchStored, benchTemplates)
	})
}

func BenchmarkFramePackageSendableList(b *testing.B) {
	benchFrame(b, func() (wire.Frame, error) {
		return FramePackageSendableList(1, 5000, benchInventory, benchTemplates)
	})
}

func BenchmarkFrameBuyList(b *testing.B) {
	products := make([]buylist.Product, 40)
	for i := range products {
		products[i] = buylist.NewProduct(1, benchTemplateID, 100, -1, -1)
	}
	list := buylist.List{ID: 1, Products: products}
	stock := func(buylist.Product) int { return 0 }
	benchFrame(b, func() (wire.Frame, error) { return FrameBuyList(list, stock, 5000, 0.1, 1, benchTemplates) })
}

func BenchmarkFrameSellList(b *testing.B) {
	benchFrame(b, func() (wire.Frame, error) { return FrameSellList(5000, benchInventory, benchTemplates) })
}

func BenchmarkFrameTradeStart(b *testing.B) {
	benchFrame(b, func() (wire.Frame, error) { return FrameTradeStart(1, benchInventory, benchTemplates) })
}

func BenchmarkFrameTradeItemUpdate(b *testing.B) {
	entries := make([]TradeItemUpdateEntry, 8)
	for i := range entries {
		entries[i] = TradeItemUpdateEntry{Item: TradeItemSnapshot{ObjectID: int32(i + 1), TemplateID: benchTemplateID, Count: 1}, AvailableCount: 1}
	}
	benchFrame(b, func() (wire.Frame, error) { return FrameTradeItemUpdate(entries, benchTemplates) })
}

func BenchmarkFramePrivateStoreListSell(b *testing.B) {
	listed := make([]privatestore.SellItem, 20)
	for i := range listed {
		listed[i] = privatestore.SellItem{ObjectID: int32(i + 1), TemplateID: benchTemplateID, Count: 1, Price: 100}
	}
	benchFrame(b, func() (wire.Frame, error) {
		return FramePrivateStoreListSell(1, false, 5000, listed, benchTemplates)
	})
}

func BenchmarkFrameMultiSellList(b *testing.B) {
	entries := make([]multisell.Entry, multisell.PageSize)
	for i := range entries {
		entries[i] = multisell.NewEntry(
			[]multisell.Ingredient{multisell.NewIngredient(benchTemplateID, 2, false, false, benchTemplates), multisell.NewIngredient(57, 100, false, false, benchTemplates)},
			[]multisell.Ingredient{multisell.NewIngredient(benchTemplateID, 1, false, false, benchTemplates)},
		)
	}
	list := &multisell.List{ID: 1, Entries: entries}
	benchFrame(b, func() (wire.Frame, error) { return FrameMultiSellList(list, 0), nil })
}
