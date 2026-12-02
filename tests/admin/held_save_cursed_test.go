package admin

import (
	"context"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/dbtest"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
)

// TestOfflineCursedEndOutlivesAHeldLogoutSave has Zariche's holder log in
// and out with its logout save failing, so the save, which carries the
// weapon's karma, is held for a retry, then ends the weapon with the holder
// out of the world. The held save is written ahead of the holder's release
// and dropped, so the retry that follows cannot put the weapon's karma back
// over the karma and PK kills the release gave back.
func TestOfflineCursedEndOutlivesAHeldLogoutSave(t *testing.T) {
	t.Parallel()
	fault := &dbtest.Fault{}
	srv, _ := bootCursedAdmin(t, 0, gameservertest.WithDBFault(fault))
	gm := srv.Client
	enterWorld(t, gm)
	holderID := seedOfflineHolder(t, srv, cursedBase.Add(70*time.Hour))
	holder := srv.DialClient(t, "player2", 1)
	burst(t, holder)
	drain(t, gm)

	fault.FailNth("z = ?, online = ?, lastAccess = ?", 1)
	holder.Send(encodeLogout())
	leftWorld(t, srv, "Gone")
	srv.FlushPersistence(t)
	drain(t, gm)
	if _, held := srv.CharacterSaves.Held(holderID); !held {
		t.Fatal("precondition failed: the logout save is not held for a retry")
	}

	exchange(t, gm, encodeBuildCmd("cw remove 8190"))
	srv.FlushPersistence(t)
	if _, held := srv.CharacterSaves.Held(holderID); held {
		t.Fatal("held save outlived the release of the stored holder")
	}
	srv.CharacterSaves.Retry()
	srv.FlushPersistence(t)

	var karma, pk, online int32
	if err := srv.DB.QueryRowContext(context.Background(), "SELECT karma, pkkills, online FROM characters WHERE obj_Id = ?", holderID).Scan(&karma, &pk, &online); err != nil {
		t.Fatalf("read holder: %v", err)
	}
	if karma != 100 || pk != 3 || online != 0 {
		t.Fatalf("stored karma %d pk %d online %d, want 100, 3, 0", karma, pk, online)
	}
}
