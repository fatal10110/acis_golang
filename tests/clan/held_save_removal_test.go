package clan

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/dbtest"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
)

// TestOfflineExpelOutlivesAHeldLogoutSave fails the logout save of a member
// that wants peace, so it is held for a retry, then expels the member
// offline. The held save is written ahead of the removal and dropped, so
// the retry that follows cannot put the personal surrender the removal
// cleared back.
func TestOfflineExpelOutlivesAHeldLogoutSave(t *testing.T) {
	t.Parallel()
	fault := &dbtest.Fault{}
	w := bootClanWorld(t, 40, 0, 0, knightsSeed(t, 5, 0), gameservertest.WithDBFault(fault))
	w.recruit(t)
	w.leaveWorld(t, w.member)
	seedStatements(t, w.srv.DB, `UPDATE characters SET wantspeace = 1 WHERE obj_Id = `+itoa(w.memberID))
	w.member = w.srv.DialClient(t, "player2", 1)
	startInWorld(t, w.member)
	drainFrames(t, w.leader)

	fault.FailNth("z = ?, online = ?, lastAccess = ?", 1)
	w.leaveWorld(t, w.member)
	if _, held := w.srv.CharacterSaves.Held(w.memberID); !held {
		t.Fatal("precondition failed: the logout save is not held for a retry")
	}

	drainFrames(t, w.leader)
	w.leader.Send(encodeRequestOustPledgeMember("Recruit"))
	drainFrames(t, w.leader)
	w.srv.FlushPersistence(t)
	if _, held := w.srv.CharacterSaves.Held(w.memberID); held {
		t.Fatal("held save outlived the removal of the stored member")
	}
	w.srv.CharacterSaves.Retry()
	w.srv.FlushPersistence(t)

	for _, c := range []struct {
		what   string
		column string
		want   int64
	}{
		{"clan", "clanid", 0},
		{"personal surrender", "wantspeace", 0},
		{"online mark, 0 once the held save was written ahead of the removal", "online", 0},
	} {
		if got := queryInt(t, w, `SELECT `+c.column+` FROM characters WHERE obj_Id = ?`, w.memberID); got != c.want {
			t.Errorf("stored %s = %d, want %d", c.what, got, c.want)
		}
	}
}

// TestOfflineExpelWaitsForAHeldSaveThatFailsAgain has the database refuse a
// member's logout save, and nothing else, while the member is expelled
// offline. The removal waits for the save through its attempts and a retry, and
// once the database takes the save both land.
func TestOfflineExpelWaitsForAHeldSaveThatFailsAgain(t *testing.T) {
	t.Parallel()
	w := bootClanWorld(t, 40, 0, 0, knightsSeed(t, 5, 0))
	w.recruit(t)
	w.srv.FlushPersistence(t)
	residenceTrigger(t, w, "logout_save_refused", `BEFORE UPDATE ON characters FOR EACH ROW
		IF NEW.online <> OLD.online THEN SIGNAL SQLSTATE '45000'; END IF`)
	assertWaiting := func(when string) {
		t.Helper()
		if _, held := w.srv.CharacterSaves.Held(w.memberID); !held {
			t.Fatalf("%s: the logout save is not held", when)
		}
		if got := queryInt(t, w, `SELECT clanid FROM characters WHERE obj_Id = ?`, w.memberID); got != int64(titleClanID) {
			t.Fatalf("%s: stored clan = %d, want still %d", when, got, titleClanID)
		}
	}

	w.leaveWorld(t, w.member)
	drainFrames(t, w.leader)
	assertWaiting("after the logout")
	w.leader.Send(encodeRequestOustPledgeMember("Recruit"))
	drainFrames(t, w.leader)
	w.srv.FlushPersistence(t)
	if got := w.srv.HeldWrites(); got != 1 {
		t.Fatalf("held writes = %d, want the removal", got)
	}
	assertWaiting("after the expulsion")
	w.srv.RetryHeldWrites(t)
	assertWaiting("after a retry")

	seedStatements(t, w.srv.DB, `DROP TRIGGER logout_save_refused`)
	w.srv.RetryHeldWrites(t)
	if _, held := w.srv.CharacterSaves.Held(w.memberID); held || w.srv.HeldWrites() != 0 {
		t.Fatalf("save held %v and %d held writes on a healthy database, want none", held, w.srv.HeldWrites())
	}
	if got := queryInt(t, w, `SELECT online FROM characters WHERE obj_Id = ?`, w.memberID); got != 0 {
		t.Errorf("stored online mark = %d, want the logout save's 0", got)
	}
	if got := queryInt(t, w, `SELECT COUNT(*) FROM characters WHERE obj_Id = ? AND COALESCE(clanid, 0) = 0 AND clan_join_expiry_time > 0`, w.memberID); got != 1 {
		t.Error("expelled member's row is not clanless and under the join penalty")
	}
}
