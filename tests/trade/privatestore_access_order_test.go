package trade

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/item"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameserver/privatestore"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
)

// TestStoreListAccessRefusalOrder pins where the access gate of a store list
// stands (SetPrivateStoreListSell/Buy): after the silent row check and
// before the store's own conditions. A restricted owner listing an item it
// does not hold hears nothing; listing one it holds while in combat is told
// it is not authorized, where a user-level owner is told it is fighting.
func TestStoreListAccessRefusalOrder(t *testing.T) {
	t.Parallel()
	h := bootTraders(t, gameservertest.WithAdmin(shippedAccessLevels(t)))
	setCharacterColumn(t, h, h.firstID, "accesslevel", testGMLevel)
	restricted := h.srv.GiveItem(t, h.firstID, potionID, 10)
	user := h.srv.GiveItem(t, h.secondID, potionID, 10)
	h.enterAll(t)

	openManage := func(action int32, opcode byte) {
		t.Helper()
		h.first.Send(encodeRequestActionUse(action))
		assertFrameOpcode(t, h.first.Read(), opcode, "manage window")
	}
	assertOperateNone := func(what string) {
		t.Helper()
		if got := h.srv.PlayerOperateType(t, h.firstID); got != privatestore.OperateNone {
			t.Fatalf("%s: operate type = %d, want none", what, got)
		}
	}

	openManage(actionStoreSell, serverpackets.OpcodePrivateStoreManageListSell)
	h.first.Send(encodeSetPrivateStoreListSell(false, sellRow{restricted, 11, 5}))
	h.srv.Settle(t)
	assertSilent(t, h.first, "restricted owner listing more than it holds")
	assertOperateNone("sell list past the held count")

	openManage(actionStoreBuy, serverpackets.OpcodePrivateStoreManageListBuy)
	h.first.Send(encodeSetPrivateStoreListBuy(buyRow{swordID, 0, 1, 10}))
	h.srv.Settle(t)
	assertSilent(t, h.first, "restricted owner wanting an item it does not hold")
	assertOperateNone("buy list of an item not held")

	openManage(actionStoreSell, serverpackets.OpcodePrivateStoreManageListSell)
	h.srv.SetPlayerInCombat(t, h.firstID, true)
	h.first.Send(encodeSetPrivateStoreListSell(false, sellRow{restricted, 1, 5}))
	assertStaticSystemMessage(t, h.first.Read(), serverpackets.SystemMessageNotAuthorizedToDoThat)
	h.srv.Settle(t)
	assertSilent(t, h.first, "restricted sell list in combat")
	assertOperateNone("restricted sell list in combat")
	h.srv.SetPlayerInCombat(t, h.firstID, false)

	openManage(actionStoreBuy, serverpackets.OpcodePrivateStoreManageListBuy)
	h.srv.SetPlayerInCombat(t, h.firstID, true)
	h.first.Send(encodeSetPrivateStoreListBuy(buyRow{potionID, 0, 1, 0}))
	assertStaticSystemMessage(t, h.first.Read(), serverpackets.SystemMessageNotAuthorizedToDoThat)
	h.srv.Settle(t)
	assertSilent(t, h.first, "restricted buy list in combat")
	assertOperateNone("restricted buy list in combat")

	h.second.Send(encodeRequestActionUse(actionStoreSell))
	assertFrameOpcode(t, h.second.Read(), serverpackets.OpcodePrivateStoreManageListSell, "PrivateStoreManageListSell")
	h.srv.SetPlayerInCombat(t, h.secondID, true)
	h.second.Send(encodeSetPrivateStoreListSell(false, sellRow{user, 1, 5}))
	assertStaticSystemMessage(t, h.second.Read(), serverpackets.SystemMessageCantOperateStoreDuringCombat)
}

// TestStoreDealAccessRefusalOrder pins where the access gate of a store deal
// stands (RequestPrivateStoreBuy/Sell): after the silent store checks and
// before the deal's own rules. A restricted player naming a player with no
// store hears nothing either way; buying part of a package sale, which the
// package rule refuses silently, is told it is not authorized. Nothing moves.
func TestStoreDealAccessRefusalOrder(t *testing.T) {
	t.Parallel()
	h := bootTraders(t, gameservertest.WithAdmin(shippedAccessLevels(t)))
	setCharacterColumn(t, h, h.secondID, "accesslevel", testGMLevel)
	potions := h.srv.GiveItem(t, h.firstID, potionID, 10)
	sword := h.srv.GiveItem(t, h.firstID, swordID, 1)
	h.srv.GiveItem(t, h.secondID, item.AdenaID, 1000)
	h.enterAll(t)

	h.second.Send(encodeRequestPrivateStoreBuy(h.firstID, sellRow{potions, 1, 5}))
	h.srv.Settle(t)
	assertSilent(t, h.second, "restricted buyer naming a player with no store")
	h.second.Send(encodeRequestPrivateStoreSell(h.firstID, saleRow{potions, potionID, 0, 1, 5}))
	h.srv.Settle(t)
	assertSilent(t, h.second, "restricted seller naming a player with no store")

	openSellStore(t, h, h.first, h.second, actionPackageSell, true, sellRow{potions, 4, 50}, sellRow{sword, 1, 300})
	h.second.Send(encodeRequestPrivateStoreBuy(h.firstID, sellRow{potions, 4, 50}))
	assertStaticSystemMessage(t, h.second.Read(), serverpackets.SystemMessageNotAuthorizedToDoThat)
	h.srv.Settle(t)
	assertSilent(t, h.second, "restricted buyer taking part of a package")
	if got := h.srv.PlayerOperateType(t, h.firstID); got != privatestore.OperatePackageSell {
		t.Fatalf("package store after a refused buy: operate type = %d, want package sell", got)
	}
	h.srv.InventoryUpdates.Tick()
	h.srv.FlushPersistence(t)
	assertItemRows(t, h, h.firstID, "20x10 30x1")
}
