package character

import (
	"context"
	"errors"
	"slices"
	"testing"

	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/shortcut"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/shared/network/clientpackets"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// bootHeldShortcuts enters the world as the sole character while the database
// refuses its shortcut rows, and puts action 5 in slot 2 of page 1. allow
// lets the rows through again.
func bootHeldShortcuts(t *testing.T, opts ...gameservertest.Option) (srv *gameservertest.Server, objID int32, allow func()) {
	t.Helper()
	srv = gameservertest.Boot(t, append([]gameservertest.Option{
		gameservertest.WithCharacter("Newbie", 1, 0),
		gameservertest.WithWantChars(1),
		gameservertest.WithReuseDelays(0, 0),
	}, opts...)...)
	enterSlot0(t, srv)
	allow = srv.RefuseWrites(t, "character_shortcuts", "INSERT", "UPDATE", "DELETE")
	registerAction(t, srv, 5)
	srv.RequireHeld(t, 1)
	return srv, srv.SoleObjectID(t), allow
}

// enterSlot0 selects the first character, enters the world and returns the
// shortcuts its bar starts with.
func enterSlot0(t *testing.T, srv *gameservertest.Server) []shortCutInitEntry {
	t.Helper()
	c := srv.Client
	c.Send(encodeRequestGameStart(0))
	readUntil(t, c, serverpackets.OpcodeCharSelected)
	c.Send(encodeEnterWorld())
	frames := readEnterWorldBurst(t, c)
	drainQuiet(t, c)
	return parseShortCutInit(t, frames[11])
}

// registerAction puts action id in slot 2 of page 1.
func registerAction(t *testing.T, srv *gameservertest.Server, id int32) {
	t.Helper()
	srv.Client.Send(encodeRequestShortCutReg(int32(serverpackets.ShortcutAction), wireShortcutSlot(1, 2), id, 1))
	expectNextOpcode(t, srv.Client, serverpackets.OpcodeShortCutRegister, "ShortCutRegister")
}

// toCharacterSelect takes the character back to character select.
func toCharacterSelect(t *testing.T, srv *gameservertest.Server) {
	t.Helper()
	srv.Client.Send(wire.NewPacketWriter(clientpackets.OpcodeRequestRestart).Bytes())
	readUntil(t, srv.Client, serverpackets.OpcodeRestartResponse)
	readUntil(t, srv.Client, serverpackets.OpcodeCharSelectInfo)
	srv.FlushPersistence(t)
}

// storedActions lists the action ids of objID's stored shortcuts.
func storedActions(t *testing.T, srv *gameservertest.Server, objID int32) []int32 {
	t.Helper()
	rows, err := srv.Shortcuts.ListByOwner(context.Background(), objID, 0)
	if err != nil {
		t.Fatalf("list shortcuts: %v", err)
	}
	ids := []int32{}
	for _, sc := range rows {
		if sc.Type == shortcut.Action {
			ids = append(ids, sc.ID)
		}
	}
	return ids
}

// TestHeldShortcutsLandInOrder pins #5734 for the shortcut bar: rows the
// database refuses are kept, land in the order they were made, and at the
// shutdown at the latest.
func TestHeldShortcutsLandInOrder(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		land func(*gameservertest.Server)
	}{
		{"on a retry", func(srv *gameservertest.Server) { srv.RetryHeldWrites(t) }},
		{"at shutdown", func(srv *gameservertest.Server) { srv.Shutdown(t) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			srv, objID, allow := bootHeldShortcuts(t)
			srv.Client.Send(encodeRequestShortCutDel(wireShortcutSlot(1, 2)))
			expectNextOpcode(t, srv.Client, serverpackets.OpcodeShortCutDelete, "ShortCutDelete")
			registerAction(t, srv, 7)
			srv.RequireHeld(t, 3)

			allow()
			tc.land(srv)
			if got := storedActions(t, srv, objID); !slices.Equal(got, []int32{7}) {
				t.Fatalf("stored actions = %v, want the newest, 7, alone", got)
			}
		})
	}
}

// TestUnstorableShortcutsAreNotHeld: a client can register a negative slot or
// action id, which the columns refuse for good. It is answered and stays on
// the bar, but no row is held, so the character's later writes land and it can
// be selected again.
func TestUnstorableShortcutsAreNotHeld(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name     string
		slot, id int32
	}{
		{"action id", wireShortcutSlot(1, 2), -1},
		{"slot", -1, 5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			srv := gameservertest.Boot(t,
				gameservertest.WithCharacter("Newbie", 1, 0),
				gameservertest.WithWantChars(1),
				gameservertest.WithReuseDelays(0, 0))
			enterSlot0(t, srv)
			for range 3 {
				srv.Client.Send(encodeRequestShortCutReg(int32(serverpackets.ShortcutAction), tc.slot, tc.id, 1))
				reply := srv.Client.Read()
				if reply[0] != serverpackets.OpcodeShortCutRegister {
					t.Fatalf("reply opcode = %#x, want ShortCutRegister", reply[0])
				}
				r := wire.NewReader(reply[1:])
				r.ReadInt32() // type
				if slot, id := r.ReadInt32(), r.ReadInt32(); slot != tc.slot || id != tc.id {
					t.Fatalf("registered slot %d id %d, want slot %d id %d", slot, id, tc.slot, tc.id)
				}
			}
			srv.RequireHeld(t, 0)

			srv.Client.Send(encodeRequestShortCutReg(int32(serverpackets.ShortcutAction), wireShortcutSlot(1, 3), 7, 1))
			expectNextOpcode(t, srv.Client, serverpackets.OpcodeShortCutRegister, "ShortCutRegister")
			srv.RequireHeld(t, 0)
			if got := storedActions(t, srv, srv.SoleObjectID(t)); !slices.Contains(got, 7) || slices.Contains(got, tc.id) {
				t.Fatalf("stored actions = %v, want 7 and not %d", got, tc.id)
			}
			toCharacterSelect(t, srv)
			enterSlot0(t, srv)
		})
	}
}

