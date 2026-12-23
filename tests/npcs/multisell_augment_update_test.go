package npcs

import (
	"slices"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/itemcontainer"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/shared/model/item"
)

// Reference: MultiSellChoose.java:307-313 adds each product of a list
// maintaining enchantment, then gives it the taken item's augmentation
// through ItemInstance.setAugmentation (ItemInstance.java:615-629), which
// queues the product MODIFIED with the augmentation in its ItemInfo copy,
// and only then sets the enchant level, which queues nothing when the level
// does not change.

// TestMultisellKeptAugmentationReachesInventoryUpdate exchanges an
// unenchanted augmented sword on a list maintaining enchantment. The product
// is added unaugmented, so the InventoryUpdate lists it added without the
// augmentation and then modified with it.
func TestMultisellKeptAugmentationReachesInventoryUpdate(t *testing.T) {
	t.Parallel()
	w := bootMultisell(t, msTalker(), [][2]int32{{msSwordID, 1}}, nil)
	aug := item.Augmentation{Attributes: 0x12345, SkillID: 3203, SkillLevel: 2}
	w.srv.PlayerInventory(t, w.player).ItemByObjectID(w.items[msSwordID]).SetAugmentation(&aug)
	w.open(t, w.merchant, "Exc_Multisell 9003")

	w.choose(t, "9003", 1, 1)
	w.srv.InventoryUpdates.Tick()
	blade := w.srv.PlayerInventory(t, w.player).ItemByTemplateID(msBladeID)
	if blade == nil {
		t.Fatal("no blade after the exchange")
	}
	got := gameservertest.InventoryEntries(t, drainFrames(t, w.c), msBladeID)
	want := []gameservertest.InventoryEntry{
		{State: uint16(itemcontainer.UpdateAdded), ObjectID: blade.ObjectID},
		{State: uint16(itemcontainer.UpdateModified), ObjectID: blade.ObjectID, Augmentation: aug.Attributes},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("blade InventoryUpdate entries = %+v, want %+v", got, want)
	}
}
