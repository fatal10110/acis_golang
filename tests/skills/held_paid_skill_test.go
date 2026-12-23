package skills

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/dbtest"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/internal/testsupport"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
	"github.com/fatal10110/acis_golang/shared/network/clientpackets"
	"github.com/fatal10110/acis_golang/shared/wire"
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

// TestUnstorableSkillShortcutIsNotHeld: a skill shortcut in a negative slot,
// which its column refuses for good, is not held when it is registered, nor
// when learning the skill's next level re-points it.
func TestUnstorableSkillShortcutIsNotHeld(t *testing.T) {
	t.Parallel()
	const skillID = 3
	tmpl := gameservertest.ClassTemplate()
	tmpl.Skills = []player.SkillGrant{
		{SkillID: skillID, Level: 1, MinLevel: 5, Cost: 50},
		{SkillID: skillID, Level: 2, MinLevel: 5, Cost: 60},
	}
	srv, c, objID := bootLearner(t,
		gameservertest.WithCharacter("Newbie", 5, 100),
		gameservertest.WithWantChars(1),
		gameservertest.WithClassTemplate(tmpl),
		gameservertest.WithSkills(learnerTable(t,
			modelskill.Definition{ID: skillID, Level: 1, Activation: modelskill.ActivationActive},
			modelskill.Definition{ID: skillID, Level: 2, Activation: modelskill.ActivationActive})))
	seedKnownSkill(t, srv, objID, skillID, 1)
	startInWorld(t, c)
	selectTrainer(t, srv, c, objID, 0)

	reg := wire.NewPacketWriter(clientpackets.OpcodeRequestShortCutReg)
	reg.WriteInt32(int32(serverpackets.ShortcutSkill))
	reg.WriteInt32(-1)
	reg.WriteInt32(skillID)
	reg.WriteInt32(1)
	c.Send(reg.Bytes())
	assertShortCutRegister(t, c, -1, skillID, 1)
	srv.RequireHeld(t, 0)

	c.Send(encodeRequestAcquireSkill(skillID, 2, 0))
	assertSPStatus(t, c.Read(), objID, 40)
	assertNumberSystemMessage(t, c.Read(), serverpackets.SystemMessageSPDecreasedS1, 60)
	assertShortCutRegister(t, c, -1, skillID, 2)
	drainUntilQuiet(t, c)
	srv.RequireHeld(t, 0)
	assertKnownSkills(t, srv, objID, map[int]int{skillID: 2})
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
