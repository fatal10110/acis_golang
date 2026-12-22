package npcs

import (
	"context"
	"errors"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/shared/commons/textfmt"
	sharedxml "github.com/fatal10110/acis_golang/shared/data/xml"
	"github.com/fatal10110/acis_golang/shared/model/item"
	"github.com/fatal10110/acis_golang/shared/network/clientpackets"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// These scenarios pin the Go-only refusal of a transfer that would push a
// stack past the 32-bit item count, where the reference clamps the stack and
// destroys the rest: nothing moves and nothing is paid. Rows landing on one
// stack are summed, so two that each fit are refused together, and a
// transfer filling the stack exactly to the limit goes through.

// moveStored moves the seeded inventory row objectID of ownerID to loc,
// before its owner enters the world.
func moveStored(t *testing.T, srv *gameservertest.Server, ownerID, objectID int32, loc item.Location) {
	t.Helper()
	rows, err := srv.Items.ListByOwner(context.Background(), ownerID)
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		if row.ObjectID == objectID {
			row.Location = loc
			if err := srv.Items.Update(context.Background(), row); err != nil {
				t.Fatal(err)
			}
			return
		}
	}
	t.Fatalf("no item row %d", objectID)
}

// bootStoredKeeper is bootKeeper with the {template, count} stacks of stored
// already in the private warehouse, returned by template id.
func bootStoredKeeper(t *testing.T, adena int32, carried, stored [][2]int32) (*whWorld, map[int32]int32) {
	t.Helper()
	srv := gameservertest.Boot(t,
		gameservertest.WithCharacter("Keeper", playerLevel, 0),
		gameservertest.WithWantChars(1),
		gameservertest.WithHTMLPages(warehousePages()),
		noBypassReuse,
	)
	w := &whWorld{folkWorld: &folkWorld{srv: srv, c: srv.Client, player: srv.SoleObjectID(t)}, items: map[int32]int32{}}
	kept := map[int32]int32{}
	// Warehouse rows first, each moved out of the inventory before a carried
	// stack of the same item is seeded.
	for _, s := range stored {
		kept[s[0]] = srv.GiveItem(t, w.player, s[0], s[1])
		moveStored(t, srv, w.player, kept[s[0]], item.LocationWarehouse)
	}
	w.items[item.AdenaID] = srv.GiveItem(t, w.player, item.AdenaID, adena)
	for _, s := range carried {
		w.items[s[0]] = srv.GiveItem(t, w.player, s[0], s[1])
	}
	w.enter(t)
	return w, kept
}

// requireStacks asserts the persisted units of templateID ownerID holds in
// its inventory and at loc.
func requireStacks(t *testing.T, srv *gameservertest.Server, ownerID, templateID int32, loc item.Location, carried, stored int) {
	t.Helper()
	rows := saved(t, srv, ownerID)
	if got := rowsAt(rows, item.LocationInventory)[templateID]; got != carried {
		t.Fatalf("saved inventory item %d = %d, want %d", templateID, got, carried)
	}
	if got := rowsAt(rows, loc)[templateID]; got != stored {
		t.Fatalf("saved %v item %d = %d, want %d", loc, templateID, got, stored)
	}
}

// requireUnanswered asserts a refused request sent nothing.
func requireUnanswered(t *testing.T, w *whWorld, what string, request []byte) {
	t.Helper()
	w.c.Send(request)
	if frames := drainFrames(t, w.c); len(frames) != 0 {
		t.Fatalf("%s answered %x, want nothing", what, opcodes(frames))
	}
}

func TestWarehouseDepositRefusedPastStackLimit(t *testing.T) {
	t.Parallel()
	const stored = math.MaxInt32 - 50
	for _, tc := range []struct {
		name       string
		templateID int32
	}{
		{"adena", item.AdenaID},
		{"potion", potionID},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Adena is carried either way; the potion case also carries
			// potions.
			var carried [][2]int32
			adena, held := int32(1000), 1000
			if tc.templateID != item.AdenaID {
				carried, held = [][2]int32{{tc.templateID, 100}}, 100
			}
			w, _ := bootStoredKeeper(t, adena, carried, [][2]int32{{tc.templateID, stored}})
			w.command(t, "DepositP")
			objectID := w.items[tc.templateID]

			requireUnanswered(t, w, "deposit past the limit",
				encodeDeposit(whRow{objectID, 30}, whRow{objectID, 30}))
			if got, a := w.held(t, objectID), w.adena(t); got != held || a != int(adena) {
				t.Fatalf("after the refusal: stack %d adena %d, want %d and %d", got, a, held, adena)
			}
			requireStacks(t, w.srv, w.player, tc.templateID, item.LocationWarehouse, held, stored)

			w.command(t, "DepositP")
			w.c.Send(encodeDeposit(whRow{objectID, 25}, whRow{objectID, 25}))
			drainFrames(t, w.c)
			paid := 2 * depositFee
			if tc.templateID == item.AdenaID {
				paid += 50
			}
			if a := w.adena(t); a != int(adena)-paid {
				t.Fatalf("adena after filling the stack = %d, want %d", a, int(adena)-paid)
			}
			left := held - 50
			if tc.templateID == item.AdenaID {
				left = int(adena) - paid
			}
			requireStacks(t, w.srv, w.player, tc.templateID, item.LocationWarehouse, left, math.MaxInt32)
		})
	}
}

