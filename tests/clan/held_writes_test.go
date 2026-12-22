package clan

import (
	"context"
	"testing"

	"github.com/fatal10110/acis_golang/internal/dbtest"
	gamexml "github.com/fatal10110/acis_golang/internal/gameserver/data/xml"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/internal/testsupport/datapack"
)

// refuseClanLevels has the database refuse every change of a stored clan
// level, and with it a paid level-up's whole transaction, while every other
// row still saves. The returned call lifts it.
func refuseClanLevels(t *testing.T, w *clanWorld) func() {
	t.Helper()
	residenceTrigger(t, w, "clan_level_refused", `BEFORE UPDATE ON clan_data FOR EACH ROW
		IF NEW.clan_level <> OLD.clan_level THEN SIGNAL SQLSTATE '45000'; END IF`)
	return func() {
		if _, err := w.srv.DB.ExecContext(context.Background(), `DROP TRIGGER clan_level_refused`); err != nil {
			t.Fatalf("drop trigger: %v", err)
		}
	}
}

// TestHeldPaidLevelLandsWithItsSP refuses a paid level-up past its attempts:
// neither the level nor the payment is stored, the write is held, and the
// retry lands both.
func TestHeldPaidLevelLandsWithItsSP(t *testing.T) {
	t.Parallel()
	w := bootClanWorld(t, 10, 30500, 650000)
	clanID := w.found(t, "Knights")
	w.srv.FlushPersistence(t)
	allow := refuseClanLevels(t, w)

	w.masterCommand(t, "increase_clan_level")
	w.srv.FlushPersistence(t)
	if sp, level := storedSP(t, w, 0), storedLevel(t, w, clanID); sp != 30500 || level != 0 {
		t.Fatalf("stored sp %d and level %d with the write refused, want 30500 and 0", sp, level)
	}
	if got := w.srv.HeldWrites(); got != 1 {
		t.Fatalf("held writes = %d, want the paid level", got)
	}

	allow()
	w.srv.RetryHeldWrites(t)
	if sp, level := storedSP(t, w, 0), storedLevel(t, w, clanID); sp != 500 || level != 1 {
		t.Fatalf("stored sp %d and level %d after the retry, want 500 and 1", sp, level)
	}
}

// TestHeldPaidLevelLeavesANewerSaveAlone holds a refused paid level-up while
// the leader's SP changes and its character saves. Once the write lands the
// level is stored and the newer SP is still there.
func TestHeldPaidLevelLeavesANewerSaveAlone(t *testing.T) {
	t.Parallel()
	data, err := gamexml.LoadAdminData(datapack.Path(t, "data", "xml"))
	if err != nil {
		t.Fatalf("load admin data: %v", err)
	}
	w := bootClanWorld(t, 10, 30500, 650000, gameservertest.WithAdmin(data))
	gmID := w.srv.SeedCharacterFor(t, "gm", "Admin", 10, 0).ID
	seedStatements(t, w.srv.DB, "UPDATE characters SET accesslevel = 7 WHERE obj_Id = "+itoa(gmID))
	clanID := w.found(t, "Knights")
	gm := w.srv.DialClient(t, "gm", 1)
	startInWorld(t, gm)
	aw := &adminClanWorld{clanWorld: w, gm: gm, gmID: gmID}
	aw.selectFor(t, w.leaderID)
	drainFrames(t, w.leader)
	w.srv.FlushPersistence(t)
	allow := refuseClanLevels(t, w)

	w.masterCommand(t, "increase_clan_level")
	w.srv.FlushPersistence(t)
	gm.Send(encodeBuildCmd("set sp 900"))
	drainFrames(t, gm)
	w.srv.TickAutosave(t)
	if sp := storedSP(t, w, 0); sp != 900 {
		t.Fatalf("stored sp after the save = %d, want 900", sp)
	}
	if got := w.srv.HeldWrites(); got != 1 {
		t.Fatalf("held writes = %d, want the paid level", got)
	}

	allow()
	w.srv.RetryHeldWrites(t)
	if sp, level := storedSP(t, w, 0), storedLevel(t, w, clanID); sp != 900 || level != 1 {
		t.Fatalf("stored sp %d and level %d after the retry, want the newer 900 and 1", sp, level)
	}
}

// TestClanFoundedDuringAnOutageIsStoredWhole founds a clan, raises its level
// and recruits a member with the database down. Every write is held, and the
// clan's row, its level, the payment and the memberships are all stored by the
// shutdown once the database is back.
func TestClanFoundedDuringAnOutageIsStoredWhole(t *testing.T) {
	t.Parallel()
	fault := &dbtest.Fault{}
	w := bootClanWorld(t, 10, 30500, 650000, gameservertest.WithDBFault(fault))

	fault.Arm()
	clanID := w.found(t, "Knights")
	w.masterCommand(t, "increase_clan_level")
	w.recruit(t)
	w.srv.FlushPersistence(t)
	if got := w.srv.HeldWrites(); got < 4 {
		t.Fatalf("held writes = %d, want at least the clan, both members and the paid level", got)
	}
	fault.Disarm()
	w.srv.Drain(t)

	if got := w.srv.HeldWrites(); got != 0 {
		t.Fatalf("held writes after the shutdown saves = %d, want 0", got)
	}
	if sp, level := storedSP(t, w, 0), storedLevel(t, w, clanID); sp != 500 || level != 1 {
		t.Fatalf("stored sp %d and level %d, want 500 and 1", sp, level)
	}
	for _, id := range []int32{w.leaderID, w.memberID} {
		if got := queryInt(t, w, `SELECT clanid FROM characters WHERE obj_Id = ?`, id); got != int64(clanID) {
			t.Fatalf("stored clan of %d = %d, want %d", id, got, clanID)
		}
	}
}

// TestHeldMembershipLandsAheadOfTheLogoutSave holds a recruit's membership,
// gives it a title, and logs it out once the database is back, ahead of any
// retry tick. The logout save stores a title only in a row that names the
// clan, so the title is stored only because the held membership goes first.
func TestHeldMembershipLandsAheadOfTheLogoutSave(t *testing.T) {
	t.Parallel()
	fault := &dbtest.Fault{}
	w := bootClanWorld(t, 40, 0, 0, knightsSeed(t, 5, 0), gameservertest.WithDBFault(fault))
	fault.Arm()
	w.recruit(t)
	w.srv.FlushPersistence(t)
	fault.Disarm()
	if got := w.srv.HeldWrites(); got != 1 {
		t.Fatalf("held writes = %d, want the membership", got)
	}
	recruit, ok := w.srv.State.Player(w.memberID)
	if !ok {
		t.Fatal("recruit is not in the world")
	}
	member := recruit.(interface {
		SetTitle(title string)
		ClanID() int32
	})
	member.SetTitle("Squire")
	want := member.ClanID()
	w.leaveWorld(t, w.member)

	var clanID int32
	var title string
	if err := w.srv.DB.QueryRowContext(context.Background(), `SELECT clanid, title FROM characters WHERE obj_Id = ?`, w.memberID).Scan(&clanID, &title); err != nil {
		t.Fatalf("read the recruit's row: %v", err)
	}
	if want == 0 || clanID != want || title != "Squire" {
		t.Fatalf("stored clan %d and title %q, want %d and Squire (held writes %d)", clanID, title, want, w.srv.HeldWrites())
	}
}
