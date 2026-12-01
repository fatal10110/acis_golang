package wedding

import (
	"context"
	"slices"
	"testing"

	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	"github.com/fatal10110/acis_golang/internal/gameserver/wedding"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
)

// TestCouplesWrittenAsMadeAndDissolved pins the couple write-through
// (#4706): a marriage's mods_wedding row is stored before the spouses pay,
// so it is there as soon as the answer is handled, with no lane drain or
// shutdown save; a divorce drops it once the lanes drain. The shutdown
// flush neither duplicates the couple nor puts back the dissolved one, and
// a server killed without it boots again with the couple married.
func TestCouplesWrittenAsMadeAndDissolved(t *testing.T) {
	c := bootChapel(t, defaultChapel())
	store := gamesql.NewCoupleStore(c.srv.DB)
	stored := func() []wedding.Couple {
		t.Helper()
		couples, err := store.Load(context.Background())
		if err != nil {
			t.Fatalf("load couples: %v", err)
		}
		return couples
	}
	marry := func() int32 {
		t.Helper()
		c.talk(t, c.alice)
		c.bypass(t, c.alice, "AskWedding Bobby")
		drainFrames(t, c.bobby)
		answer(t, c.bobby, true)
		drainFrames(t, c.alice)
		drainFrames(t, c.bobby)
		id := c.srv.Couples.CoupleID(c.aliceID)
		if id == 0 {
			t.Fatal("Alice and Bobby did not marry")
		}
		return id
	}

	first := marry()
	if got, want := stored(), []wedding.Couple{{ID: first, RequesterID: c.aliceID, PartnerID: c.bobbyID}}; !slices.Equal(got, want) {
		t.Fatalf("mods_wedding after the marriage = %+v, want %+v", got, want)
	}
	c.talk(t, c.bobby)
	c.bypass(t, c.bobby, "Divorce")
	drainFrames(t, c.alice)
	c.srv.FlushPersistence(t)
	if got := stored(); len(got) != 0 {
		t.Fatalf("mods_wedding after the divorce = %+v, want none", got)
	}

	second := marry()
	want := []wedding.Couple{{ID: second, RequesterID: c.aliceID, PartnerID: c.bobbyID}}
	if got := stored(); !slices.Equal(got, want) {
		t.Fatalf("mods_wedding after the second marriage = %+v, want %+v", got, want)
	}
	c.srv.SaveCouples(t)
	if got := stored(); !slices.Equal(got, want) {
		t.Fatalf("mods_wedding after the shutdown flush = %+v, want %+v", got, want)
	}

	c.srv.Halt(t)
	next := gameservertest.Boot(t, gameservertest.WithWantChars(1))
	if next.Couples.CoupleID(c.aliceID) != second || next.Couples.PartnerID(c.aliceID) != c.bobbyID {
		t.Fatal("the couple was not loaded after a killed server")
	}
}
