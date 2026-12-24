package npcs

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/dbtest"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
)

// TestSubclassChangeWithUnreadSkillStateKeepsStoredRows changes to a
// subclass while the read of its saved effects and reuse timers fails. The
// change goes on without them, and no later save of that class index, the
// autosave or the change back to the base class, touches its stored rows;
// the next change to it reads and consumes them as usual.
func TestSubclassChangeWithUnreadSkillStateKeepsStoredRows(t *testing.T) {
	fault := &dbtest.Fault{}
	var objID int32
	w := bootSubclassWorldWith(t, func(srv *gameservertest.Server, id int32) {
		objID = id
		exec(t, srv, `INSERT INTO character_subclasses (char_obj_id, class_id, exp, sp, level, class_index) VALUES (?, ?, 0, 0, 40, 1)`, id, spellhowler)
		exec(t, srv, `INSERT INTO character_skills_save (char_obj_id, skill_id, skill_level, effect_count, effect_cur_time, reuse_delay, systime, restore_type, class_index, buff_index) VALUES (?,?,?,?,?,?,?,?,?,?)`,
			id, 248, 3, 0, 0, 3_600_000, gameservertest.BootTime().Add(time.Hour).UnixMilli(), 1, 1, 0)
	}, gameservertest.WithDBFault(fault), gameservertest.WithCapturedLog())
	srv := w.srv
	stored := func() []string {
		t.Helper()
		srv.FlushPersistence(t)
		rows, err := srv.DB.QueryContext(context.Background(),
			`SELECT CONCAT_WS('/', skill_id, skill_level, reuse_delay, systime, restore_type, buff_index) FROM character_skills_save WHERE char_obj_id = ? AND class_index = 1 ORDER BY buff_index`, objID)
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

	fault.FailNth("FROM character_skills_save WHERE char_obj_id = ? AND class_index = ? ORDER BY", 1)
	w.changeTo(t, 1)
	if !strings.Contains(srv.LogText(), "class change: load skills") {
		t.Fatalf("precondition failed: the skill-state read did not fail; log:\n%s", srv.LogText())
	}

	srv.TickAutosave(t)
	if got := stored(); !slices.Equal(got, before) {
		t.Fatalf("rows after the autosave = %v, want them untouched: %v", got, before)
	}
	w.changeTo(t, 0)
	if got := stored(); !slices.Equal(got, before) {
		t.Fatalf("rows after the change back to the base class = %v, want them untouched: %v", got, before)
	}

	// A change whose read succeeds consumes the rows as usual.
	w.changeTo(t, 1)
	if got := stored(); len(got) != 0 {
		t.Fatalf("rows after a change that read them = %v, want them consumed", got)
	}
}
