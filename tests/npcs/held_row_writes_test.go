package npcs

import (
	"bytes"
	"context"
	"slices"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameserver/sevensigns"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/internal/testsupport/clientwire"
	"github.com/fatal10110/acis_golang/shared/model/henna"
	"github.com/fatal10110/acis_golang/shared/model/item"
	"github.com/fatal10110/acis_golang/shared/network/clientpackets"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// greaterSymbol is a shipped symbol open to Spellhowler: STR +1, CON -3, for
// 87000 adena.
const (
	greaterSymbol = 37
	greaterDye    = 4481
	greaterPrice  = 87000
)

// TestHeldHennasLandInOrder pins #5734 for the dyed symbols: a symbol
// drawn, deleted and another drawn into its slot while the database refuses
// the rows are kept and land in the order they were made.
func TestHeldHennasLandInOrder(t *testing.T) {
	t.Parallel()
	w := bootSymbolWorld(t, symbolStartAdena, map[int32]int32{dyeSTRCON: 10, dyeSTRDEX: 10})
	w.talkTo(t, w.spawnFolk(t, folkTemplate("SymbolMaker", symbolMakerID), 50))

	allow := w.srv.RefuseWrites(t, "character_hennas", "INSERT", "UPDATE", "DELETE")
	for _, step := range []struct {
		opcode byte
		symbol int32
	}{
		{clientpackets.OpcodeRequestHennaEquip, 1},
		{clientpackets.OpcodeRequestHennaUnequip, 1},
		{clientpackets.OpcodeRequestHennaEquip, 2},
	} {
		if _, ok := firstOpcode(w.send(t, encodeSymbolRequest(step.opcode, step.symbol)), serverpackets.OpcodeHennaInfo); !ok {
			t.Fatalf("request %#x of symbol %d changed no symbol", step.opcode, step.symbol)
		}
	}
	w.srv.RequireHeld(t, 3)
	if rows := w.savedHennas(t); len(rows) != 0 {
		t.Fatalf("saved hennas while refused = %+v, want none", rows)
	}

	allow()
	w.srv.RetryHeldWrites(t)
	w.srv.RequireHeld(t, 0)
	if rows := w.savedHennas(t); !slices.Equal(rows, []henna.Row{{Slot: 1, SymbolID: 2}}) {
		t.Fatalf("saved hennas after the retry = %+v, want symbol 2 alone in slot 1", rows)
	}
}

// TestClassChangeWaitsForAHeldHenna: a symbol row is keyed by the class index
// it was drawn on, so while one is held a class switch changes no class. Once
// the database is back the switch stores it first, on the class it was drawn
// on, and the way back restores it.
func TestClassChangeWaitsForAHeldHenna(t *testing.T) {
	dyes := append(dyeTemplates().All(), &item.Template{
		ID: greaterDye, Name: "Dye", Kind: item.KindEtcItem, Duration: -1, Stackable: true, EtcItem: &item.EtcItemDetail{},
	})
	w := bootSubclassWorldWith(t, func(srv *gameservertest.Server, objID int32) {
		srv.GiveItem(t, objID, item.AdenaID, greaterPrice)
		srv.GiveItem(t, objID, greaterDye, henna.DrawAmount)
	}, gameservertest.WithHennaTable(shippedHennas(t)), gameservertest.WithItemTemplates(item.NewTable(dyes)))
	w.addSpellhowler(t)

	allow := w.srv.RefuseWrites(t, "character_hennas", "INSERT")
	frames := w.send(t, encodeSymbolRequest(clientpackets.OpcodeRequestHennaEquip, greaterSymbol))
	if _, ok := firstOpcode(frames, serverpackets.OpcodeHennaInfo); !ok {
		t.Fatalf("draw answer = %x, want HennaInfo among it", frames)
	}
	w.srv.RequireHeld(t, 1)
	if got, want := opcodes(w.changeTo(t, 0)), []byte{serverpackets.OpcodeUserInfo, serverpackets.OpcodeActionFailed}; !bytes.Equal(got, want) {
		t.Fatalf("switch over a held henna = %x, want %x", got, want)
	}
	if got := w.character(t).ClassIndex(); got != 1 {
		t.Fatalf("class index after the refused switch = %d, want 1", got)
	}

	allow()
	w.changeTo(t, 0)
	w.srv.RequireHeld(t, 0)
	if got := w.character(t).ClassIndex(); got != 0 {
		t.Fatalf("class index after the switch = %d, want 0", got)
	}
	drawn := []henna.Row{{Slot: 1, SymbolID: greaterSymbol}}
	for index, want := range [][]henna.Row{nil, drawn} {
		rows, err := w.srv.Hennas.ListByOwner(context.Background(), w.player, index)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(rows, want) {
			t.Fatalf("saved hennas of class index %d = %+v, want %+v", index, rows, want)
		}
	}
	info, ok := firstOpcode(w.changeTo(t, 1), serverpackets.OpcodeHennaInfo)
	if !ok || !bytes.Contains(info, le32(greaterSymbol)) {
		t.Fatalf("HennaInfo back on the subclass = %x, want symbol %d", info, greaterSymbol)
	}
}

// TestHeldSignUpLands pins #5734 for the save behind a Seven Signs priest's
// dialog. A sign-up whose row is refused holds the whole save, and one whose
// row landed while the items it took were refused is run again without
// tripping over that row; either way the row ends as the state holds it, the
// turn-in made meanwhile included.
func TestHeldSignUpLands(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, table string
		ops         []string
		rowWaits    bool
	}{
		{"the sign-up's row refused", "seven_signs", []string{"INSERT"}, true},
		{"the items refused", "items", []string{"UPDATE", "DELETE"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := bootPriestWorld(t, map[int32]int32{item.AdenaID: 60000, blueStone: 5},
				`UPDATE characters SET classid = 2, base_class = 2 WHERE char_name = 'Talker'`)
			dawn := w.selectedPriest(t, "DawnPriest", dawnPriestID, 30)
			setSevenSigns(t, w, sevensigns.Competition, sevensigns.NoCabal, sevensigns.NoCabal, sevensigns.NoCabal, sevensigns.NoCabal)

			allow := w.srv.RefuseWrites(t, tc.table, tc.ops...)
			assertDialog(t, "join", w.ask(t, dawn, "SevenSigns 4 2 2"), dawn, signsPage(dawn, "signs_4_dawn"),
				chatWindow(sysMsg(msgJoinedDawn), sysMsg(msgFightForGnosis))...)
			assertDialog(t, "turn in", w.ask(t, dawn, "SevenSigns 21 6360 4"), dawn, signsPage(dawn, "signs_6_dawn"),
				chatWindow(destroyed(blueStone, 4), contribIncreased(12))...)
			w.srv.RequireHeld(t, 2)
			row, ok := w.savedSignsRow(t)
			if ok == tc.rowWaits || row.contributed != 0 {
				t.Fatalf("seven_signs row while refused = %+v (found %v), want found %v without the turn-in", row, ok, !tc.rowWaits)
			}

			allow()
			w.srv.RetryHeldWrites(t)
			w.srv.RequireHeld(t, 0)
			want := signsRow{cabal: "DAWN", seal: "GNOSIS", blue: 4, adena: 12, contributed: 12}
			if row, ok := w.savedSignsRow(t); !ok || row != want {
				t.Fatalf("seven_signs row after the retry = %+v (found %v), want %+v", row, ok, want)
			}
			w.assertHeld(t, map[int32]int{item.AdenaID: 10000, blueStone: 1})
		})
	}
}

