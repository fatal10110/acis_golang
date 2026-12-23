package skills

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/dbtest"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/internal/testsupport"
)

// learnRefused learns skill 3 for the character's 50 SP while the database
// refuses its row, so the paid write is held, and then gives the character
// 30 SP. allow lets the row through again.
func learnRefused(t *testing.T, fault *dbtest.Fault) (srv *gameservertest.Server, c *testsupport.ScriptedClient, objID int32, allow func()) {
	t.Helper()
	srv, c, objID = bootLearner(t, append(generalLearnOpts(t, 50), gameservertest.WithDBFault(fault))...)
	startInWorld(t, c)
	selectTrainer(t, srv, c, objID, 0)
	allow = srv.RefuseWrites(t, "character_skills", "INSERT", "UPDATE")
	c.Send(encodeRequestAcquireSkill(3, 1, 0))
	assertSPStatus(t, c.Read(), objID, 0)
	drainUntilQuiet(t, c)
	srv.RequireHeld(t, 1)
	if sp, _ := characterRow(t, srv, objID); sp != 50 {
		t.Fatalf("stored sp while the skill row is refused = %d, want 50: neither lands without the other", sp)
	}
	obj, ok := srv.State.Player(objID)
	if !ok {
		t.Fatal("learner not in the world")
	}
	obj.(interface{ AddExpAndSp(exp int64, sp int) }).AddExpAndSp(0, 30)
	drainUntilQuiet(t, c)
	return srv, c, objID, allow
}

// TestHeldPaidSkillLandsWithItsCost: a paid skill the database refuses is
// kept with the SP it cost and lands with it.
func TestHeldPaidSkillLandsWithItsCost(t *testing.T) {
	t.Parallel()
	srv, _, objID, allow := learnRefused(t, &dbtest.Fault{})
	allow()
	srv.RetryHeldWrites(t)
	srv.RequireHeld(t, 0)
	assertKnownSkills(t, srv, objID, map[int]int{3: 1})
	if sp, _ := characterRow(t, srv, objID); sp != 0 {
		t.Fatalf("stored sp after the retry = %d, want 0, what the payment left", sp)
	}
}

// TestHeldPaidSkillKeepsANewerSP: a save of the character that lands while the
// paid skill is held carries the SP the character has by then, so the skill
// then lands alone rather than put the older SP back.
func TestHeldPaidSkillKeepsANewerSP(t *testing.T) {
	t.Parallel()
	srv, _, objID, allow := learnRefused(t, &dbtest.Fault{})
	srv.TickAutosave(t)
	if sp, _ := characterRow(t, srv, objID); sp != 30 {
		t.Fatalf("stored sp after the autosave = %d, want 30", sp)
	}
	allow()
	srv.RetryHeldWrites(t)
	srv.RequireHeld(t, 0)
	assertKnownSkills(t, srv, objID, map[int]int{3: 1})
	if sp, _ := characterRow(t, srv, objID); sp != 30 {
		t.Fatalf("stored sp after the skill landed = %d, want the autosave's 30", sp)
	}
}

// TestHeldPaidSkillKeepsAHeldLogoutSave: the logout save fails while the paid
// skill is held. Both land, and the paid write, though retried first, neither
// drops the held save nor keeps it from storing its newer SP.
func TestHeldPaidSkillKeepsAHeldLogoutSave(t *testing.T) {
	t.Parallel()
	fault := &dbtest.Fault{}
	srv, c, objID, allow := learnRefused(t, fault)
	fault.FailNth(logoutSaveStatement, 1)
	leaveWorld(t, srv, c)
	if _, held := srv.CharacterSaves.Held(objID); !held {
		t.Fatal("precondition failed: the logout save is not held")
	}
	allow()
	srv.RetryHeldWrites(t)
	srv.CharacterSaves.Retry()
	srv.RequireHeld(t, 0)
	if _, held := srv.CharacterSaves.Held(objID); held {
		t.Fatal("the logout save is still held")
	}
	assertKnownSkills(t, srv, objID, map[int]int{3: 1})
	if sp, online := characterRow(t, srv, objID); sp != 30 || online != 0 {
		t.Fatalf("stored sp %d online %d, want the logout save's 30 and 0", sp, online)
	}
}
