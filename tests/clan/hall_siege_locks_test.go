package clan

import (
	"slices"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/clanhall"
)

// moonstoneAuction seeds free Moonstone Hall's auction and the adena
// Besiegers bids on it with.
func moonstoneAuction() []string {
	return []string{
		"INSERT INTO clanhall (id, endDate) VALUES (22, " + weekAhead() + ")",
		"INSERT INTO items (owner_id, object_id, item_id, count, loc, loc_data) VALUES (" + itoa(besiegersClanID) + ", 268501901, 57, 2000000000, 'CLANWH', 0)",
	}
}

// TestHallSiegeAndAuctionTakeAClanOnce: Besiegers joins Devastated Castle's
// attackers and bids on Moonstone Hall at the same moment, round after
// round. Exactly one of the two takes it, whichever comes first: it could
// win both halls (owner-approved divergence, #5110). The auctions and the
// sieges run under locks of their own, so this holds only while a joining
// clan's check and joining are one step to the auctions.
func TestHallSiegeAndAuctionTakeAClanOnce(t *testing.T) {
	t.Parallel()
	w := bootHallSiege(t, hallSiegeSetup{seed: moonstoneAuction()})
	cl, ok := w.srv.Clans.Table().Get(besiegersClanID)
	if !ok {
		t.Fatal("no Besiegers")
	}
	joins := map[string]func() bool{
		"script joining": func() bool { return w.siege.AddAttacker(besiegersClanID) },
		"registration": func() bool {
			result, _ := w.siege.Register(cl)
			return result == clanhall.Registered
		},
	}
	// Readers waiting on both sides' locks widen the gap a check apart from
	// its joining would leave.
	var (
		readers sync.WaitGroup
		done    atomic.Bool
	)
	defer readers.Wait()
	defer done.Store(true)
	for range 4 {
		readers.Go(func() {
			for !done.Load() {
				w.siege.MinClanLevel()
				w.siege.OwnerID()
			}
		})
	}
	for name, join := range joins {
		for round := range 40 {
			var (
				wg     sync.WaitGroup
				joined bool
				bid    clanhall.BidResult
			)
			start := make(chan struct{})
			wg.Go(func() { <-start; joined = join() })
			wg.Go(func() { <-start; bid = w.srv.Halls.Bid(22, cl, "Attacker", 21_000_000) })
			close(start)
			wg.Wait()
			if placed := bid == clanhall.BidPlaced; joined == placed {
				t.Fatalf("%s, round %d: joined = %v, bid = %v, want exactly one", name, round, joined, bid)
			}
			if got := w.srv.Halls.BidAt(besiegersClanID) != 0; got == slices.Contains(w.siege.Attackers(), besiegersClanID) {
				t.Fatalf("%s, round %d: bidding = %v, attackers = %#x, want exactly one", name, round, got, w.siege.Attackers())
			}
			w.siege.Unregister(besiegersClanID)
			w.srv.Halls.CancelBid(cl)
		}
	}
}

// TestHallSiegeStepsAgainstTheHalls runs Devastated Castle's siege steps
// against registrations, bids and readers. Nothing deadlocks; a closed
// registration is never read with the hall freed and the registrations
// still open; and what is stored in the end is what the halls hold.
func TestHallSiegeStepsAgainstTheHalls(t *testing.T) {
	t.Parallel()
	w := bootHallSiege(t, hallSiegeSetup{owned: true, seed: moonstoneAuction()})
	w.script.winner.Store(holdersClanID)
	cl, ok := w.srv.Clans.Table().Get(besiegersClanID)
	if !ok {
		t.Fatal("no Besiegers")
	}
	var (
		wg   sync.WaitGroup
		done atomic.Bool
		// closing is odd while the owned hall's registrations close.
		closing atomic.Int32
	)
	until := func(f func()) {
		wg.Go(func() {
			for !done.Load() {
				f()
			}
		})
	}
	until(func() {
		w.siege.Register(cl)
		w.siege.Unregister(besiegersClanID)
	})
	until(func() {
		w.srv.Halls.Bid(22, cl, "Attacker", 21_000_000)
		w.srv.Halls.CancelBid(cl)
	})
	until(func() {
		round := closing.Load()
		owner, open := w.siege.OwnerID(), w.siege.Registering()
		if round%2 == 1 && owner == 0 && open && closing.Load() == round {
			t.Error("the hall read freed with its registrations still open")
		}
	})
	for range 30 {
		closing.Add(1)
		w.siege.Instant()
		closing.Add(1)
		w.siege.SetMissionAccomplished(true)
		w.srv.Advance(t, 0)
		w.siege.End()
	}
	done.Store(true)
	wg.Wait()
	if owner := w.siege.OwnerID(); owner != holdersClanID {
		t.Fatalf("owner = %#x, want Holders", owner)
	}
	if owner, _, date := w.hallRow(t); owner != int64(holdersClanID) || date != w.siege.Date() {
		t.Fatalf("stored owner = %#x, date = %d, want Holders and %d", owner, date, w.siege.Date())
	}
	if got, want := w.storedAttackers(t, devastatedCastle), w.siege.Attackers(); !slices.Equal(got, want) {
		t.Fatalf("stored attackers = %#x, want %#x", got, want)
	}
}