// TestHeldSignUpLeavesAPassedOnStackAlone: a sign-up's save held while the
// stack it was paid from changes hands does not touch that stack's row once
// it runs. By then the row is the new holder's, restored by a login since.
func TestHeldSignUpLeavesAPassedOnStackAlone(t *testing.T) {
	t.Parallel()
	// No selection reuse delay: Mate selects its character twice.
	w := bootPriestWorldWith(t, map[int32]int32{item.AdenaID: 60000}, []gameservertest.Option{gameservertest.WithReuseDelays(0, 0)},
		`UPDATE characters SET classid = 2, base_class = 2 WHERE char_name = 'Talker'`)
	dawn := w.selectedPriest(t, "DawnPriest", dawnPriestID, 30)
	setSevenSigns(t, w, sevensigns.Competition, sevensigns.NoCabal, sevensigns.NoCabal, sevensigns.NoCabal, sevensigns.NoCabal)
	mateID := w.srv.SeedCharacterFor(t, "player2", "Mate", playerLevel, 0).ID
	mate := &folkWorld{srv: w.srv, c: w.srv.DialClient(t, "player2", 1), player: mateID, at: w.at}
	startInWorld(t, w.srv, mate.c)
	drainFrames(t, w.c)

	allow := w.srv.RefuseWrites(t, "seven_signs", "INSERT")
	w.ask(t, dawn, "SevenSigns 4 2 2")
	w.srv.RequireHeld(t, 1)
	stack := w.srv.PlayerInventory(t, w.player).ItemByTemplateID(item.AdenaID).ObjectID
	requireRow := func(what string, wantOwner int32, wantCount int) {
		t.Helper()
		w.srv.FlushItems(t)
		var owner int32
		var count int
		if err := w.srv.DB.QueryRow("SELECT owner_id, count FROM items WHERE object_id = ?", stack).Scan(&owner, &count); err != nil {
			t.Fatalf("%s: read the stack's row: %v", what, err)
		}
		if owner != wantOwner || count != wantCount {
			t.Fatalf("%s: the stack's row is %d's with %d, want %d's with %d", what, owner, count, wantOwner, wantCount)
		}
	}
	requireRow("after the sign-up", w.player, 10000)

	drop := func(from *folkWorld, count int32) {
		t.Helper()
		p := wire.NewPacketWriter(clientpackets.OpcodeRequestDropItem)
		for _, v := range []int32{stack, count, int32(w.at.X), int32(w.at.Y), int32(w.at.Z)} {
			p.WriteInt32(v)
		}
		from.c.Send(p.Bytes())
		drainFrames(t, from.c)
	}
	drop(w, 10000)
	mate.c.Send(encodeAction(stack, w.at, false))
	drainFrames(t, mate.c)
	w.srv.SettlePickup(t, mateID)
	requireRow("after the pickup", mateID, 10000)
	mate.c.Send(clientwire.SingleOpcode(clientpackets.OpcodeRequestRestart))
	drainFrames(t, mate.c)
	startInWorld(t, w.srv, mate.c)
	drop(mate, 4000)
	requireRow("before the retry", mateID, 6000)

	allow()
	w.srv.RetryHeldWrites(t)
	w.srv.RequireHeld(t, 0)
	requireRow("after the retry", mateID, 6000)
	mate.assertHeld(t, map[int32]int{item.AdenaID: 6000})
	if row, ok := w.savedSignsRow(t); !ok || row.cabal != "DAWN" {
		t.Fatalf("seven_signs row after the retry = %+v (found %v), want the sign-up", row, ok)
	}
}
