package trade

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/shared/model/item"
	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/fatal10110/acis_golang/shared/network/clientpackets"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// TestTradeStoreAndWarehouseSettleWithShippedFeatures moves the same goods
// through a direct trade, a private sell store and the private warehouse on a
// server booted with no option turning a feature on or off: the cursed weapons
// and the attack stance tracker run, as shipped. Each settle asks about the
// held inventories, so each must finish and land in the database.
func TestTradeStoreAndWarehouseSettleWithShippedFeatures(t *testing.T) {
	t.Parallel()
	const keeperID = 30005
	// The bypass reuse delay is lifted so the warehouse commands can follow
	// one another at once.
	h := bootTraders(t,
		gameservertest.WithHTMLPages(map[string]string{"warehouse/30005.htm": "<html><body>Keeper</body></html>"}),
		gameservertest.WithReuseDelays(3*time.Second, 0))
	if h.srv.CursedWeapons == nil || h.srv.AttackStance == nil {
		t.Fatalf("Boot without options runs cursed weapons %t, attack stance %t; want both",
			h.srv.CursedWeapons != nil, h.srv.AttackStance != nil)
	}
	h.srv.GiveItem(t, h.firstID, item.AdenaID, 1000)
	sword := h.srv.GiveItem(t, h.firstID, swordID, 1)
	potions := h.srv.GiveItem(t, h.firstID, potionID, 10)
	adena := h.srv.GiveItem(t, h.secondID, item.AdenaID, 1000)
	h.enterAll(t)

	h.startTrade(t)
	offerBoth(t, h, potions, 4, adena, 200)
	confirmBoth(t, h)
	assertTradeSucceeded(t, h)
	h.srv.Settle(t)
	h.srv.InventoryUpdates.Tick()
	h.srv.FlushItems(t)
	assertItemRows(t, h, h.firstID, "20x6 30x1 57x1200")
	assertItemRows(t, h, h.secondID, "57x800 20x4")
	drainUntilQuiet(t, h.first)
	drainUntilQuiet(t, h.second)

	openSellStore(t, h, h.first, h.second, actionStoreSell, false, sellRow{sword, 1, 300})
	soleFrame(t, clickStore(t, h.second, h.firstID), serverpackets.OpcodePrivateStoreListSell, "store window")
	h.second.Send(encodeRequestPrivateStoreBuy(h.firstID, sellRow{sword, 1, 300}))
	h.srv.Settle(t)
	h.srv.InventoryUpdates.Tick()
	h.srv.FlushItems(t)
	assertItemRows(t, h, h.firstID, "20x6 57x1500")
	assertItemRows(t, h, h.secondID, "57x500 20x4 30x1")
	drainUntilQuiet(t, h.first)
	drainUntilQuiet(t, h.second)

	// The buyer, who never sat down, stores what it got.
	x, y, z := h.srv.PlayerPosition(t, h.secondID)
	keeper := h.srv.SpawnFolkNPCAt(t, gameservertest.FolkTemplate("WarehouseKeeper", keeperID), location.Location{X: x + 50, Y: y, Z: z})
	drainUntilQuiet(t, h.second)
	h.second.Send(encodeAction(keeper.ObjectID()))
	drainUntilQuiet(t, h.second)
	h.second.Send(encodeAction(keeper.ObjectID()))
	soleFrame(t, drainFrames(t, h.second), serverpackets.OpcodeNpcHtmlMessage, "keeper page")
	h.srv.ShowDialogPage(t, h.secondID, `<html><body><edit var="c"><a action="bypass -h npc_$c">Go</a></body></html>`)
	drainUntilQuiet(t, h.second)
	command := func(name string) {
		w := wire.NewPacketWriter(clientpackets.OpcodeRequestBypassToServer)
		w.WriteString("npc_" + strconv.Itoa(int(keeper.ObjectID())) + "_" + name)
		h.second.Send(w.Bytes())
	}
	held := h.srv.PlayerInventory(t, h.secondID)
	storedPotions := held.ItemByTemplateID(potionID).ObjectID

	command("DepositP")
	soleFrame(t, drainFrames(t, h.second), serverpackets.OpcodeWarehouseDepositList, "deposit window")
	h.second.Send(encodeWarehouseRows(clientpackets.OpcodeSendWarehouseDeposit, sellRow{objectID: sword, count: 1}, sellRow{objectID: storedPotions, count: 3}))
	h.srv.Settle(t)
	h.srv.InventoryUpdates.Tick()
	h.srv.FlushItems(t)
	// 30 adena a row.
	assertStored(t, h, h.secondID, item.LocationWarehouse, "20x3 30x1")
	assertStored(t, h, h.secondID, item.LocationInventory, "20x1 57x440")
	drainUntilQuiet(t, h.second)

	command("WithdrawP")
	window := soleFrame(t, drainFrames(t, h.second), serverpackets.OpcodeWarehouseWithdrawList, "withdraw window")
	if r := wire.NewReader(window[1:]); r.ReadUint16() != 1 || r.ReadInt32() != 440 || r.ReadUint16() != 2 {
		t.Fatalf("withdraw window = %x, want the private warehouse, 440 adena and 2 rows", window)
	}
	rows, err := h.srv.Items.ListByOwner(t.Context(), h.secondID)
	if err != nil {
		t.Fatalf("list items: %v", err)
	}
	var back []sellRow
	for _, row := range rows {
		if row.Location == item.LocationWarehouse {
			back = append(back, sellRow{objectID: row.ObjectID, count: int32(row.Count)})
		}
	}
	h.second.Send(encodeWarehouseRows(clientpackets.OpcodeSendWarehouseWithdraw, back...))
	h.srv.Settle(t)
	h.srv.InventoryUpdates.Tick()
	h.srv.FlushItems(t)
	assertStored(t, h, h.secondID, item.LocationWarehouse, "")
	assertItemRows(t, h, h.secondID, "57x440 20x4 30x1")
}

// encodeWarehouseRows writes a warehouse deposit or withdrawal of rows,
// whose prices are not sent.
func encodeWarehouseRows(opcode byte, rows ...sellRow) []byte {
	w := wire.NewPacketWriter(opcode)
	w.WriteInt32(int32(len(rows)))
	for _, r := range rows {
		w.WriteInt32(r.objectID)
		w.WriteInt32(r.count)
	}
	return w.Bytes()
}

// assertStored compares ownerID's persisted rows at loc to want, the
// space-separated "templateIDxcount" rows.
func assertStored(t *testing.T, h *traders, ownerID int32, loc item.Location, want string) {
	t.Helper()
	rows, err := h.srv.Items.ListByOwner(t.Context(), ownerID)
	if err != nil {
		t.Fatalf("list items of %d: %v", ownerID, err)
	}
	var got []string
	for _, row := range rows {
		if row.Location == loc {
			got = append(got, fmt.Sprintf("%dx%d", row.TemplateID, row.Count))
		}
	}
	wantRows := strings.Fields(want)
	slices.Sort(got)
	slices.Sort(wantRows)
	if !slices.Equal(got, wantRows) {
		t.Fatalf("persisted rows of %d at %v = %v, want %v", ownerID, loc, got, wantRows)
	}
}
