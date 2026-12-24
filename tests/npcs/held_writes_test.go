package npcs

import (
	"context"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/castlemanor"
	"github.com/fatal10110/acis_golang/internal/gameserver/clanhall"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
)

// failRows creates the trigger name, failing every row the database would
// take in event, and returns the call that drops it.
func failRows(t *testing.T, srv *gameservertest.Server, name, event string) func() {
	t.Helper()
	if _, err := srv.DB.ExecContext(context.Background(), "CREATE TRIGGER "+name+" BEFORE "+event+" FOR EACH ROW SIGNAL SQLSTATE '45000'"); err != nil {
		t.Fatalf("create trigger %s: %v", name, err)
	}
	drop := func() {
		if _, err := srv.DB.ExecContext(context.Background(), "DROP TRIGGER IF EXISTS "+name); err != nil {
			t.Errorf("drop trigger %s: %v", name, err)
		}
	}
	t.Cleanup(drop)
	return drop
}

// TestFailedBidWritesAreHeld pins #5734 for a clan hall's auction: a bid the
// database fails to store lands later, and a cancelled bid is paid back only
// once its delete has landed.
func TestFailedBidWritesAreHeld(t *testing.T) {
	t.Parallel()
	end := gameservertest.BootTime().Add(72 * time.Hour).UnixMilli()
	w := bootAuction(t, auctionSetup{clanLevel: 2, adena: 30_000_000, halls: []hallRow{{id: moonstone, endDate: end}}})
	w.open(t)
	w.page(t, "list")
	w.page(t, "bidding 22")
	w.page(t, "bid1 22")

	dropInsert := failRows(t, w.srv, "held_bid_insert", "INSERT ON auctions")
	wantMessages(t, "bid", w.bypass(t, "bid 22 25000000"), serverpackets.SystemMessageBidInClanHallAuction)
	if bids := storedBids(t, w, moonstone); len(bids) != 0 {
		t.Fatalf("stored bids while the insert fails = %+v, want none", bids)
	}
	dropInsert()
	w.srv.RetryHeldWrites(t)
	if bids := storedBids(t, w, moonstone); len(bids) != 1 || bids[0].bid != 25_000_000 {
		t.Fatalf("stored bids after the retry = %+v, want one at 25000000", bids)
	}

	dropDelete := failRows(t, w.srv, "held_bid_delete", "DELETE ON auctions")
	w.page(t, "bidding 22")
	w.page(t, "list")
	w.page(t, "start")
	w.page(t, "selectedItems")
	w.page(t, "cancelBid")
	wantMessages(t, "cancel", w.bypass(t, "doCancelBid"), serverpackets.SystemMessageCanceledBid)
	w.srv.FlushPersistence(t)
	if got := clanAdena(t, w, auctionClanID); got != 5_000_000 {
		t.Fatalf("clan adena while the delete fails = %d, want 5000000", got)
	}
	dropDelete()
	w.srv.RetryHeldWrites(t)
	if bids := storedBids(t, w, moonstone); len(bids) != 0 {
		t.Fatalf("stored bids after the cancel = %+v, want none", bids)
	}
	if got := clanAdena(t, w, auctionClanID); got != 27_500_000 {
		t.Fatalf("clan adena after the retry = %d, want 27500000", got)
	}
	// A second round pays nothing again.
	w.srv.RetryHeldWrites(t)
	if got := clanAdena(t, w, auctionClanID); got != 27_500_000 {
		t.Fatalf("clan adena after a second retry = %d, want 27500000", got)
	}
}

// TestFailedManorSaveIsHeld pins #5734 for the manor: a save the database
// fails lands later, with the lists as they stand then.
func TestFailedManorSaveIsHeld(t *testing.T) {
	t.Parallel()
	cfg := castlemanor.DefaultConfig()
	cfg.SavePeriod = time.Minute
	w := bootManorTrade(t, 0, gameservertest.WithCastleManor(cfg, manorSetupStart))
	m := w.srv.CastleManor
	const query = "SELECT castle_id, seed_id, amount, start_amount, price, next_period FROM castle_manor_production WHERE next_period = 1 ORDER BY seed_id"

	drop := failRows(t, w.srv, "held_manor_save", "INSERT ON castle_manor_production")
	m.SetNextSeedProduction(taxCastleID, []*castlemanor.Production{castlemanor.NewProduction(5012, 3, 8, 3)})
	w.srv.CastleManorClock.Advance(time.Minute)
	w.srv.FlushPersistence(t)
	if w.srv.HeldWrites() == 0 {
		t.Fatal("no manor save is held")
	}
	m.SetNextSeedProduction(taxCastleID, []*castlemanor.Production{castlemanor.NewProduction(5016, 4, 5, 4)})

	drop()
	w.srv.RetryHeldWrites(t)
	if got, want := storedManorRows(t, w.folkWorld, query, 6), [][7]int32{{taxCastleID, 5016, 4, 4, 5, 1}}; !equalRows(got, want) {
		t.Fatalf("stored next seeds = %v, want %v", got, want)
	}
}

// TestRefusedSaleHoldsNothing: a sale whose minimum bid the row cannot take
// (a player types it into the price form) is given up, not held, so the
// hall's later bids are stored and refunded (#5734).
func TestRefusedSaleHoldsNothing(t *testing.T) {
	t.Parallel()
	paid := gameservertest.BootTime().Add(72 * time.Hour).UnixMilli()
	w := bootAuction(t, auctionSetup{
		clanLevel: 2, adena: 1_000_000, rivalAdena: 30_000_000,
		halls: everyHall(paid, hallRow{id: moonstone, owner: auctionClanID, paid: true, paidUntil: paid, endDate: paid}),
	})
	w.open(t)
	w.page(t, "selectedItems")
	w.page(t, "sale")
	w.page(t, "sale2")
	w.page(t, "auction 7 -5")
	wantMessages(t, "confirm", w.bypass(t, "confirmAuction"), serverpackets.SystemMessageRegisteredForClanHall)
	w.srv.FlushPersistence(t)
	if got := w.srv.HeldWrites(); got != 0 {
		t.Fatalf("held writes after the refused sale = %d, want 0", got)
	}
	if row := storedHall(t, w, moonstone); row.sellerBid != 0 || row.sellerName != "" {
		t.Fatalf("stored hall = %+v, want no sale: its row was refused", row)
	}

	rival, ok := w.srv.Clans.Table().Get(rivalClanID)
	if !ok {
		t.Fatal("no clan Rivals")
	}
	if got := w.srv.Halls.Bid(moonstone, rival, "Rival", 25_000_000); got != clanhall.BidPlaced {
		t.Fatalf("rival's bid = %v, want BidPlaced", got)
	}
	if bids := storedBids(t, w, moonstone); len(bids) != 1 || bids[0].bid != 25_000_000 {
		t.Fatalf("stored bids = %+v, want the rival's 25000000", bids)
	}
	w.srv.Halls.CancelBid(rival)
	if bids := storedBids(t, w, moonstone); len(bids) != 0 {
		t.Fatalf("stored bids after the cancel = %+v, want none", bids)
	}
	if got := clanAdena(t, w, rivalClanID); got != 27_500_000 {
		t.Fatalf("rival's adena = %d, want 27500000: the bid back minus the tax", got)
	}
	if got := w.srv.HeldWrites(); got != 0 {
		t.Fatalf("held writes = %d, want 0", got)
	}
}