// TestSelectionWaitsForHeldWrites: while a write of the character is held,
// its rows lack it, so a selection is refused with the character list; once
// the database is back, the selection itself writes it and restores it.
func TestSelectionWaitsForHeldWrites(t *testing.T) {
	t.Parallel()
	srv, _, allow := bootHeldShortcuts(t)
	toCharacterSelect(t, srv)

	srv.Client.Send(encodeRequestGameStart(0))
	expectNextOpcode(t, srv.Client, serverpackets.OpcodeCharSelectInfo, "CharSelectInfo (refused selection)")
	// The logout's skill state waits behind the shortcut.
	srv.RequireHeld(t, 2)

	allow()
	if e := findShortCut(enterSlot0(t, srv), serverpackets.ShortcutAction, 5); e == nil {
		t.Fatal("the shortcut held at the logout is missing after the relog")
	}
}

// TestHeldMemoReachesTheNextSession: a memo is what keeps a one-time reward
// from being given twice, so a set and an unset the database refuses are kept,
// and the next session reads them.
func TestHeldMemoReachesTheNextSession(t *testing.T) {
	t.Parallel()
	srv := gameservertest.Boot(t,
		gameservertest.WithCharacter("Newbie", 1, 0),
		gameservertest.WithWantChars(1),
		gameservertest.WithReuseDelays(0, 0),
	)
	enterSlot0(t, srv)
	c, _ := soleOnlineCharacter(t, srv)
	c.Memos().Set("old", "1")
	srv.FlushPersistence(t)

	allow := srv.RefuseWrites(t, "character_memo", "INSERT", "UPDATE", "DELETE")
	c.Memos().Set("reward", "1")
	c.Memos().Set("reward", "2")
	c.Memos().Unset("old")
	srv.RequireHeld(t, 3)
	toCharacterSelect(t, srv)
	srv.Client.Send(encodeRequestGameStart(0))
	expectNextOpcode(t, srv.Client, serverpackets.OpcodeCharSelectInfo, "CharSelectInfo (refused selection)")

	allow()
	enterSlot0(t, srv)
	c, _ = soleOnlineCharacter(t, srv)
	if got, ok := c.Memos().Get("reward"); !ok || got != "2" {
		t.Fatalf("reward memo of the next session = %q, %v; want the newer 2", got, ok)
	}
	if got, ok := c.Memos().Get("old"); ok {
		t.Fatalf("removed memo came back as %q", got)
	}
}

// TestDeletedCharacterGetsNoHeldRowBack: a character whose write is held is
// not deleted for good before the write has landed, so no retry puts a row
// back behind the deletion.
func TestDeletedCharacterGetsNoHeldRowBack(t *testing.T) {
	t.Parallel()
	requireGone := func(t *testing.T, srv *gameservertest.Server, objID int32) {
		t.Helper()
		srv.RetryHeldWrites(t)
		srv.RequireHeld(t, 0)
		if _, err := srv.Chars.Get(context.Background(), objID); !errors.Is(err, gamesql.ErrCharacterNotFound) {
			t.Fatalf("character after the purge: err %v, want ErrCharacterNotFound", err)
		}
		if got := storedActions(t, srv, objID); len(got) != 0 {
			t.Fatalf("shortcuts of the deleted character = %v, want none", got)
		}
	}

	t.Run("deleted at once", func(t *testing.T) {
		t.Parallel()
		srv, objID, allow := bootHeldShortcuts(t, gameservertest.WithCharacterDeleteAfter(0))
		toCharacterSelect(t, srv)

		srv.Client.Send(encodeRequestCharacterDelete(0))
		fail := srv.Client.Read()
		if fail[0] != serverpackets.OpcodeCharDeleteFail || wire.NewReader(fail[1:]).ReadInt32() != int32(serverpackets.CharDeleteFailReasonDeletionFailed) {
			t.Fatalf("delete over a held write = %x, want CharDeleteFail (deletion failed)", fail)
		}
		frame := srv.Client.Read()
		if slots := decodeCharSelectInfo(t, frame); len(slots) != 1 {
			t.Fatalf("list after the failed delete = %+v, want the character kept", slots)
		}

		allow()
		srv.Client.Send(encodeRequestCharacterDelete(0))
		expectNextOpcode(t, srv.Client, serverpackets.OpcodeCharDeleteOk, "CharDeleteOk")
		expectNextOpcode(t, srv.Client, serverpackets.OpcodeCharSelectInfo, "CharSelectInfo")
		requireGone(t, srv, objID)
	})

	t.Run("deletion falls due", func(t *testing.T) {
		t.Parallel()
		srv, objID, allow := bootHeldShortcuts(t)
		toCharacterSelect(t, srv)
		if _, err := srv.DB.ExecContext(context.Background(), "UPDATE characters SET deletetime = 1 WHERE obj_Id = ?", objID); err != nil {
			t.Fatal(err)
		}

		// The refused selection answers with a fresh list, which leaves the
		// character out but keeps its rows.
		srv.Client.Send(encodeRequestGameStart(0))
		if slots := decodeCharSelectInfo(t, srv.Client.Read()); len(slots) != 0 {
			t.Fatalf("list past the deletion time = %+v, want no character", slots)
		}
		if _, err := srv.Chars.Get(context.Background(), objID); err != nil {
			t.Fatalf("character while its write is held: %v, want it kept", err)
		}

		allow()
		srv.DialClient(t, "player1", 0)
		requireGone(t, srv, objID)
	})
}
