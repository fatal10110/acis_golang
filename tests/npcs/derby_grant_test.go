package npcs

import (
	"bytes"
	"context"
	"errors"
	"sync/atomic"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/derby"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/shared/model/item"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// grantEntry is one InventoryUpdate entry about a race ticket: what it says
// of the item's change and of the attributes that make it a ticket.
type grantEntry struct {
	state, customType1, enchant, customType2 uint16
}

// ticketEntries are the InventoryUpdate entries for race tickets among
// frames, in the order sent.
func ticketEntries(t *testing.T, frames [][]byte) []grantEntry {
	t.Helper()
	var out []grantEntry
	for _, f := range frames {
		if f[0] != serverpackets.OpcodeInventoryUpdate {
			continue
		}
		r := wire.NewReader(f[1:])
		for range r.ReadUint16() {
			var e grantEntry
			e.state = r.ReadUint16()
			r.ReadUint16() // item category
			r.ReadInt32()  // object id
			itemID := r.ReadInt32()
			r.ReadInt32()  // count
			r.ReadUint16() // sub-category
			e.customType1 = r.ReadUint16()
			r.ReadUint16() // equipped
			r.ReadInt32()  // paperdoll slot
			e.enchant = r.ReadUint16()
			e.customType2 = r.ReadUint16()
			r.ReadInt32() // augmentation
			r.ReadInt32() // mana left
			if itemID == derby.TicketItemID {
				out = append(out, e)
			}
		}
		if err := r.Err(); err != nil {
			t.Fatalf("read InventoryUpdate: %v", err)
		}
	}
	return out
}

// TestDerbyTicketGrantInventoryUpdate pins what the client is told of a
// bought ticket: it is added with no attributes, then modified to carry the
// race as its enchant level, neither entry naming the lane or the price,
// while the stored row holds all three.
func TestDerbyTicketGrantInventoryUpdate(t *testing.T) {
	w := bootDerby(t, 5000)
	w.tick(1)
	w.manager = w.spawnFolk(t, folkTemplate("DerbyTrackManagerNpc", raceManagerID), 60)
	w.talkTo(t, w.manager)
	w.pickTicket(t, "5", "13")

	frames := w.bypass(t, npcCommand(w.manager, "BuyTicket 21"))
	w.srv.InventoryUpdates.Tick()
	frames = append(frames, drainFrames(t, w.c)...)

	got := ticketEntries(t, frames)
	want := []grantEntry{{state: 1}, {state: 2, enchant: 1}}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("ticket InventoryUpdate entries = %+v, want %+v", got, want)
	}

	w.srv.FlushItems(t)
	stored, err := w.srv.Items.ListByOwner(context.Background(), w.player)
	if err != nil {
		t.Fatal(err)
	}
	found := 0
	for _, inst := range stored {
		if inst.TemplateID != derby.TicketItemID {
			continue
		}
		found++
		if inst.EnchantLevel != 1 || inst.CustomType1 != 5 || inst.CustomType2 != 10 {
			t.Fatalf("stored ticket = enchant %d, types %d and %d, want 1, 5 and 10", inst.EnchantLevel, inst.CustomType1, inst.CustomType2)
		}
	}
	if found != 1 {
		t.Fatalf("stored %d tickets, want 1", found)
	}
}

// linkIDs counts the object ids the client link takes, and runs out of
// them while dry.
type linkIDs struct {
	taken atomic.Int32
	dry   atomic.Bool
}

func (l *linkIDs) option() gameservertest.Option {
	return gameservertest.WithLinkObjectIDs(func(next func() (int32, error)) func() (int32, error) {
		return func() (int32, error) {
			if l.dry.Load() {
				return 0, errors.New("object id factory exhausted")
			}
			l.taken.Add(1)
			return next()
		}
	})
}

// TestDerbyTicketWithoutObjectIDChargesNothing pins a ticket no object id
// can be had for: nothing is taken, handed over or staked, only the
// dispatcher's ActionFailed answers, and the lane and price picked are kept
// for the summary's Confirm once an id can be had.
func TestDerbyTicketWithoutObjectIDChargesNothing(t *testing.T) {
	ids := &linkIDs{}
	w := bootDerby(t, 5000, ids.option())
	w.tick(1)
	w.manager = w.spawnFolk(t, folkTemplate("DerbyTrackManagerNpc", raceManagerID), 60)
	w.talkTo(t, w.manager)
	w.pickTicket(t, "5", "13")

	ids.dry.Store(true)
	got := w.bypass(t, npcCommand(w.manager, "BuyTicket 21"))
	w.srv.InventoryUpdates.Tick()
	got = append(got, drainFrames(t, w.c)...)
	if want := []byte{serverpackets.OpcodeActionFailed}; !bytes.Equal(opcodes(got), want) {
		t.Fatalf("ticket without an object id answered %x, want %x", opcodes(got), want)
	}
	if n := w.held(t, item.AdenaID); n != 5000 {
		t.Fatalf("adena = %d after a ticket without an id, want 5000", n)
	}
	if n := len(w.tickets(t)); n != 0 {
		t.Fatalf("held %d tickets, want none", n)
	}
	if stakes := w.track.Stakes(); stakes != ([derby.Lanes]int64{}) {
		t.Fatalf("stakes = %v, want none", stakes)
	}

	ids.dry.Store(false)
	w.assertChat(t, "confirm once an id can be had", w.dialog(t, "BuyTicket 21"),
		sysMsg(serverpackets.SystemMessageS1DisappearedAdena, numberParam(1000)),
		sysMsg(serverpackets.SystemMessageAcquiredS1S2, numberParam(1), itemNameParam(derby.TicketItemID)))
	if n := len(w.tickets(t)); n != 1 {
		t.Fatalf("held %d tickets, want 1", n)
	}
}

// TestDerbyUnpaidTicketTakesNoObjectID pins that a ticket the better cannot
// pay for takes no object id, however often its Confirm is resent: an id
// once taken is never handed out again.
func TestDerbyUnpaidTicketTakesNoObjectID(t *testing.T) {
	ids := &linkIDs{}
	w := bootDerby(t, 50, ids.option())
	w.tick(1)
	w.manager = w.spawnFolk(t, folkTemplate("DerbyTrackManagerNpc", raceManagerID), 60)
	w.talkTo(t, w.manager)
	w.pickTicket(t, "5", "13")

	before := ids.taken.Load()
	for range 3 {
		w.dialog(t, "BuyTicket 21")
	}
	if n := ids.taken.Load() - before; n != 0 {
		t.Fatalf("unpaid tickets took %d object ids, want none", n)
	}
}
