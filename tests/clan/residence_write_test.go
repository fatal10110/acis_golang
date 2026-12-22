package clan

import (
	"context"
	"strings"
	"testing"

	"github.com/fatal10110/acis_golang/internal/dbtest"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/shared/network/clientpackets"
)

const (
	storedKnightsAttack = `SELECT COUNT(*) FROM siege_clans WHERE castle_id = 1 AND type = 'ATTACKER' AND clan_id = ?`
	storedGludioNextTax = `SELECT nextTaxPercent FROM castle WHERE id = 1`
)

// joinGludioAttack has the Knights' leader register on Gludio Castle's siege
// as an attacker.
func joinGludioAttack(t *testing.T, w *clanWorld) {
	t.Helper()
	w.leader.Send(encodeSiegeRequest(clientpackets.OpcodeRequestJoinSiege, 1, 1, 1))
	drainFrames(t, w.leader)
}

// residenceTrigger creates the trigger name on the suite's database and
// drops it when the test ends.
func residenceTrigger(t *testing.T, w *clanWorld, name, body string) {
	t.Helper()
	if _, err := w.srv.DB.ExecContext(context.Background(), `CREATE TRIGGER `+name+` `+body); err != nil {
		t.Fatalf("create trigger %s: %v", name, err)
	}
	t.Cleanup(func() {
		if _, err := w.srv.DB.ExecContext(context.Background(), `DROP TRIGGER IF EXISTS `+name); err != nil {
			t.Errorf("drop trigger %s: %v", name, err)
		}
	})
}

// TestSiegeRegistrationOutlastsAStalledRow pins that a registration a loaded
// database holds for 2.5 s is stored by its first attempt: the siege already
// lists the clan, so a row given up on would be lost at the next restart.
func TestSiegeRegistrationOutlastsAStalledRow(t *testing.T) {
	w := bootSiegeClanWorld(t, nil, nil, gameservertest.WithCapturedLog())
	residenceTrigger(t, w, "siege_clan_stalled_row",
		`BEFORE INSERT ON siege_clans FOR EACH ROW SET @slept = SLEEP(2.5)`)

	joinGludioAttack(t, w)
	if got := queryInt(t, w, storedKnightsAttack, knightsClanID); got != 1 {
		t.Fatalf("stored registrations = %d, want 1", got)
	}
	if log := w.srv.LogText(); strings.Contains(log, "siege: save siege clan") {
		t.Fatalf("the stalled write failed an attempt:\n%s", log)
	}
}

// TestCastleWriteOutlastsAStalledRow pins the same for a castle row.
func TestCastleWriteOutlastsAStalledRow(t *testing.T) {
	w := bootSiegeClanWorld(t, nil, nil, gameservertest.WithCapturedLog())
	residenceTrigger(t, w, "castle_stalled_row",
		`BEFORE UPDATE ON castle FOR EACH ROW SET @slept = SLEEP(2.5)`)

	gludioSiegeOf(t, w).Castle().SetNextTaxPercent(7, true)
	if got := queryInt(t, w, storedGludioNextTax); got != 7 {
		t.Fatalf("stored next tax = %d, want 7", got)
	}
	if log := w.srv.LogText(); strings.Contains(log, "castle: update next tax") {
		t.Fatalf("the stalled write failed an attempt:\n%s", log)
	}
}

// TestSiegeRegistrationRetriesAFailedRow pins that a registration the
// database fails once is written again, not dropped.
func TestSiegeRegistrationRetriesAFailedRow(t *testing.T) {
	fault := &dbtest.Fault{}
	w := bootSiegeClanWorld(t, nil, nil, gameservertest.WithDBFault(fault), gameservertest.WithCapturedLog())
	fault.FailNth("INSERT INTO siege_clans", 1)

	joinGludioAttack(t, w)
	if got := queryInt(t, w, storedKnightsAttack, knightsClanID); got != 1 {
		t.Fatalf("stored registrations = %d, want 1", got)
	}
	if log := w.srv.LogText(); !strings.Contains(log, "siege: save siege clan") {
		t.Fatalf("server log lacks the failed write:\n%s", log)
	}
}

// TestCastleOwnerWriteRetriesAFailedTransaction pins that an owner change
// whose second statement the database fails once is run again as a whole.
func TestCastleOwnerWriteRetriesAFailedTransaction(t *testing.T) {
	fault := &dbtest.Fault{}
	w := bootSiegeClanWorld(t, nil, nil, gameservertest.WithDBFault(fault), gameservertest.WithCapturedLog())
	knights, ok := w.srv.Clans.Table().Get(knightsClanID)
	if !ok {
		t.Fatal("no Knights clan")
	}
	fault.FailNth("UPDATE clan_data SET hasCastle=?", 1)

	if _, ok := w.srv.Castles.SetOwner(gludioSiegeOf(t, w).Castle(), knights); !ok {
		t.Fatal("Knights did not take Gludio")
	}
	if got := queryInt(t, w, `SELECT hasCastle FROM clan_data WHERE clan_id = ?`, knightsClanID); got != 1 {
		t.Fatalf("stored castle = %d, want 1", got)
	}
	if log := w.srv.LogText(); !strings.Contains(log, "castle: update owner") {
		t.Fatalf("server log lacks the failed write:\n%s", log)
	}
}

