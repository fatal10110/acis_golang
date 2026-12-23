package quest

import (
	"slices"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/itemcontainer"
	"github.com/fatal10110/acis_golang/internal/gameserver/script"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
)

// Reference: Quest.java:1042-1056 adds the items, then sets the enchant level
// on the instance added last (ItemInstance.java:579-591, which queues an
// InventoryUpdate).

// TestScriptEnchantedGrantInventoryUpdate pins what the client is told of the
// enchanted flute Mimyu hands back: added with no enchant level, then
// modified to carry it.
func TestScriptEnchantedGrantInventoryUpdate(t *testing.T) {
	t.Parallel()
	w, _ := q421FluteWorld(t, q421FluteOfStar, map[int32]int{q421FluteOfStar: 61})
	w.talk(t, "mimyu")
	w.srv.InventoryUpdates.Tick()
	frames := w.srv.ReadQueued(t, w.srv.Client)

	flute := w.srv.PlayerInventory(t, w.player).ItemByTemplateID(q421StrongStar)
	if flute == nil {
		t.Fatal("no stronger flute held")
	}
	want := []gameservertest.InventoryEntry{
		{State: uint16(itemcontainer.UpdateAdded), ObjectID: flute.ObjectID},
		{State: uint16(itemcontainer.UpdateModified), ObjectID: flute.ObjectID, Enchant: 61},
	}
	if got := gameservertest.InventoryEntries(t, frames, q421StrongStar); !slices.Equal(got, want) {
		t.Fatalf("flute InventoryUpdate entries = %+v, want %+v", got, want)
	}
}

// TestScriptEnchantedGrantEnchantsTheLastInstance pins an enchanted grant of
// several instances: each is added with no enchant level, and only the last
// is then modified to carry it.
func TestScriptEnchantedGrantEnchantsTheLastInstance(t *testing.T) {
	t.Parallel()
	const flute = 4422
	w, _ := q421FluteWorld(t, 0, nil)
	w.srv.InventoryUpdates.Tick()
	w.srv.ReadQueued(t, w.srv.Client)

	var ids []int32
	w.srv.RunQuest(t, w.player, q421Name, func(_ *script.Quests, c *player.Character, _ *script.Script) {
		c.GiveScriptItems(flute, 3, 4, true, func() (int32, error) {
			ids = append(ids, w.srv.NewObjectID())
			return ids[len(ids)-1], nil
		})
	})
	w.srv.InventoryUpdates.Tick()
	frames := w.srv.ReadQueued(t, w.srv.Client)

	if len(ids) != 3 {
		t.Fatalf("took %d object ids, want 3", len(ids))
	}
	added := uint16(itemcontainer.UpdateAdded)
	want := []gameservertest.InventoryEntry{
		{State: added, ObjectID: ids[0]},
		{State: added, ObjectID: ids[1]},
		{State: added, ObjectID: ids[2]},
		{State: uint16(itemcontainer.UpdateModified), ObjectID: ids[2], Enchant: 4},
	}
	if got := gameservertest.InventoryEntries(t, frames, flute); !slices.Equal(got, want) {
		t.Fatalf("flute InventoryUpdate entries = %+v, want %+v", got, want)
	}
}
