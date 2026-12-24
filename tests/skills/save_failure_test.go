package skills

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/dbtest"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/internal/testsupport"
)

// logoutSaveStatement is a fragment only the logout's character-row save
// sends: the row's columns, then the offline mark and lastAccess stamp.
const logoutSaveStatement = "z = ?, online = ?, lastAccess = ?"

// skillStateListStatement is a fragment only the skill-state read sends.
const skillStateListStatement = "FROM character_skills_save WHERE char_obj_id = ? AND class_index = ? ORDER BY"

// leaveWorld logs c out without asserting the saves that follow it landed.
func leaveWorld(t *testing.T, srv *gameservertest.Server, c *testsupport.ScriptedClient) {
	t.Helper()
	c.Send(encodeLogout())
	if reply := c.Read(); reply[0] != serverpackets.OpcodeLeaveWorld {
		t.Fatalf("logout reply opcode = %#x, want LeaveWorld", reply[0])
	}
	c.ExpectClosed()
	srv.FlushPersistence(t)
}

// characterRow reads objID's stored sp and online mark.
func characterRow(t *testing.T, srv *gameservertest.Server, objID int32) (sp, online int) {
	t.Helper()
	if err := srv.DB.QueryRowContext(context.Background(),
		"SELECT sp, online FROM characters WHERE obj_Id = ?", objID).Scan(&sp, &online); err != nil {
		t.Fatalf("read characters row: %v", err)
	}
	return sp, online
}

// TestLearnedSkillAndItsSPAgreeAfterFailedLogoutSave learns a skill, then
// fails the logout's character save and, again, its retry at the next
// selection. The skill row and the SP it cost were written together when
// the skill was learned, so the relog finds both, not the skill with its SP
// refunded; and the failed retry does not refuse the selection.
func TestLearnedSkillAndItsSPAgreeAfterFailedLogoutSave(t *testing.T) {
	t.Parallel()
	fault := &dbtest.Fault{}
	srv, c, objID := bootLearner(t, append(generalLearnOpts(t, 50),
		gameservertest.WithCapturedLog(), gameservertest.WithDBFault(fault))...)
	startInWorld(t, c)
	trainer := selectTrainer(t, srv, c, objID, 0)

	c.Send(encodeRequestAcquireSkill(3, 1, 0))
	assertSPStatus(t, c.Read(), objID, 0)
	drainUntilQuiet(t, c)
	// The trainer leaves, so the relogin burst holds no NpcInfo.
	srv.State.Despawn(trainer)
	drainUntilQuiet(t, c)
	assertKnownSkills(t, srv, objID, map[int]int{3: 1})
	if sp, _ := characterRow(t, srv, objID); sp != 0 {
		t.Fatalf("stored sp right after learning = %d, want 0: the cost lands with the skill row", sp)
	}

	fault.FailNth(logoutSaveStatement, 1)
	leaveWorld(t, srv, c)
	if !strings.Contains(srv.LogText(), "save player; held for retry") {
		t.Fatalf("precondition failed: the logout save did not fail; log:\n%s", srv.LogText())
	}
	if _, held := srv.CharacterSaves.Held(objID); !held {
		t.Fatal("failed logout save is not held for a retry")
	}

	// The selection writes the held save before reading the row; it fails
	// again, and the selection still goes on from the row as stored.
	fault.FailNth(logoutSaveStatement, 1)
	relogin := srv.DialClient(t, "player1", 1)
	frames := startInWorld(t, relogin)
	if !strings.Contains(srv.LogText(), "select character: write held character save") {
		t.Fatalf("the selection did not retry the held save; log:\n%s", srv.LogText())
	}
	if _, held := srv.CharacterSaves.Held(objID); held {
		t.Fatal("held save outlived the selection that loaded the stored row")
	}
	assertSkillList(t, frames[7], skillListEntry{passive: 0, level: 1, id: 3})
	assertKnownSkills(t, srv, objID, map[int]int{3: 1})
	if sp, _ := characterRow(t, srv, objID); sp != 0 {
		t.Fatalf("stored sp after the relog = %d, want 0 (the skill row is there, so its cost must be too)", sp)
	}
}

