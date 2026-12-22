package trade

import (
	"errors"
	"fmt"
	"math"
	"testing"

	"github.com/fatal10110/acis_golang/shared/model/item"
)

// TestPrivateSellStoreBuyRefusedPastStackLimit pins the Go-only refusal of a
// purchase from a sell store that would push a stack past the 32-bit item
// count: nothing moves, nothing is paid and neither side hears anything. The
// rows of one request are summed, so two rows that each fit are refused
// together, and a purchase filling the stack exactly to the limit goes
// through.
func TestPrivateSellStoreBuyRefusedPastStackLimit(t *testing.T) {
	t.Parallel()
	t.Run("buyer item stack", func(t *testing.T) {
		t.Parallel()
		const held = math.MaxInt32 - 50
		h := bootTraders(t)
		stock := h.srv.GiveItem(t, h.firstID, potionID, 100)
		h.srv.GiveItem(t, h.secondID, potionID, held)
		h.srv.GiveItem(t, h.secondID, item.AdenaID, 1000)
		h.enterAll(t)
		openSellStore(t, h, h.first, h.second, actionStoreSell, false, sellRow{stock, 100, 1})

		h.second.Send(encodeRequestPrivateStoreBuy(h.firstID, sellRow{stock, 30, 1}, sellRow{stock, 30, 1}))
		h.srv.Settle(t)
		assertSilent(t, h.second, "buyer past the limit")
		assertSilent(t, h.first, "owner past the limit")
		assertHeld(t, h, h.firstID, potionID, 100, "owner after the refusal")
		assertHeld(t, h, h.secondID, potionID, held, "buyer after the refusal")
		assertHeld(t, h, h.secondID, item.AdenaID, 1000, "buyer after the refusal")
		h.srv.InventoryUpdates.Tick()
		h.srv.FlushItems(t)
		assertItemRows(t, h, h.firstID, "20x100")
		assertItemRows(t, h, h.secondID, fmt.Sprintf("20x%d 57x1000", held))

		h.second.Send(encodeRequestPrivateStoreBuy(h.firstID, sellRow{stock, 25, 1}, sellRow{stock, 25, 1}))
		h.srv.Settle(t)
		assertHeld(t, h, h.secondID, potionID, math.MaxInt32, "buyer filled to the limit")
		assertHeld(t, h, h.firstID, item.AdenaID, 50, "owner paid")
	})
	t.Run("owner adena", func(t *testing.T) {
		t.Parallel()
		// Listing already refuses prices that would not fit beside the
		// owner's adena, so the rest arrives while the store is open.
		const held = math.MaxInt32 - 10
		h := bootTraders(t)
		stock := h.srv.GiveItem(t, h.firstID, potionID, 5)
		h.srv.GiveItem(t, h.firstID, item.AdenaID, held-290)
		h.srv.GiveItem(t, h.secondID, item.AdenaID, 1000)
		h.enterAll(t)
		openSellStore(t, h, h.first, h.second, actionStoreSell, false, sellRow{stock, 5, 50})
		receiveAdena(t, h, h.firstID, 290)
		h.srv.InventoryUpdates.Tick()
		drainUntilQuiet(t, h.first)

		h.second.Send(encodeRequestPrivateStoreBuy(h.firstID, sellRow{stock, 1, 50}))
		h.srv.Settle(t)
		assertSilent(t, h.second, "buyer past the limit")
		assertSilent(t, h.first, "owner past the limit")
		assertHeld(t, h, h.firstID, potionID, 5, "owner after the refusal")
		assertHeld(t, h, h.secondID, potionID, 0, "buyer after the refusal")
		assertHeld(t, h, h.firstID, item.AdenaID, held, "owner after the refusal")
		assertHeld(t, h, h.secondID, item.AdenaID, 1000, "buyer after the refusal")
		h.srv.InventoryUpdates.Tick()
		h.srv.FlushItems(t)
		assertItemRows(t, h, h.firstID, fmt.Sprintf("20x5 57x%d", held))
		assertItemRows(t, h, h.secondID, "57x1000")
	})
}

