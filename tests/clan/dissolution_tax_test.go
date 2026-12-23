package clan

import (
	"context"
	"strconv"
	"testing"
	"time"
)

// gludioCastleKnights seeds Knights as the owner of Gludio Castle, with
// money and tax rates on its row, their dissolution run out: the boot
// reschedules it a minute out.
func gludioCastleKnights() []string {
	return []string{
		`UPDATE clan_data SET hasCastle = 1, dissolving_expiry_time = ` + strconv.FormatInt(time.Now().UnixMilli()-dayMs, 10) +
			` WHERE clan_id = ` + itoa(knightsClanID),
		`UPDATE castle SET treasury = 500, currentTaxPercent = 3, nextTaxPercent = 4 WHERE id = 1`,
	}
}

// disperseKnights waits out the minute after boot, so Knights' dissolution
// comes due, and returns once their writes ran or are held.
func disperseKnights(t *testing.T, w *clanWorld) {
	t.Helper()
	w.srv.Advance(t, time.Minute)
	drainFrames(t, w.leader)
	if _, ok := w.srv.Clans.Table().Get(knightsClanID); ok {
		t.Fatal("Knights still stands after its dissolution came due")
	}
	w.srv.FlushPersistence(t)
}

// storedGludio reads Gludio Castle's stored treasury and tax rates.
func storedGludio(t *testing.T, w *clanWorld) (treasury int64, current, next int) {
	t.Helper()
	w.srv.FlushPersistence(t)
	if err := w.srv.DB.QueryRowContext(context.Background(),
		`SELECT treasury, currentTaxPercent, nextTaxPercent FROM castle WHERE id = 1`).Scan(&treasury, &current, &next); err != nil {
		t.Fatalf("read Gludio's row: %v", err)
	}
	return treasury, current, next
}

// TestDispersalResetsTheStoredCastleTax pins the rows a dispersed clan's
// castle is left with: no owner, no money and no tax on either rate
// (ClanTable.destroyClan -> RESET_CASTLE_TAX).
func TestDispersalResetsTheStoredCastleTax(t *testing.T) {
	t.Parallel()
	w := bootSiegeClanWorld(t, nil, gludioCastleKnights())
	disperseKnights(t, w)

	if treasury, current, next := storedGludio(t, w); treasury != 0 || current != 0 || next != 0 {
		t.Fatalf("stored Gludio: treasury %d, tax %d/%d, want 0 and 0/0", treasury, current, next)
	}
	if got := queryInt(t, w, `SELECT COUNT(*) FROM clan_data WHERE hasCastle = 1`); got != 0 {
		t.Fatalf("clans stored as owning Gludio = %d, want 0", got)
	}
}

// TestHeldDispersalKeepsTheNewOwnersTax disperses the clan owning Gludio
// while the database refuses some of the writes, gives the castle to
// another clan which sets its tax, and lets the held writes land: none of
// the dispersal's lands over the new owner's tax.
func TestHeldDispersalKeepsTheNewOwnersTax(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, refuse string
	}{
		{"clan delete held", "BEFORE DELETE ON clan_data"},
		{"castle row held", "BEFORE UPDATE ON castle"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := bootSiegeClanWorld(t, nil, gludioCastleKnights())
			residenceTrigger(t, w, "refused_dispersal_write",
				tc.refuse+` FOR EACH ROW SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'refused'`)
			disperseKnights(t, w)
			if w.srv.HeldWrites() == 0 {
				t.Fatal("no write of the dispersal is held")
			}

			castle := gludioSiegeOf(t, w).Castle()
			rivals, ok := w.srv.Clans.Table().Get(rivalsClanID)
			if !ok {
				t.Fatal("no Rivals clan")
			}
			if _, ok := w.srv.Castles.SetOwner(castle, rivals); !ok {
				t.Fatal("Rivals did not take Gludio")
			}
			castle.SetCurrentTaxPercent(5, true)
			castle.SetNextTaxPercent(7, true)
			w.srv.FlushPersistence(t)

			if _, err := w.srv.DB.ExecContext(context.Background(), `DROP TRIGGER refused_dispersal_write`); err != nil {
				t.Fatalf("drop trigger: %v", err)
			}
			w.srv.RetryHeldWrites(t)

			if got := w.srv.HeldWrites(); got != 0 {
				t.Fatalf("held writes after the retries = %d, want 0", got)
			}
			if _, current, next := storedGludio(t, w); current != 5 || next != 7 {
				t.Fatalf("stored Gludio tax = %d/%d, want the new owner's 5/7", current, next)
			}
			if got := queryInt(t, w, `SELECT COUNT(*) FROM clan_data WHERE clan_id = ?`, knightsClanID); got != 0 {
				t.Fatalf("Knights rows = %d, want 0", got)
			}
		})
	}
}
