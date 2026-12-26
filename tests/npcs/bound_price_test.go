package npcs

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/itemcontainer"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	sharedxml "github.com/fatal10110/acis_golang/shared/data/xml"
	"github.com/fatal10110/acis_golang/shared/model/item"
	"github.com/fatal10110/acis_golang/shared/model/travel"
)

// The shipped quest items these scenarios pay with: item 6651 prices the
// noblesse teleports (teleports.xml) and item 7251 is an ingredient of
// multisell lists 6281 and 6282. Their owner may not destroy either.
const (
	gatePassID = 6651
	ramCoinID  = 7251
)

const entryRemoved = uint16(itemcontainer.UpdateRemoved)

// questStack is a stackable quest item, bound to its owner.
func questStack(id int32, name string) *item.Template {
	return &item.Template{
		ID: id, Name: name, Kind: item.KindEtcItem, Duration: -1, Stackable: true, Destroyable: true,
		EtcItem: &item.EtcItemDetail{Type: item.EtcItemQuest},
	}
}

// updateEntries ticks the inventory updates and returns the entries of
// templateID among them.
func (w *folkWorld) updateEntries(t *testing.T, templateID int32) []gameservertest.InventoryEntry {
	t.Helper()
	w.srv.InventoryUpdates.Tick()
	return gameservertest.InventoryEntries(t, drainFrames(t, w.c), templateID)
}

// TestTeleportTakesBoundPriceItem pays a trip with a quest item: it is
// taken and named like any other price, its row follows, and a second trip
// is refused for want of one.
func TestTeleportTakesBoundPriceItem(t *testing.T) {
	t.Parallel()
	catalog := item.NewTable(append(travelTemplates().All(), questStack(gatePassID, "Noblesse Gate Pass")))
	w, gk := bootTravelWorld(t, travel.TeleportTable{gatekeeperID: {
		{Location: tokenSpot, Description: "Dark Elf Village", Kind: travel.KindStandard, PriceID: gatePassID, PriceCount: 1},
	}}, nil, false, newTeleportClock(), map[int32]int32{gatePassID: 1}, gameservertest.WithItemTemplates(catalog))
	pass := w.srv.PlayerInventory(t, w.player).ItemByTemplateID(gatePassID).ObjectID
	w.openAnyNpcPage(t)

	frames := w.tripFrames(t, npcCommand(gk, "teleport 0"))
	assertFrames(t, "gate pass trip", frames, trip(sysMsg(serverpackets.SystemMessageS1Disappeared, itemNameParam(gatePassID)))...)
	assertLandedNear(t, landing(t, frames), tokenSpot)
	want := []gameservertest.InventoryEntry{{State: entryRemoved, ObjectID: pass}}
	if got := w.updateEntries(t, gatePassID); !slices.Equal(got, want) {
		t.Fatalf("gate pass InventoryUpdate entries = %+v, want %+v", got, want)
	}
	if got := w.savedCount(t, gatePassID); got != 0 {
		t.Fatalf("gate passes saved = %d, want 0", got)
	}
}

// TestMultisellTakesBoundIngredient exchanges quest items for potions: each
// exchange takes its units off the stack, named like any other ingredient,
// and the row follows; once too few are left the exchange is refused and
// takes none.
func TestMultisellTakesBoundIngredient(t *testing.T) {
	t.Parallel()
	catalog := item.NewTable(append(msCatalog().All(), questStack(ramCoinID, "Golden Ram Coin")))
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "9006.xml"), []byte(`<?xml version="1.0" encoding="utf-8"?>
<list><item><ingredient id="7251" count="2"/><production id="20" count="1"/></item></list>`), 0o600); err != nil {
		t.Fatal(err)
	}
	lists, err := sharedxml.LoadMultiSellLists(dir, catalog)
	if err != nil {
		t.Fatal(err)
	}
	w := bootMultisell(t, msTalker(), nil, func(srv *gameservertest.Server, items map[int32]int32) {
		items[ramCoinID] = srv.GiveItem(t, srv.SoleObjectID(t), ramCoinID, 5)
	}, gameservertest.WithItemTemplates(catalog), gameservertest.WithMultisells(lists))
	w.mustOpen(t, "9006")

	took := msg(serverpackets.SystemMessageS2S1Disappeared, ramCoinID, 2)
	earned := msg(serverpackets.SystemMessageEarnedItemS1, msPotionID)
	for _, left := range []int{3, 1} {
		assertMessages(t, w.choose(t, "9006", 1, 1), took, earned, traded)
		want := []gameservertest.InventoryEntry{{State: entryModified, ObjectID: w.items[ramCoinID]}}
		if got := w.updateEntries(t, ramCoinID); !slices.Equal(got, want) {
			t.Fatalf("coin InventoryUpdate entries = %+v, want %+v", got, want)
		}
		if got := w.savedCount(t, ramCoinID); got != left {
			t.Fatalf("coins saved = %d, want %d", got, left)
		}
	}
	assertMessages(t, w.choose(t, "9006", 1, 1), msg(serverpackets.SystemMessageNotEnoughItems))
	if coins, potions := w.savedCount(t, ramCoinID), w.savedCount(t, msPotionID); coins != 1 || potions != 2 {
		t.Fatalf("saved %d coins and %d potions, want 1 and 2", coins, potions)
	}
}
