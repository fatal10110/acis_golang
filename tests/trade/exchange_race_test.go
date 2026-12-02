package trade

import (
	"context"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/commons/wire"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/item"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/internal/testsupport"
)

// TestTradeSettlesWhileTheItemPersisterFlushes settles a trade on the real
// pool while another goroutine keeps flushing the item persister and running
// the inventory-update tick. Inventory updates go out on that tick, apart from
// the trade's own result packets, so the test's tick can flush one ahead of
// SendTradeDone; the result is read past them. The settlement's check reads only what it was
// handed before the exchange locked both inventories, and the persister never
// waits on a container, so the trade, the flushes and the ticks all finish,
// and the rows end as the trade left them.
func TestTradeSettlesWhileTheItemPersisterFlushes(t *testing.T) {
	t.Parallel()
	h := bootTraders(t, gameservertest.WithRealPool())
	adena := h.srv.GiveItem(t, h.firstID, item.AdenaID, 100)
	potions := h.srv.GiveItem(t, h.secondID, potionID, 3)
	h.enterAll(t)
	h.startTrade(t)
	offerBoth(t, h, adena, 40, potions, 2)

	stop, flushed := make(chan struct{}), make(chan error, 1)
	go func() {
		for {
			select {
			case <-stop:
				flushed <- nil
				return
			default:
			}
			if err := h.srv.ItemInstances.Save(context.Background()); err != nil {
				flushed <- err
				return
			}
			h.srv.InventoryUpdates.Tick()
		}
	}()
	confirmBoth(t, h)
	assertTradeSucceededAmongInventoryUpdates(t, h)
	close(stop)
	select {
	case err := <-flushed:
		if err != nil {
			t.Fatalf("item flush: %v", err)
		}
	case <-time.After(30 * time.Second):
		t.Fatal("the item flush did not finish: lock-order deadlock between the trade's exchange and the persister")
	}

	h.srv.Settle(t)
	h.srv.FlushItems(t)
	assertItemRows(t, h, h.firstID, "57x60 20x2")
	assertItemRows(t, h, h.secondID, "57x40 20x1")
}

// assertTradeSucceededAmongInventoryUpdates is assertTradeSucceeded for a run
// where the inventory-update tick runs concurrently: each trader gets
// SendTradeDone with success, then the TradeSuccessful message, in that
// order, and any InventoryUpdate the tick flushes in between is skipped.
func assertTradeSucceededAmongInventoryUpdates(t *testing.T, h *traders) {
	t.Helper()
	for _, who := range h.both() {
		frame := readSkippingInventoryUpdates(who.client)
		assertFrameOpcode(t, frame, serverpackets.OpcodeSendTradeDone, who.name+" SendTradeDone")
		if got := wire.NewReader(frame[1:]).ReadInt32(); got != 1 {
			t.Fatalf("%s SendTradeDone success = %d, want 1", who.name, got)
		}
		assertStaticSystemMessage(t, readSkippingInventoryUpdates(who.client), serverpackets.SystemMessageTradeSuccessful)
	}
}

// readSkippingInventoryUpdates reads the client's next frame that is not an
// InventoryUpdate.
func readSkippingInventoryUpdates(c *testsupport.ScriptedClient) []byte {
	for {
		frame := c.Read()
		if len(frame) == 0 || frame[0] != serverpackets.OpcodeInventoryUpdate {
			return frame
		}
	}
}