func TestWarehouseWithdrawRefusedPastStackLimit(t *testing.T) {
	t.Parallel()
	const held = math.MaxInt32 - 50
	for _, tc := range []struct {
		name       string
		templateID int32
	}{
		{"adena", item.AdenaID},
		{"potion", potionID},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var carried [][2]int32
			adena := int32(held)
			if tc.templateID != item.AdenaID {
				carried, adena = [][2]int32{{tc.templateID, held}}, 1000
			}
			w, kept := bootStoredKeeper(t, adena, carried, [][2]int32{{tc.templateID, 100}})
			w.command(t, "WithdrawP")
			objectID := kept[tc.templateID]

			requireUnanswered(t, w, "withdrawal past the limit",
				encodeWithdraw(whRow{objectID, 30}, whRow{objectID, 30}))
			if got := w.held(t, w.items[tc.templateID]); got != held {
				t.Fatalf("stack after the refusal = %d, want %d", got, held)
			}
			requireStacks(t, w.srv, w.player, tc.templateID, item.LocationWarehouse, held, 100)

			w.command(t, "WithdrawP")
			w.c.Send(encodeWithdraw(whRow{objectID, 25}, whRow{objectID, 25}))
			drainFrames(t, w.c)
			requireStacks(t, w.srv, w.player, tc.templateID, item.LocationWarehouse, math.MaxInt32, 50)
		})
	}
}

func TestPackageSendRefusedPastStackLimit(t *testing.T) {
	t.Parallel()
	const stored = math.MaxInt32 - 50
	w := bootFreightPrepared(t, func(srv *gameservertest.Server, _ int32, receiver *player.Character) {
		objectID := srv.GiveItem(t, receiver.ID, potionID, stored)
		moveStored(t, srv, receiver.ID, objectID, item.LocationFreight)
	}, freightAdena, [][2]int32{{potionID, 100}})
	potion := w.items[potionID]
	w.command(t, "DepositF")
	w.c.Send(encodePackageItemList(w.receiver.ID))
	drainFrames(t, w.c)

	requireUnanswered(t, w.whWorld, "package past the limit",
		encodePackageSend(w.receiver.ID, whRow{potion, 30}, whRow{potion, 30}))
	if p, a := w.held(t, potion), w.adena(t); p != 100 || a != freightAdena {
		t.Fatalf("after the refusal: potions %d adena %d, want 100 and %d", p, a, freightAdena)
	}
	if got := rowsAt(saved(t, w.srv, w.receiver.ID), item.LocationFreight)[potionID]; got != stored {
		t.Fatalf("receiver's freight potions = %d, want %d", got, stored)
	}

	w.command(t, "DepositF")
	w.c.Send(encodePackageItemList(w.receiver.ID))
	drainFrames(t, w.c)
	w.c.Send(encodePackageSend(w.receiver.ID, whRow{potion, 25}, whRow{potion, 25}))
	drainFrames(t, w.c)
	if p, a := w.held(t, potion), w.adena(t); p != 50 || a != freightAdena-2*freightPrice {
		t.Fatalf("after filling the stack: potions %d adena %d, want 50 and %d", p, a, freightAdena-2*freightPrice)
	}
	if got := rowsAt(saved(t, w.srv, w.receiver.ID), item.LocationFreight)[potionID]; got != math.MaxInt32 {
		t.Fatalf("receiver's freight potions = %d, want %d", got, math.MaxInt32)
	}
}