// TestFailedLogoutSaveIsRetriedAndLands fails the logout's character save
// once: the save is held rather than dropped, and the next retry writes it,
// marking the row offline as the lost save would have.
func TestFailedLogoutSaveIsRetriedAndLands(t *testing.T) {
	t.Parallel()
	fault := &dbtest.Fault{}
	srv, c, objID := bootLearner(t, append(generalLearnOpts(t, 50),
		gameservertest.WithCapturedLog(), gameservertest.WithDBFault(fault))...)
	startInWorld(t, c)
	if _, online := characterRow(t, srv, objID); online != 1 {
		t.Fatalf("precondition failed: row online = %d in game, want 1", online)
	}

	fault.FailNth(logoutSaveStatement, 1)
	leaveWorld(t, srv, c)
	if _, online := characterRow(t, srv, objID); online != 1 {
		t.Fatalf("precondition failed: row online = %d after the failed save, want 1 (unwritten)", online)
	}
	st, held := srv.CharacterSaves.Held(objID)
	if !held || st.ID != objID {
		t.Fatalf("held save = %+v, %v; want character %d's", st, held, objID)
	}

	srv.CharacterSaves.Retry()
	srv.FlushPersistence(t)
	if _, online := characterRow(t, srv, objID); online != 0 {
		t.Fatalf("row online = %d after the retry, want 0: the held save did not land", online)
	}
	if _, held := srv.CharacterSaves.Held(objID); held {
		t.Fatal("landed save is still held")
	}

	// The character comes back as usual once its save landed.
	relogin := srv.DialClient(t, "player1", 1)
	startInWorld(t, relogin)
}

// TestFailedSkillStateReadKeepsStoredRows fails the read of the saved
// effects and reuse timers at selection. The selection goes on without
// them, and no later save of the session, the autosave or the logout's,
// touches the stored rows; the next session reads them as usual.
func TestFailedSkillStateReadKeepsStoredRows(t *testing.T) {
	t.Parallel()
	fault := &dbtest.Fault{}
	srv := gameservertest.Boot(t,
		gameservertest.WithCharacter("Newbie", 5, 0),
		gameservertest.WithWantChars(1),
		gameservertest.WithCapturedLog(),
		gameservertest.WithDBFault(fault),
	)
	c, objID := srv.Client, srv.SoleObjectID(t)
	ctx := context.Background()
	reuseEnds := gameservertest.BootTime().Add(time.Hour).UnixMilli()
	if _, err := srv.DB.ExecContext(ctx,
		`INSERT INTO character_skills_save (char_obj_id, skill_id, skill_level, effect_count, effect_cur_time, reuse_delay, systime, restore_type, class_index, buff_index) VALUES (?,?,?,?,?,?,?,?,?,?)`,
		objID, 248, 3, 0, 0, 3_600_000, reuseEnds, 1, 0, 0); err != nil {
		t.Fatalf("seed saved reuse timer: %v", err)
	}
	stored := func() []string {
		t.Helper()
		srv.FlushPersistence(t)
		rows, err := srv.DB.QueryContext(ctx,
			`SELECT CONCAT_WS('/', skill_id, skill_level, reuse_delay, systime, restore_type, buff_index) FROM character_skills_save WHERE char_obj_id = ? ORDER BY buff_index`, objID)
		if err != nil {
			t.Fatalf("read saved skill state: %v", err)
		}
		defer rows.Close()
		var out []string
		for rows.Next() {
			var row string
			if err := rows.Scan(&row); err != nil {
				t.Fatalf("scan saved skill state: %v", err)
			}
			out = append(out, row)
		}
		if err := rows.Err(); err != nil {
			t.Fatalf("read saved skill state: %v", err)
		}
		return out
	}
	before := stored()
	if len(before) != 1 {
		t.Fatalf("precondition failed: seeded rows = %v, want 1", before)
	}

	fault.FailNth(skillStateListStatement, 1)
	startInWorld(t, c)
	if !strings.Contains(srv.LogText(), "select character: restore skill state") {
		t.Fatalf("precondition failed: the skill-state read did not fail; log:\n%s", srv.LogText())
	}

	srv.TickAutosave(t)
	if got := stored(); !slices.Equal(got, before) {
		t.Fatalf("rows after the autosave = %v, want them untouched: %v", got, before)
	}
	leaveWorld(t, srv, c)
	if got := stored(); !slices.Equal(got, before) {
		t.Fatalf("rows after the logout save = %v, want them untouched: %v", got, before)
	}

	// The next session reads, and so consumes, the rows as usual.
	relogin := srv.DialClient(t, "player1", 1)
	startInWorld(t, relogin)
	if got := stored(); len(got) != 0 {
		t.Fatalf("rows after a selection that read them = %v, want them consumed", got)
	}
}
