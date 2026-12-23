package admin

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/internal/testsupport"
	"github.com/fatal10110/acis_golang/shared/network/clientpackets"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// accessHeldText answers an offline access level of Player that is held.
const accessHeldText = "Player's access level could not be stored yet; it is retried until it is."

// TestHeldOfflineEditsLandInOrder pins #5734 for a GM's edits of a character
// out of the game: a jail and access levels the database refuses are kept, the
// character is not selected without them, and they land in the order given.
func TestHeldOfflineEditsLandInOrder(t *testing.T) {
	t.Parallel()
	srv, _ := bootAdmin(t, adminLevel,
		gameservertest.WithHTMLPages(punishPages(t)),
		gameservertest.WithZones(shippedJailZones(t)),
		gameservertest.WithReuseDelays(0, 0))
	gm := srv.Client
	enterWorld(t, gm)
	ch := srv.SeedCharacterFor(t, "player2", "Player", 1, 0)
	user := srv.DialClient(t, "player2", 1)

	allow := srv.RefuseWrites(t, "characters", "UPDATE")
	assertTexts(t, exchange(t, gm, encodeBuildCmd("jail Player 10")), "Player has been jailed for 10 minutes.")
	srv.RequireHeld(t, 1)
	for i, level := range []string{"3", "1"} {
		release := srv.HoldPersistenceLane(t, ch.ID)
		assertTexts(t, exchange(t, gm, encodeBuildCmd("set access Player "+level)), "Player's access level is now set to "+level+".")
		release()
		srv.RequireHeld(t, 2+i)
		assertTexts(t, srv.ReadQueued(t, gm), accessHeldText)
	}

	user.Send(encodeSelectSlot0())
	if got := user.Read(); got[0] != serverpackets.OpcodeCharSelectInfo {
		t.Fatalf("selection while the jail is held = %#x, want the character list", got[0])
	}
	if level, _ := storedPunishment(t, srv, ch.ID); level != 0 {
		t.Fatalf("stored punishment while refused = %d, want none", level)
	}

	allow()
	srv.RetryHeldWrites(t)
	srv.RequireHeld(t, 0)
	if level, timer := storedPunishment(t, srv, ch.ID); level != punishJail || timer != 600000 {
		t.Fatalf("stored punishment = %d/%d, want jail/600000", level, timer)
	}
	if at := storedPosition(t, srv, ch.ID); at != jailAt {
		t.Fatalf("stored position = %v, want the jail %v", at, jailAt)
	}
	if got := readAccessLevel(t, srv, ch.ID); got != 1 {
		t.Fatalf("stored access level = %d, want the newer 1", got)
	}
}

// TestRefusedOfflineAccessIsAnswered: an offline access level that is held is
// answered, once, and still lands later, whether its own statement is refused
// or the held logout save it waits for.
func TestRefusedOfflineAccessIsAnswered(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name     string
		heldSave bool
	}{{"its own statement", false}, {"the held logout save", true}} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			testRefusedOfflineAccess(t, tc.heldSave)
		})
	}
}

func testRefusedOfflineAccess(t *testing.T, heldSave bool) {
	srv, _ := bootAdmin(t, adminLevel)
	gm := srv.Client
	enterWorld(t, gm)
	ch := srv.SeedCharacterFor(t, "player2", "Player", 1, 0)
	var user *testsupport.ScriptedClient
	if heldSave {
		user = srv.DialClient(t, "player2", 1)
		burst(t, user)
		drain(t, gm)
	}

	allow := srv.RefuseWrites(t, "characters", "UPDATE")
	if heldSave {
		user.Send(encodeLogout())
		leftWorld(t, srv, "Player")
		srv.RequireHeld(t, 0)
		if _, held := srv.CharacterSaves.Held(ch.ID); !held {
			t.Fatal("precondition failed: the logout save is not held")
		}
		drain(t, gm)
	}
	release := srv.HoldPersistenceLane(t, ch.ID)
	assertTexts(t, exchange(t, gm, encodeBuildCmd("set access Player 3")), "Player's access level is now set to 3.")
	release()
	srv.RequireHeld(t, 1)
	assertTexts(t, srv.ReadQueued(t, gm), accessHeldText)
	allow()
	srv.RetryHeldWrites(t)
	if got := srv.ReadQueued(t, gm); len(got) != 0 {
		t.Fatalf("the landed level sent %x, want nothing", got)
	}
	if got := readAccessLevel(t, srv, ch.ID); got != 3 {
		t.Fatalf("stored access level = %d, want 3", got)
	}
}

// TestHeldNobleKeepsANewerSave: a noblesse status held while a newer save of
// the character lands leaves the status that save stored.
func TestHeldNobleKeepsANewerSave(t *testing.T) {
	t.Parallel()
	srv, gmID := bootAdmin(t, adminLevel)
	gm := srv.Client
	enterWorld(t, gm)

	// An older refused write keeps the status waiting while saves land.
	allow := srv.RefuseWrites(t, "character_shortcuts", "INSERT")
	reg := wire.NewPacketWriter(clientpackets.OpcodeRequestShortCutReg)
	reg.WriteInt32(int32(serverpackets.ShortcutAction))
	reg.WriteInt32(3)
	reg.WriteInt32(5)
	reg.WriteInt32(1)
	exchange(t, gm, reg.Bytes())
	exchange(t, gm, encodeBuildCmd("set noble"))
	srv.RequireHeld(t, 2)
	obj, ok := srv.State.Player(gmID)
	if !ok {
		t.Fatal("GM not in the world")
	}
	obj.(interface{ SetNoble(bool) }).SetNoble(false)
	srv.TickAutosave(t)
	allow()
	srv.RetryHeldWrites(t)
	srv.RequireHeld(t, 0)
	var noble int
	if err := srv.DB.QueryRow("SELECT nobless FROM characters WHERE obj_Id = ?", gmID).Scan(&noble); err != nil {
		t.Fatal(err)
	}
	if noble != 0 {
		t.Fatalf("stored nobless = %d, want the newer save's 0", noble)
	}
}
