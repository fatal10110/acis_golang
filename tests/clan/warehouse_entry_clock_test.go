package clan

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/shared/model/item"
)

// TestClanWarehouseItemsEnterOnTheServerClock stocks the clan warehouse: the
// stored potions carry the server clock's time of the deposit.
func TestClanWarehouseItemsEnterOnTheServerClock(t *testing.T) {
	t.Parallel()
	before := gameservertest.BootTime().UnixMilli()
	w := bootStockedClanWarehouse(t)
	stored := 0
	for _, row := range w.savedRows(t, w.clanID) {
		if row.Location != item.LocationClanWarehouse {
			continue
		}
		stored++
		if at, now := row.TimeValue(), w.srv.Now().UnixMilli(); at < before || at > now {
			t.Errorf("stored item entered at %d, want an instant of the server clock in %d..%d", at, before, now)
		}
	}
	if stored != 1 {
		t.Fatalf("clan warehouse rows = %d, want 1", stored)
	}
}