// receiveAdena adds amount to the adena stack objID already holds, the way a
// reward lands on a player in the world.
func receiveAdena(t *testing.T, h *traders, objID int32, amount int) {
	t.Helper()
	noID := func() (int32, error) { return 0, errors.New("the adena stack is already held") }
	if _, err := h.srv.PlayerInventory(t, objID).AddCreated(item.AdenaID, amount, noID); err != nil {
		t.Fatalf("receive adena: %v", err)
	}
}

// TestPrivateBuyStoreSaleRefusedPastStackLimit is the same refusal for a
// sale into a buy store: the owner's item stack and the seller's adena are
// both judged before anything moves.
func TestPrivateBuyStoreSaleRefusedPastStackLimit(t *testing.T) {
	t.Parallel()
	t.Run("owner item stack", func(t *testing.T) {
		t.Parallel()
		const held = math.MaxInt32 - 50
		h := bootTraders(t)
		h.srv.GiveItem(t, h.firstID, potionID, held)
		h.srv.GiveItem(t, h.firstID, item.AdenaID, 1000)
		sold := h.srv.GiveItem(t, h.secondID, potionID, 100)
		h.enterAll(t)
		openBuyStore(t, h, buyRow{potionID, 0, 100, 1})

		h.second.Send(encodeRequestPrivateStoreSell(h.firstID,
			saleRow{sold, potionID, 0, 30, 1}, saleRow{sold, potionID, 0, 30, 1}))
		h.srv.Settle(t)
		assertSilent(t, h.second, "seller past the limit")
		assertSilent(t, h.first, "owner past the limit")
		assertHeld(t, h, h.firstID, potionID, held, "owner after the refusal")
		assertHeld(t, h, h.firstID, item.AdenaID, 1000, "owner after the refusal")
		assertHeld(t, h, h.secondID, potionID, 100, "seller after the refusal")
		assertHeld(t, h, h.secondID, item.AdenaID, 0, "seller after the refusal")
		h.srv.InventoryUpdates.Tick()
		h.srv.FlushItems(t)
		assertItemRows(t, h, h.firstID, fmt.Sprintf("20x%d 57x1000", held))
		assertItemRows(t, h, h.secondID, "20x100")
	})
	t.Run("seller adena", func(t *testing.T) {
		t.Parallel()
		const held = math.MaxInt32 - 10
		h := bootTraders(t)
		h.srv.GiveItem(t, h.firstID, potionID, 1)
		h.srv.GiveItem(t, h.firstID, item.AdenaID, 1000)
		sold := h.srv.GiveItem(t, h.secondID, potionID, 5)
		h.srv.GiveItem(t, h.secondID, item.AdenaID, held)
		h.enterAll(t)
		openBuyStore(t, h, buyRow{potionID, 0, 5, 50})

		h.second.Send(encodeRequestPrivateStoreSell(h.firstID, saleRow{sold, potionID, 0, 1, 50}))
		h.srv.Settle(t)
		assertSilent(t, h.second, "seller past the limit")
		assertSilent(t, h.first, "owner past the limit")
		assertHeld(t, h, h.firstID, potionID, 1, "owner after the refusal")
		assertHeld(t, h, h.firstID, item.AdenaID, 1000, "owner after the refusal")
		assertHeld(t, h, h.secondID, potionID, 5, "seller after the refusal")
		assertHeld(t, h, h.secondID, item.AdenaID, held, "seller after the refusal")
		h.srv.InventoryUpdates.Tick()
		h.srv.FlushItems(t)
		assertItemRows(t, h, h.firstID, "20x1 57x1000")
		assertItemRows(t, h, h.secondID, fmt.Sprintf("20x5 57x%d", held))
	})
}
