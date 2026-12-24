package admin

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
)

// TestAdminSetOwnNameOrder pins the order of a rename's steps where one
// client sees them all, a game master renaming itself (AdminEditChar.java
// admin_set name): the name is in the characters table and the name index by
// the time its UserInfo shows it, and the notice comes last.
func TestAdminSetOwnNameOrder(t *testing.T) {
	t.Parallel()
	srv, gmID := bootAdmin(t, adminLevel)
	gm := srv.Client
	enterWorld(t, gm)

	release := srv.HoldPersistenceLane(t, gmID)
	frames := append(exchange(t, gm, encodeBuildCmd("set name Renamed7")), settle(t, gm)...)
	assertOrder(t, "rename", frames, serverpackets.OpcodeUserInfo, serverpackets.OpcodeSystemMessage)
	if id, name := shownName(only(frames, serverpackets.OpcodeUserInfo)[0]); id != gmID || name != "Renamed7" {
		t.Fatalf("UserInfo = %d %q, want %d Renamed7", id, name, gmID)
	}
	assertTexts(t, messages(frames), "You successfully set your target's name to Renamed7.")
	if got := rowName(t, srv, gmID); got != "Renamed7" {
		t.Fatalf("char_name when shown = %q, want Renamed7", got)
	}
	if p, ok := srv.State.PlayerByName("Renamed7"); !ok || p.ObjectID() != gmID {
		t.Fatal("the game master is not found by its new name")
	}
	release()
}