// TestFailingResidenceWritesAreHeld pins that a siege write the database keeps
// failing is run three times and then held, that the castle writes of the same
// lane wait behind it in order, and that the retry tick lands them all once
// the database is back.
func TestFailingResidenceWritesAreHeld(t *testing.T) {
	fault := &dbtest.Fault{}
	w := bootSiegeClanWorld(t, nil, []string{registerOnGludio(knightsClanID, "ATTACKER")},
		gameservertest.WithDBFault(fault), gameservertest.WithCapturedLog())
	gludio := gludioSiegeOf(t, w)

	fault.Arm()
	gludio.ClearAll()
	gludio.Castle().SetNextTaxPercent(7, true)
	w.srv.FlushPersistence(t)
	gludio.Castle().SetNextTaxPercent(9, true)
	w.srv.FlushPersistence(t)
	fault.Disarm()

	log := w.srv.LogText()
	if got := strings.Count(log, "siege: delete siege clans"); got < 3 {
		t.Fatalf("the failing write logged %d times, want its 3 attempts:\n%s", got, log)
	}
	if strings.Contains(log, "castle: update next tax") {
		t.Fatalf("a castle write ran ahead of the held one:\n%s", log)
	}
	if got := queryInt(t, w, storedKnightsAttack, knightsClanID); got != 1 {
		t.Fatalf("stored registrations = %d, want the 1 not deleted yet", got)
	}
	if got := w.srv.HeldWrites(); got != 3 {
		t.Fatalf("held writes = %d, want 3", got)
	}

	w.srv.RetryHeldWrites(t)
	if got := queryInt(t, w, storedKnightsAttack, knightsClanID); got != 0 {
		t.Fatalf("stored registrations = %d, want 0", got)
	}
	if got := queryInt(t, w, storedGludioNextTax); got != 9 {
		t.Fatalf("stored next tax = %d, want the newest 9", got)
	}
}

// TestHeldCastleOwnerWriteLeavesANewerCastle holds Gludio's owner write naming
// the Knights while they move on to Dion, whose own write lands first. A clan
// row holds one castle, so letting Gludio's writes go must leave Dion there.
func TestHeldCastleOwnerWriteLeavesANewerCastle(t *testing.T) {
	fault := &dbtest.Fault{}
	w := bootSiegeClanWorld(t, nil, nil, gameservertest.WithDBFault(fault))
	knights, ok := w.srv.Clans.Table().Get(knightsClanID)
	if !ok {
		t.Fatal("no Knights clan")
	}
	const dionID = 2
	dionSiege, ok := w.srv.Sieges.Get(dionID)
	if !ok {
		t.Fatal("no Dion siege")
	}
	gludio, dion := gludioSiegeOf(t, w).Castle(), dionSiege.Castle()
	storedCastle := func() (id int) {
		t.Helper()
		// Not queryInt, whose flush would wait for a held lane.
		if err := w.srv.DB.QueryRowContext(context.Background(), `SELECT hasCastle FROM clan_data WHERE clan_id = ?`, knightsClanID).Scan(&id); err != nil {
			t.Fatalf("read the Knights' castle: %v", err)
		}
		return id
	}

	fault.Arm()
	if _, ok := w.srv.Castles.SetOwner(gludio, knights); !ok {
		t.Fatal("Knights did not take Gludio")
	}
	w.srv.FlushPersistence(t)
	fault.Disarm()
	if got := w.srv.HeldWrites(); got != 1 {
		t.Fatalf("held writes = %d, want Gludio's owner", got)
	}

	// Gludio's lane waits, so its writes stay behind Dion's.
	release := w.srv.HoldPersistenceLane(t, int32(gludio.ID))
	if _, ok := w.srv.Castles.RemoveOwner(gludio); !ok {
		t.Fatal("Gludio had no owner")
	}
	if _, ok := w.srv.Castles.SetOwner(dion, knights); !ok {
		t.Fatal("Knights did not take Dion")
	}
	// A hold on Dion's lane starts once the owner queued there is written.
	w.srv.HoldPersistenceLane(t, dionID)()
	if got := storedCastle(); got != dionID {
		t.Fatalf("stored castle = %d with Gludio's write held, want %d", got, dionID)
	}

	release()
	w.srv.RetryHeldWrites(t)
	if got := w.srv.HeldWrites(); got != 0 {
		t.Fatalf("held writes after the retry = %d, want 0", got)
	}
	if got := storedCastle(); got != dionID {
		t.Fatalf("stored castle = %d, want %d", got, dionID)
	}
}
