package npcs

import (
	"bytes"
	"context"
	"strconv"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/network/clientpackets"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// TestClassChangeWaitsForHeldWrites pins #5734 for a class change: while a
// shortcut of the subclass played is held, replacing that subclass or leaving
// it changes no class and answers with the closing ActionFailed, a switch
// behind the UserInfo of the effects it stops first. Once the
// database is back the replace runs the held write before it clears the slot,
// so the subclass that takes the slot gets none of the old one's shortcuts.
func TestClassChangeWaitsForHeldWrites(t *testing.T) {
	w := bootSubclassWorld(t)
	w.addSpellhowler(t)
	before := w.character(t)
	level, exp, sp := before.Level(), before.ProgressionValues().Exp, before.ProgressionValues().SP

	allow := w.srv.RefuseWrites(t, "character_shortcuts", "INSERT")
	reg := wire.NewPacketWriter(clientpackets.OpcodeRequestShortCutReg)
	reg.WriteInt32(int32(serverpackets.ShortcutAction))
	reg.WriteInt32(3)
	reg.WriteInt32(5)
	reg.WriteInt32(1)
	w.c.Send(reg.Bytes())
	if reply := w.c.Read(); reply[0] != serverpackets.OpcodeShortCutRegister {
		t.Fatalf("register opcode = %#x, want ShortCutRegister", reply[0])
	}
	w.srv.RequireHeld(t, 1)

	replace := func() [][]byte {
		w.openMenu(t)
		w.command(t, "Subclass 3")
		w.command(t, "Subclass 6 1")
		return w.command(t, "Subclass 7 1 "+strconv.Itoa(phantomSummoner))
	}
	for _, tc := range []struct {
		name   string
		change func() [][]byte
		want   []byte
	}{
		{"switch", func() [][]byte { return w.changeTo(t, 0) }, []byte{serverpackets.OpcodeUserInfo, serverpackets.OpcodeActionFailed}},
		{"replace", replace, []byte{serverpackets.OpcodeActionFailed}},
	} {
		name, change := tc.name, tc.change
		if got := opcodes(change()); !bytes.Equal(got, tc.want) {
			t.Fatalf("%s over a held write = %x, want %x", name, got, tc.want)
		}
		c := w.character(t)
		if subs := c.Subclasses(); c.ClassIndex() != 1 || len(subs) != 1 || subs[0].ClassID != spellhowler {
			t.Fatalf("after the refused %s: index %d, subclasses %+v; want Spellhowler played in slot 1", name, c.ClassIndex(), subs)
		}
		if got := c.ProgressionValues(); c.Level() != level || got.Exp != exp || got.SP != sp {
			t.Fatalf("after the refused %s: level %d exp %d sp %d, want %d/%d/%d", name, c.Level(), got.Exp, got.SP, level, exp, sp)
		}
	}
	w.srv.RequireHeld(t, 1)

	allow()
	replace()
	w.srv.RetryHeldWrites(t)
	w.srv.RequireHeld(t, 0)
	if c := w.character(t); c.ClassIndex() != 1 || c.ClassID() != phantomSummoner {
		t.Fatalf("class after the replace = index %d class %d, want slot 1 class %d", c.ClassIndex(), c.ClassID(), phantomSummoner)
	}
	rows, err := w.srv.Shortcuts.ListByOwner(context.Background(), w.player, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 0 {
		t.Fatalf("shortcuts of the new subclass = %+v, want none of the replaced one's", rows)
	}
}
