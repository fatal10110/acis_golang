package npcs

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/fatal10110/acis_golang/internal/dbtest"
	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameserver/schemebuffer"
	"github.com/fatal10110/acis_golang/internal/gameserver/social/relation"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/shared/network/clientpackets"
	"github.com/fatal10110/acis_golang/shared/wire"
)

const schemeWriteLog = "scheme buffer: failed to save schemes"

// scheme sends a scheme buffer command and waits for its write.
func (w *folkWorld) scheme(t *testing.T, f *npc.Folk, command string) {
	t.Helper()
	if frames := w.bypass(t, npcCommand(f, command)); len(frames) == 0 {
		t.Fatalf("%s: no answer", command)
	}
	w.srv.FlushPersistence(t)
}

// openSchemes opens the buffer's schemes page, whose links and form the
// scheme commands come from.
func (w *folkWorld) openSchemes(t *testing.T, f *npc.Folk) {
	t.Helper()
	w.talkTo(t, f)
	w.scheme(t, f, "support")
}

// assertSchemeWritesLogged checks how often the server logged a failed
// scheme write.
func (w *folkWorld) assertSchemeWritesLogged(t *testing.T, want int) {
	t.Helper()
	if got := strings.Count(w.srv.LogText(), schemeWriteLog); got != want {
		t.Fatalf("failed attempts logged = %d, want %d:\n%s", got, want, w.srv.LogText())
	}
}

// emptySchemes is the stored rows of w's player's empty schemes names.
func (w *folkWorld) emptySchemes(names ...string) []schemebuffer.Row {
	rows := make([]schemebuffer.Row, len(names))
	for i, name := range names {
		rows[i] = schemebuffer.Row{OwnerID: w.player, Name: name}
	}
	return rows
}

// TestSchemeWriteRetriesAFailedTransaction pins that schemes the database
// fails once are written again: a refused replacement and a refused row.
// Running the write twice leaves the same rows.
func TestSchemeWriteRetriesAFailedTransaction(t *testing.T) {
	t.Parallel()
	fault := &dbtest.Fault{}
	w, f := schemeBufferWorld(t, nil, 0, storedSchemeBuffer(t), gameservertest.WithDBFault(fault), gameservertest.WithCapturedLog())
	w.openSchemes(t, f)

	fault.FailNth("DELETE FROM buffer_schemes WHERE object_id", 1)
	w.scheme(t, f, "createscheme Fight")
	assertStoredSchemes(t, w, w.emptySchemes("Fight"))
	w.assertSchemeWritesLogged(t, 1)

	fault.FailNth("INSERT INTO buffer_schemes", 1)
	w.scheme(t, f, "createscheme Tank")
	want := w.emptySchemes("Fight", "Tank")
	assertStoredSchemes(t, w, want)
	w.assertSchemeWritesLogged(t, 2)

	store := gamesql.NewBufferSchemeStore(w.srv.DB)
	for range 2 {
		if err := store.SaveOwner(context.Background(), w.player, want); err != nil {
			t.Fatalf("save again: %v", err)
		}
	}
	assertStoredSchemes(t, w, want)
}

// TestFailingSchemeWriteIsHeld pins that schemes the database keeps failing
// are written three times and logged, and that the player's next write lands
// after them.
func TestFailingSchemeWriteIsHeld(t *testing.T) {
	t.Parallel()
	fault := &dbtest.Fault{}
	w, f := schemeBufferWorld(t, nil, 0, storedSchemeBuffer(t), gameservertest.WithDBFault(fault), gameservertest.WithCapturedLog())
	w.openSchemes(t, f)

	fault.Arm()
	w.scheme(t, f, "createscheme Fight")
	fault.Disarm()
	w.assertSchemeWritesLogged(t, 3)
	assertStoredSchemes(t, w, nil)

	w.scheme(t, f, "createscheme Tank")
	assertStoredSchemes(t, w, w.emptySchemes("Fight", "Tank"))
	w.assertSchemeWritesLogged(t, 3)
}

