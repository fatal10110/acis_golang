package admin

import (
	"context"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/dbtest"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
)

// storedHolder reads what the database holds of Zariche's former holder: its
// karma and PK kills, the weapons in its items and the cursed_weapons rows.
func storedHolder(t *testing.T, srv *gameservertest.Server, id int32) (karma, pk, weapons, rows int32) {
	t.Helper()
	if err := srv.DB.QueryRowContext(context.Background(), `SELECT karma, pkkills,
		(SELECT COUNT(*) FROM items WHERE owner_id = obj_Id AND item_id = ?), (SELECT COUNT(*) FROM cursed_weapons)
		FROM characters WHERE obj_Id = ?`, zaricheID, id).Scan(&karma, &pk, &weapons, &rows); err != nil {
		t.Fatalf("read holder: %v", err)
	}
	return karma, pk, weapons, rows
}

// TestHeldCursedEndLandsBehindTheHeldLogoutSave pins #5734 for the cursed
// weapons: with the database down a holder's logout save is held, then the
// weapon ends. Once the database is back both land, the logout save first and
// whole, and the holder's karma and PK kills are the ones it had before the
// weapon.
func TestHeldCursedEndLandsBehindTheHeldLogoutSave(t *testing.T) {
	t.Parallel()
	fault := &dbtest.Fault{}
	srv, _ := bootCursedAdmin(t, 0, gameservertest.WithDBFault(fault))
	gm := srv.Client
	enterWorld(t, gm)
	holderID := seedOfflineHolder(t, srv, cursedBase.Add(70*time.Hour))
	holder := srv.DialClient(t, "player2", 1)
	burst(t, holder)
	drain(t, gm)

	fault.Arm()
	holder.Send(encodeLogout())
	leftWorld(t, srv, "Gone")
	srv.FlushPersistence(t)
	drain(t, gm)
	exchange(t, gm, encodeBuildCmd("cw remove 8190"))
	srv.FlushPersistence(t)
	if _, held := srv.CharacterSaves.Held(holderID); !held || srv.HeldWrites() < 2 {
		t.Fatalf("logout save held %v, held writes %d; want it kept with the row's delete and the release", held, srv.HeldWrites())
	}

	fault.Disarm()
	// The save's own retry lands first here; it is older than the release.
	srv.CharacterSaves.Retry()
	srv.FlushPersistence(t)
	srv.RetryHeldWrites(t)
	var online int32
	if err := srv.DB.QueryRow("SELECT online FROM characters WHERE obj_Id = ?", holderID).Scan(&online); err != nil || online != 0 {
		t.Fatalf("stored online = %d (%v), want the logout save's 0", online, err)
	}
	if karma, pk, weapons, rows := storedHolder(t, srv, holderID); karma != 100 || pk != 3 || weapons != 0 || rows != 0 || srv.HeldWrites() != 0 {
		t.Fatalf("stored karma %d pk %d weapons %d rows %d, held %d; want 100, 3, 0, 0, 0", karma, pk, weapons, rows, srv.HeldWrites())
	}
}

// TestHeldCursedReleaseKeepsNewerKarma: the release of a holder in the world
// is refused and held while the holder's karma goes on changing, and its
// logout save lands. The release lands after it and takes the weapon, but
// puts no older karma back.
func TestHeldCursedReleaseKeepsNewerKarma(t *testing.T) {
	t.Parallel()
	srv, _ := bootCursedAdmin(t, 0)
	gm := srv.Client
	enterWorld(t, gm)
	holderID := seedOfflineHolder(t, srv, cursedBase.Add(70*time.Hour))
	holder := srv.DialClient(t, "player2", 1)
	burst(t, holder)
	drain(t, gm)

	ctx := context.Background()
	if _, err := srv.DB.ExecContext(ctx, "CREATE TRIGGER held_cursed_item BEFORE DELETE ON items FOR EACH ROW SIGNAL SQLSTATE '45000'"); err != nil {
		t.Fatal(err)
	}
	exchange(t, gm, encodeBuildCmd("cw remove 8190"))
	srv.FlushPersistence(t)
	if got := srv.HeldWrites(); got != 1 {
		t.Fatalf("held writes = %d, want the release", got)
	}
	tracked, ok := srv.State.PlayerByName("Gone")
	if !ok {
		t.Fatal("the holder left the world")
	}
	done := make(chan struct{})
	srv.PlayerQueue(t, holderID).Post(func() {
		tracked.(player.CharacterHolder).PlayerCharacter().SetKarma(250)
		close(done)
	})
	<-done
	holder.Send(encodeLogout())
	leftWorld(t, srv, "Gone")
	srv.FlushPersistence(t)
	// The logout's skill state waits behind the release.
	if karma, _, weapons, _ := storedHolder(t, srv, holderID); karma != 250 || weapons != 1 || srv.HeldWrites() != 2 {
		t.Fatalf("after the logout: karma %d weapons %d held %d, want 250, 1, 2", karma, weapons, srv.HeldWrites())
	}

	if _, err := srv.DB.ExecContext(ctx, "DROP TRIGGER held_cursed_item"); err != nil {
		t.Fatal(err)
	}
	srv.RetryHeldWrites(t)
	if karma, pk, weapons, _ := storedHolder(t, srv, holderID); karma != 250 || pk != 3 || weapons != 0 || srv.HeldWrites() != 0 {
		t.Fatalf("stored karma %d pk %d weapons %d held %d, want 250, 3, 0, 0", karma, pk, weapons, srv.HeldWrites())
	}
}