// TestMultisellStackLimitJudgedUnderItemHold has potions reach the stack
// while the choice waits for the owner's item operation, as a deal settling
// from another player's side would: the choice judges the stack as it stands
// once it holds the items, so it is refused and takes no price.
func TestMultisellStackLimitJudgedUnderItemHold(t *testing.T) {
	t.Parallel()
	w := bootMultisell(t, msTalker(), [][2]int32{{potionID, math.MaxInt32 - 10}, {item.AdenaID, 100}}, nil,
		withStackLimitList(t), gameservertest.WithRealPool())
	w.mustOpen(t, "9100")

	ops := w.srv.ItemInstances
	release := ops.BeginOperation(w.player)
	t.Cleanup(release)
	pkt := wire.NewPacketWriter(clientpackets.OpcodeMultiSellChoose)
	pkt.WriteInt32(textfmt.LegacyStringHash("9100"))
	pkt.WriteInt32(1)
	pkt.WriteInt32(1)
	w.c.Send(pkt.Bytes())
	for ops.ParkedOperations() == 0 {
		runtime.Gosched()
	}

	noID := func() (int32, error) { return 0, errors.New("the potion stack is already held") }
	if _, err := w.srv.PlayerInventory(t, w.player).AddCreated(potionID, 5, noID); err != nil {
		t.Fatalf("receive potions: %v", err)
	}
	release()

	assertMessages(t, drainFrames(t, w.c), msg(serverpackets.SystemMessageExceededQuantityThatCanBeInput))
	if got := w.held(t, potionID); got != math.MaxInt32-5 {
		t.Fatalf("potions = %d, want %d", got, math.MaxInt32-5)
	}
	if got := w.held(t, item.AdenaID); got != 100 {
		t.Fatalf("adena = %d, want 100", got)
	}
}

// stackLimitList is a multisell list whose products can pass the limit: one
// naming an item twice, one giving more of the item it takes, and one paying
// adena for an ore.
const stackLimitList = `<?xml version="1.0" encoding="utf-8"?>
<list>
	<item><ingredient id="57" count="10"/><production id="20" count="3"/><production id="20" count="3"/></item>
	<item><ingredient id="20" count="10"/><production id="20" count="15"/></item>
	<item><ingredient id="9102" count="1"/><production id="57" count="50"/></item>
</list>`

func withStackLimitList(t *testing.T) gameservertest.Option {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "9100.xml"), []byte(stackLimitList), 0o600); err != nil {
		t.Fatal(err)
	}
	table, err := sharedxml.LoadMultiSellLists(dir, msCatalog())
	if err != nil {
		t.Fatal(err)
	}
	return gameservertest.WithMultisells(table)
}

func TestMultisellRefusedPastStackLimit(t *testing.T) {
	t.Parallel()
	exceeded := msg(serverpackets.SystemMessageExceededQuantityThatCanBeInput)
	for _, tc := range []struct {
		name   string
		entry  int32
		item   int32
		held   int32
		pays   [2]int32 // item id and units held of the price
		amount int32
	}{
		// 3 and 3 potions each fit in the 5 free, not together.
		{"product rows summed", 1, potionID, math.MaxInt32 - 5, [2]int32{item.AdenaID, 100}, 1},
		// 10 potions go and 15 come.
		{"product of the ingredient", 2, potionID, math.MaxInt32 - 4, [2]int32{}, 1},
		{"adena product", 3, item.AdenaID, math.MaxInt32 - 60, [2]int32{msOreID, 5}, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			stacks := [][2]int32{{tc.item, tc.held}}
			if tc.pays[0] != 0 {
				stacks = append(stacks, tc.pays)
			}
			w := bootMultisell(t, msTalker(), stacks, nil, withStackLimitList(t))
			w.mustOpen(t, "9100")

			assertMessages(t, w.choose(t, "9100", tc.entry, tc.amount), exceeded)
			if got := w.held(t, tc.item); got != int(tc.held) {
				t.Fatalf("stack after the refusal = %d, want %d", got, tc.held)
			}
			if tc.pays[0] != 0 {
				if got := w.held(t, tc.pays[0]); got != int(tc.pays[1]) {
					t.Fatalf("price after the refusal = %d, want %d", got, tc.pays[1])
				}
			}
			rows := rowsAt(saved(t, w.srv, w.player), item.LocationInventory)
			if rows[tc.item] != int(tc.held) || (tc.pays[0] != 0 && rows[tc.pays[0]] != int(tc.pays[1])) {
				t.Fatalf("saved rows after the refusal = %v", rows)
			}
		})
	}
	// The units the exchange takes make room for those it gives.
	t.Run("filled to the limit", func(t *testing.T) {
		t.Parallel()
		w := bootMultisell(t, msTalker(), [][2]int32{{potionID, math.MaxInt32 - 5}}, nil, withStackLimitList(t))
		w.mustOpen(t, "9100")
		w.choose(t, "9100", 2, 1)
		if got := w.held(t, potionID); got != math.MaxInt32 {
			t.Fatalf("potions = %d, want %d", got, math.MaxInt32)
		}
	})
}
