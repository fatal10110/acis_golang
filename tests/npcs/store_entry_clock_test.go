package npcs

import (
	"context"
	"strconv"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/shared/model/item"
)

// TestStoredItemsEnterOnTheServerClock deposits potions in the private
// warehouse and ships others to the account's other character: both rows are
// saved with the server clock's time of the deposit.
func TestStoredItemsEnterOnTheServerClock(t *testing.T) {
	t.Parallel()
	before := gameservertest.BootTime().UnixMilli()
	w := bootFreight(t, freightAdena, [][2]int32{{potionID, 10}})
	potion := w.items[potionID]
	w.command(t, "DepositP")
	w.c.Send(encodeDeposit(whRow{potion, 2}))
	drainFrames(t, w.c)
	w.command(t, "FreightChar_"+strconv.Itoa(int(w.receiver.ID)))
	w.c.Send(encodePackageSend(w.receiver.ID, whRow{potion, 3}))
	drainFrames(t, w.c)

	w.srv.FlushItems(t)
	entered := func(ownerID int32, loc item.Location) []int64 {
		rows, err := w.srv.Items.ListByOwner(context.Background(), ownerID)
		if err != nil {
			t.Fatalf("list items: %v", err)
		}
		var times []int64
		for _, row := range rows {
			if row.Location == loc {
				times = append(times, row.TimeValue())
			}
		}
		return times
	}
	after := w.srv.Now().UnixMilli()
	for where, times := range map[string][]int64{
		"warehouse": entered(w.player, item.LocationWarehouse),
		"freight":   entered(w.receiver.ID, item.LocationFreight),
	} {
		if len(times) != 1 || times[0] < before || times[0] > after {
			t.Errorf("%s rows entered at %v, want one, at an instant of the server clock in %d..%d", where, times, before, after)
		}
	}
}
