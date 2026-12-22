package clan

import (
	"context"
	"slices"
	"testing"
)

// wildBeastReserve is the other flag war hall beside the Bandit Stronghold.
const wildBeastReserve int32 = 63

// TestFlagWarRowRefusedByItsKeyHoldsNothing: a registration whose flag is
// taken already is given up, not held: no retry could store it, and every
// later flag war write would wait behind it (#5734).
func TestFlagWarRowRefusedByItsKeyHoldsNothing(t *testing.T) {
	t.Parallel()
	w := bootFlagWar(t, flagWarSetup{})
	if _, err := w.srv.DB.ExecContext(context.Background(), "INSERT INTO clanhall_flagwar_attackers VALUES (35, ?, 0, ?)", yellowFlagID, holdersClanID); err != nil {
		t.Fatalf("take the flag: %v", err)
	}
	w.siege.StoreFlagWarClan(besiegersClanID, yellowFlagID)
	if got, want := w.flagWarClans(t), []string{row(35, yellowFlagID, 0, int64(holdersClanID))}; !slices.Equal(got, want) {
		t.Fatalf("flag war clans = %v, want %v", got, want)
	}
	if got := w.srv.HeldWrites(); got != 0 {
		t.Fatalf("held writes = %d, want 0", got)
	}
}

// TestFlagWarNPCWaitsForAHeldRegistration: a clan's NPC is stored on its
// rows of every hall, so a pick made through one hall must not overtake the
// registration still held for another (#5734).
func TestFlagWarNPCWaitsForAHeldRegistration(t *testing.T) {
	t.Parallel()
	w := bootFlagWar(t, flagWarSetup{})
	other, ok := w.srv.Halls.Siege(wildBeastReserve)
	if !ok {
		t.Fatal("the Wild Beast Reserve has no siege")
	}
	exec := func(query string) {
		if _, err := w.srv.DB.ExecContext(context.Background(), query); err != nil {
			t.Fatal(err)
		}
	}
	exec("CREATE TRIGGER held_flagwar_clan BEFORE INSERT ON clanhall_flagwar_attackers FOR EACH ROW SIGNAL SQLSTATE '45000'")
	t.Cleanup(func() { exec("DROP TRIGGER IF EXISTS held_flagwar_clan") })
	other.StoreFlagWarClan(besiegersClanID, yellowFlagID)
	w.siege.StoreFlagWarNPC(besiegersClanID, ally1ID)
	w.srv.FlushPersistence(t)
	if w.srv.HeldWrites() == 0 {
		t.Fatal("the registration is not held")
	}
	exec("DROP TRIGGER held_flagwar_clan")
	w.srv.RetryHeldWrites(t)
	if got, want := w.flagWarClans(t), []string{row(int64(wildBeastReserve), yellowFlagID, ally1ID, int64(besiegersClanID))}; !slices.Equal(got, want) {
		t.Fatalf("flag war clans = %v, want %v", got, want)
	}
}
