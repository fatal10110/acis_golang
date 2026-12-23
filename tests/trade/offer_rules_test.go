package trade

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/entity"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameserver/privatestore"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/shared/model/item"
)

// TestCursedWeaponRefusedOnTradeOffer pins the one binding only a trade offer
// (and a drop) applies on top of the holder's own: a cursed weapon never
// enters an offer, whatever its template allows.
func TestCursedWeaponRefusedOnTradeOffer(t *testing.T) {
	t.Parallel()
	table, err := entity.NewCursedWeaponTable([]entity.CursedWeapon{{ItemID: heavyIngot}})
	if err != nil {
		t.Fatalf("NewCursedWeaponTable() error: %v", err)
	}
	h := bootTraders(t, gameservertest.WithCursedWeapons(table))
	cursed := h.srv.GiveItem(t, h.firstID, heavyIngot, 1)
	h.enterAll(t)
	h.startTrade(t)

	h.first.Send(encodeAddTradeItem(0, cursed, 1))
	assertStaticSystemMessage(t, h.first.Read(), serverpackets.SystemMessageNothingHappened)
	assertSilent(t, h.first, "offering a cursed weapon")
	assertSilent(t, h.second, "partner of a cursed offer")
	h.srv.Settle(t)
	assertHeld(t, h, h.firstID, heavyIngot, 1, "owner after the refused offer")
}

// TestSellStoreBuyCountsSlotForHeldStack pins the sell store's slot count: a
// stackable row takes a slot even when the buyer already holds that stack, as
// the reference does. A buyer at the two-slot limit holding adena and potions
// cannot buy one more potion.
func TestSellStoreBuyCountsSlotForHeldStack(t *testing.T) {
	t.Parallel()
	h := bootTraders(t, gameservertest.WithInventorySlots(2, 2))
	potions := h.srv.GiveItem(t, h.firstID, potionID, 3)
	h.srv.GiveItem(t, h.secondID, potionID, 1)
	h.srv.GiveItem(t, h.secondID, item.AdenaID, 100)
	h.enterAll(t)
	openSellStore(t, h, h.first, h.second, actionStoreSell, false, sellRow{potions, 3, 10})

	h.second.Send(encodeRequestPrivateStoreBuy(h.firstID, sellRow{potions, 1, 10}))
	assertStaticSystemMessage(t, h.second.Read(), serverpackets.SystemMessageSlotsFull)
	assertSilent(t, h.second, "buyer after the refusal")
	assertSilent(t, h.first, "owner after the refusal")
	h.srv.Settle(t)

	assertHeld(t, h, h.firstID, potionID, 3, "owner after the refused buy")
	assertHeld(t, h, h.secondID, potionID, 1, "buyer after the refused buy")
	assertHeld(t, h, h.secondID, item.AdenaID, 100, "buyer after the refused buy")
	if got := h.srv.PlayerOperateType(t, h.firstID); got != privatestore.OperateSell {
		t.Fatalf("owner operate type after the refused buy = %d, want sell", got)
	}
}
