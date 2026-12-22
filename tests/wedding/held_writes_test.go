package wedding

import (
	"context"
	"testing"

	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
)

// TestFailedCoupleDropIsHeld pins #5734 for a divorce: a delete the
// database fails is run again until it lands, and the couple's id is given
// back only then, so no new couple can take it while its row stands.
func TestFailedCoupleDropIsHeld(t *testing.T) {
	c := bootChapel(t, defaultChapel())
	store := gamesql.NewCoupleStore(c.srv.DB)
	stored := func() int {
		t.Helper()
		c.srv.FlushPersistence(t)
		couples, err := store.Load(context.Background())
		if err != nil {
			t.Fatalf("load couples: %v", err)
		}
		return len(couples)
	}
	c.talk(t, c.alice)
	c.bypass(t, c.alice, "AskWedding Bobby")
	drainFrames(t, c.bobby)
	answer(t, c.bobby, true)
	drainFrames(t, c.alice)
	drainFrames(t, c.bobby)
	if stored() != 1 {
		t.Fatal("Alice and Bobby did not marry")
	}
	inUse := c.srv.ObjectIDsInUse()

	if _, err := c.srv.DB.ExecContext(context.Background(), "CREATE TRIGGER held_couple_drop BEFORE DELETE ON mods_wedding FOR EACH ROW SIGNAL SQLSTATE '45000'"); err != nil {
		t.Fatalf("create trigger: %v", err)
	}
	drop := func() {
		if _, err := c.srv.DB.ExecContext(context.Background(), "DROP TRIGGER IF EXISTS held_couple_drop"); err != nil {
			t.Errorf("drop trigger: %v", err)
		}
	}
	t.Cleanup(drop)
	c.talk(t, c.bobby)
	c.bypass(t, c.bobby, "Divorce")
	drainFrames(t, c.alice)
	if got := stored(); got != 1 {
		t.Fatalf("couples while the delete fails = %d, want 1", got)
	}
	if got := c.srv.ObjectIDsInUse(); got != inUse {
		t.Fatalf("object ids in use while the delete fails = %d, want %d", got, inUse)
	}

	drop()
	c.srv.RetryHeldWrites(t)
	if got := stored(); got != 0 {
		t.Fatalf("couples after the retry = %d, want 0", got)
	}
	if got := c.srv.ObjectIDsInUse(); got != inUse-1 {
		t.Fatalf("object ids in use after the retry = %d, want %d", got, inUse-1)
	}
}
