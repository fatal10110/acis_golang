package npcs

import (
	"bytes"
	"context"
	"database/sql"
	"slices"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/dbtest"
	"github.com/fatal10110/acis_golang/internal/gameserver/data/manager"
	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	"github.com/fatal10110/acis_golang/internal/gameserver/merchant"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/spawn"
	"github.com/fatal10110/acis_golang/internal/gameserver/network"
	"github.com/fatal10110/acis_golang/internal/gameserver/script"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/shared/model/buylist"
)

// TestHeldSpawnRowsStoreTheListInUse pins #5734 for the spawn rows: a row
// write the database refuses is held, waiting for the queued writes does not
// fail on it, and it lands later; one still held when //respawnall replaces the
// spawn list stores the new list's row, not the old one's.
func TestHeldSpawnRowsStoreTheListInUse(t *testing.T) {
	t.Parallel()
	fault := &dbtest.Fault{}
	srv := gameservertest.Boot(t,
		gameservertest.WithNPCs(npc.NewTable([]*npc.Template{spawnMonster(rowBossID, "Boss"), spawnMonster(rowDBBossID, "DB Boss")})),
		gameservertest.WithNpcSpawns(rowTable(t)),
		gameservertest.WithSpawnData(),
		gameservertest.WithMakers(script.MakerCatalog{"row_use_db_maker": rowUseDBMaker}),
		gameservertest.WithDBFault(fault),
	)
	ctx := context.Background()
	store := gamesql.NewSpawnStore(srv.DB)
	old := srv.NpcSpawns.Spawns()

	fault.Arm()
	old.SetDBValue(rowBossKey, 7)
	if err := old.FlushRowWrites(ctx); err != nil {
		t.Fatalf("FlushRowWrites with a held row = %v, want nil", err)
	}
	old.SetDBValue(rowBossKey, 8)
	srv.FlushPersistence(t)
	if got := srv.HeldWrites(); got != 2 {
		t.Fatalf("held writes = %d, want both changes of the row", got)
	}
	fault.Disarm()
	if err := old.FlushRowWrites(ctx); err != nil {
		t.Fatal(err)
	}
	if row := rowState(t, srv, rowBossKey); srv.HeldWrites() != 0 || row.DBValue != 8 {
		t.Fatalf("held writes %d, row value %d; want 0 and 8", srv.HeldWrites(), row.DBValue)
	}

	// The despawn's whole save, every row gone, is held as the list changes.
	fault.Arm()
	srv.NpcSpawns.DespawnAll()
	srv.Settle(t)
	srv.FlushPersistence(t)
	if srv.HeldWrites() == 0 {
		t.Fatal("the despawn's save is not held")
	}
	if err := old.Save(ctx, store); err != nil {
		t.Fatal(err)
	}
	fresh, err := manager.RestoreSpawns(ctx, old.Table(), store)
	if err != nil {
		t.Fatal(err)
	}
	srv.NpcSpawns.RespawnAll(fresh)
	srv.Settle(t)
	if err := fresh.Save(ctx, store); err != nil {
		t.Fatal(err)
	}
	fault.Disarm()
	srv.RetryHeldWrites(t)
	if got := srv.HeldWrites(); got != 0 {
		t.Fatalf("held writes after the retry = %d, want 0", got)
	}
	if row := rowState(t, srv, rowBossKey); row.Status != spawn.StatusAlive {
		t.Fatalf("stored row status = %d, want the new list's live boss", row.Status)
	}
}

// TestHeldStockWritesLandAndBlockTheReload pins #5734 for the merchants'
// limited stock: a sale's row the database refuses is held, //reload buylist
// keeps the lists and their stock while it is, rather than read rows without
// it, and once it lands the reload works and a restock still deletes the row.
func TestHeldStockWritesLandAndBlockTheReload(t *testing.T) {
	t.Parallel()
	reloads := network.DataReloads{BuyLists: func() (*buylist.Table, error) {
		return buylist.NewTable([]buylist.List{shopList(), otherList()}), nil
	}}
	w := bootShop(t, 10000, reloadAdmin(t), gameservertest.WithDataReloads(reloads),
		gameservertest.WithClanSeed(func(db *sql.DB) { grantReload(t, db, "Buyer") }))
	restock := w.clock.Now().Add(time.Hour)
	drop := failRows(t, w.srv, "held_stock", "INSERT ON buylists")

	w.openBuy(t, "1")
	w.send(t, encodeRequestBuyItem(shopListID, buyRow{arrowID, 2}))
	assertStockRows(t, w.stockRows(t))
	if got := w.srv.HeldWrites(); got != 1 {
		t.Fatalf("held writes = %d, want the sale's row", got)
	}
	reloaded := func() bool {
		return slices.ContainsFunc(w.send(t, encodeReloadBuyList()), func(f []byte) bool { return bytes.Equal(f, noticeFrame(buyListsReloaded)) })
	}
	if reloaded() {
		t.Fatal("//reload buylist went on with a held stock row")
	}
	if shown := w.shownCount(t, arrowID); shown != 1 {
		t.Fatalf("arrows shown after the refused reload = %d, want the 1 left", shown)
	}

	drop()
	w.srv.RetryHeldWrites(t)
	row := merchant.StockRow{ListID: shopListID, ItemID: arrowID, Count: 1, NextRestock: restock}
	assertStockRows(t, w.stockRows(t), row)
	if !reloaded() {
		t.Fatal("//reload buylist refused once the stock row landed")
	}
	if shown := w.shownCount(t, arrowID); shown != 1 {
		t.Fatalf("arrows shown after the reload = %d, want 1", shown)
	}

	w.clock.advance(time.Hour)
	w.srv.BuyListStock.Restock()
	assertStockRows(t, w.stockRows(t))
}
