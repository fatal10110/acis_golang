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