// TestRefusedSchemeNameHoldsNothing gives a player two schemes whose names
// differ only by an accent, which the table's collation reads as one key. The
// second row is left out without being retried or held, so the player's
// later writes, a block and another scheme, are stored on the healthy
// database.
func TestRefusedSchemeNameHoldsNothing(t *testing.T) {
	t.Parallel()
	w, f := schemeBufferWorld(t, nil, 0, storedSchemeBuffer(t), gameservertest.WithCapturedLog())
	blocked := w.srv.SeedCharacterFor(t, "player2", "Bobby", 1, 0).ID
	w.openSchemes(t, f)

	w.scheme(t, f, "createscheme cafe")
	w.scheme(t, f, "createscheme café")
	if got := w.srv.HeldWrites(); got != 0 {
		t.Fatalf("held writes = %d, want 0:\n%s", got, w.srv.LogText())
	}
	assertStoredSchemes(t, w, w.emptySchemes("cafe"))
	w.assertSchemeWritesLogged(t, 0)
	if log := w.srv.LogText(); !strings.Contains(log, "saved without the refused schemes") {
		t.Fatalf("server log lacks the scheme left out:\n%s", log)
	}

	block := wire.NewPacketWriter(clientpackets.OpcodeRequestBlock)
	block.WriteInt32(clientpackets.BlockAdd)
	block.WriteString("Bobby")
	w.c.Send(block.Bytes())
	drainFrames(t, w.c)
	w.srv.FlushPersistence(t)
	rows, err := gamesql.NewRelationStore(w.srv.DB).Load(context.Background())
	if err != nil {
		t.Fatalf("load relations: %v", err)
	}
	if !relation.NewManager(rows).IsBlocked(w.player, blocked) {
		t.Fatalf("stored relations = %+v, want the block", rows)
	}
	w.scheme(t, f, "createscheme Tank")
	assertStoredSchemes(t, w, w.emptySchemes("cafe", "Tank"))
}

// TestSchemeWriteOutlastsAStalledRow pins that a scheme a loaded database
// holds for 2.5 s is stored by its first attempt.
func TestSchemeWriteOutlastsAStalledRow(t *testing.T) {
	t.Parallel()
	w, f := schemeBufferWorld(t, nil, 0, storedSchemeBuffer(t), gameservertest.WithCapturedLog())
	const trigger = "buffer_schemes_stalled_row"
	if _, err := w.srv.DB.ExecContext(context.Background(),
		"CREATE TRIGGER "+trigger+" BEFORE INSERT ON buffer_schemes FOR EACH ROW SET @slept = SLEEP(2.5)"); err != nil {
		t.Fatalf("create trigger: %v", err)
	}
	t.Cleanup(func() {
		if _, err := w.srv.DB.ExecContext(context.Background(), "DROP TRIGGER IF EXISTS "+trigger); err != nil {
			t.Errorf("drop trigger: %v", err)
		}
	})
	w.openSchemes(t, f)

	w.scheme(t, f, "createscheme Fight")
	assertStoredSchemes(t, w, w.emptySchemes("Fight"))
	w.assertSchemeWritesLogged(t, 0)
}

// TestSchemesListIgnoringCase pins the order the schemes page lists names in:
// ignoring case, as lower-case text, so '_' sorts before every letter of
// either case. A name differing only in case is the same scheme.
func TestSchemesListIgnoringCase(t *testing.T) {
	t.Parallel()
	buffer := schemebuffer.New(schemebuffer.Config{MaxSchemes: 5, StaticCost: -1}, schemeBufferBuffs(t), schemeBufferSkills(t))
	w, f := schemeBufferWorld(t, buffer, 0)
	w.openSchemes(t, f)
	var page string
	for _, command := range []string{"createscheme Zed", "createscheme xA", "createscheme _mid", "createscheme x_"} {
		page = schemePageOf(t, w.bypass(t, npcCommand(f, command)))
	}
	assertFrames(t, "createscheme zED", w.bypass(t, npcCommand(f, "createscheme zED")),
		noticeFrame("The scheme name already exists."), []byte{serverpackets.OpcodeActionFailed})

	var names []string
	for _, row := range buffer.Rows() {
		names = append(names, row.Name)
	}
	if want := []string{"_mid", "x_", "xA", "Zed"}; !slices.Equal(names, want) {
		t.Fatalf("schemes = %q, want %q", names, want)
	}
	last := -1
	for _, name := range names {
		at := strings.Index(page, `<font color="LEVEL">`+name+` [`)
		if at <= last {
			t.Fatalf("page does not list %q after the names before it:\n%s", name, page)
		}
		last = at
	}
}
