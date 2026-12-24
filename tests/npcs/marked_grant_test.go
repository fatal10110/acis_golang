package npcs

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/lottery"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/itemcontainer"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/shared/model/item"
)

const (
	entryAdded    = uint16(itemcontainer.UpdateAdded)
	entryModified = uint16(itemcontainer.UpdateModified)
)

// TestLotteryTicketGrantInventoryUpdate pins what the client is told of a
// bought ticket: it is added with no attributes, then modified to carry the
// round in custom type 1 and the low numbers as its enchant level. Neither
// entry names the high numbers, while the stored row holds all three.
//
// Reference: Npc.java:1796-1799 adds the ticket, sets custom type 1, then
// the enchant level (the one setter that queues an InventoryUpdate), then
// custom type 2.
func TestLotteryTicketGrantInventoryUpdate(t *testing.T) {
	t.Parallel()
	endDate := gameservertest.BootTime().Add(48 * time.Hour).UnixMilli()
	w, _ := bootLottery(t, seedRounds(t,
		[]any{3, 0, 0, 60000, 60000, 0, 0, 0, endDate, 0},
	), 10000, nil)
	w.talkTo(t, w.seller)
	w.loto(t, 0)
	w.loto(t, 21)
	for _, n := range []int{1, 2, 3, 17, 20} {
		w.loto(t, n)
	}

	frames := w.loto(t, 22)
	w.srv.InventoryUpdates.Tick()
	frames = append(frames, drainFrames(t, w.c)...)

	held := w.heldTickets(t)
	if len(held) != 1 {
		t.Fatalf("tickets after buying = %v, want 1", held)
	}
	id := held[0][0]
	const low, high = 1 | 2 | 4, 1 | 8
	got := gameservertest.InventoryEntries(t, frames, lottery.TicketID)
	want := []gameservertest.InventoryEntry{
		{State: entryAdded, ObjectID: id},
		{State: entryModified, ObjectID: id, CustomType1: 3, Enchant: low},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("ticket InventoryUpdate entries = %+v, want %+v", got, want)
	}

	w.srv.FlushItems(t)
	stored, err := w.srv.Items.ListByOwner(context.Background(), w.player)
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(stored, func(row *item.Instance) bool { return row.ObjectID == id })
	if i < 0 {
		t.Fatalf("no stored row for ticket %d", id)
	}
	row := stored[i]
	if row.CustomType1 != 3 || row.EnchantLevel != low || row.CustomType2 != high {
		t.Fatalf("stored ticket = enchant %d, types %d and %d, want %d, 3 and %d", row.EnchantLevel, row.CustomType1, row.CustomType2, low, high)
	}
}

// TestMultisellEnchantedProductInventoryUpdate pins what the client is told
// of a product keeping its ingredient's enchant level and augmentation: it
// is added with neither, modified to carry the augmentation when the
// ingredient had one, then modified to carry the enchant level too.
//
// Reference: MultiSellChoose.java:303-314 adds the product, augments it
// (ItemInstance.java:615-629, which queues an InventoryUpdate), then sets
// its enchant level (ItemInstance.java:579-591, which queues another).
func TestMultisellEnchantedProductInventoryUpdate(t *testing.T) {
	t.Parallel()
	aug := item.Augmentation{Attributes: 0x12345, SkillID: 3203, SkillLevel: 2}
	for _, tc := range []struct {
		name string
		aug  *item.Augmentation
		want []gameservertest.InventoryEntry
	}{
		{name: "plain", want: []gameservertest.InventoryEntry{
			{State: entryAdded},
			{State: entryModified, Enchant: 3},
		}},
		{name: "augmented", aug: &aug, want: []gameservertest.InventoryEntry{
			{State: entryAdded},
			{State: entryModified, Augmentation: aug.Attributes},
			{State: entryModified, Augmentation: aug.Attributes, Enchant: 3},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := bootMultisell(t, msTalker(), [][2]int32{{msSwordID, 1}}, func(srv *gameservertest.Server, items map[int32]int32) {
				msSeedRow(t, srv, items[msSwordID], func(row *item.Instance) { row.EnchantLevel = 3 })
			})
			if tc.aug != nil {
				w.srv.PlayerInventory(t, w.player).ItemByObjectID(w.items[msSwordID]).SetAugmentation(tc.aug)
			}
			w.open(t, w.merchant, "Exc_Multisell 9003")

			frames := w.choose(t, "9003", 1, 1)
			w.srv.InventoryUpdates.Tick()
			frames = append(frames, drainFrames(t, w.c)...)

			blade := w.srv.PlayerInventory(t, w.player).ItemByTemplateID(msBladeID)
			if blade == nil {
				t.Fatal("no blade after the exchange")
			}
			for i := range tc.want {
				tc.want[i].ObjectID = blade.ObjectID
			}
			if got := gameservertest.InventoryEntries(t, frames, msBladeID); !slices.Equal(got, tc.want) {
				t.Fatalf("blade InventoryUpdate entries = %+v, want %+v", got, tc.want)
			}
		})
	}
}
