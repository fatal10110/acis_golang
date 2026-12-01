package admin

import (
	"context"
	"testing"

	"github.com/fatal10110/acis_golang/internal/dbtest"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
)

// TestOfflineJailOutlivesAHeldLogoutSave fails Player's logout save, so it
// is held for a retry, then jails Player offline. The held save is written
// ahead of the jail and dropped, so the retry tick that follows cannot move
// the jailed character back out to where it logged out.
func TestOfflineJailOutlivesAHeldLogoutSave(t *testing.T) {
	t.Parallel()
	fault := &dbtest.Fault{}
	srv, _ := bootAdmin(t, adminLevel,
		gameservertest.WithHTMLPages(punishPages(t)),
		gameservertest.WithZones(shippedJailZones(t)),
		gameservertest.WithDBFault(fault))
	gm := srv.Client
	enterWorld(t, gm)
	ch := srv.SeedCharacterFor(t, "player2", "Player", 1, 0)
	user := srv.DialClient(t, "player2", 1)
	burst(t, user)
	drain(t, gm)

	fault.FailNth("z = ?, online = ?, lastAccess = ?", 1)
	user.Send(encodeLogout())
	leftWorld(t, srv, "Player")
	srv.FlushPersistence(t)
	drain(t, gm)
	if _, held := srv.CharacterSaves.Held(ch.ID); !held {
		t.Fatal("precondition failed: the logout save is not held for a retry")
	}

	assertTexts(t, exchange(t, gm, encodeBuildCmd("jail Player 10")), "Player has been jailed for 10 minutes.")
	srv.FlushPersistence(t)
	if _, held := srv.CharacterSaves.Held(ch.ID); held {
		t.Fatal("held save outlived an edit of the stored row")
	}
	srv.CharacterSaves.Retry()
	srv.FlushPersistence(t)

	if level, timer := storedPunishment(t, srv, ch.ID); level != punishJail || timer != 600000 {
		t.Fatalf("stored punishment = %d/%d, want jail/600000", level, timer)
	}
	if at := storedPosition(t, srv, ch.ID); at != jailAt {
		t.Fatalf("stored position = %v, want the jail %v", at, jailAt)
	}
	var online int
	if err := srv.DB.QueryRowContext(context.Background(), "SELECT online FROM characters WHERE obj_Id = ?", ch.ID).Scan(&online); err != nil {
		t.Fatalf("read online mark: %v", err)
	}
	if online != 0 {
		t.Fatalf("stored online = %d, want 0: the held save was not written ahead of the jail", online)
	}
}
