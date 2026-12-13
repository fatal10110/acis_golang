package clan

import (
	"context"
	"strings"
	"testing"

	"github.com/fatal10110/acis_golang/internal/dbtest"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
)

// TestAdminClanSkillSetAllOutlastsSlowRows pins that set all stores every
// clan skill when the rows together take longer than the time one clan row
// write is given: the database is slowed to 150 ms a row, so the 21 rows
// take over 3 s.
func TestAdminClanSkillSetAllOutlastsSlowRows(t *testing.T) {
	w := bootAdminClanWorld(t, 1000)
	if _, err := w.srv.DB.ExecContext(context.Background(),
		`CREATE TRIGGER clan_skill_slow_row BEFORE INSERT ON clan_skills FOR EACH ROW SET @slept = SLEEP(0.15)`); err != nil {
		t.Fatalf("slow clan_skills: %v", err)
	}
	t.Cleanup(func() {
		if _, err := w.srv.DB.ExecContext(context.Background(), `DROP TRIGGER IF EXISTS clan_skill_slow_row`); err != nil {
			t.Errorf("drop trigger: %v", err)
		}
	})

	w.clanSkill(t, "set all")
	if stored := storedClanSkills(t, w.clanWorld); len(stored) != clanSkillCount {
		t.Fatalf("clan_skills after set all = %v, want all %d clan skills", stored, clanSkillCount)
	}
}

// TestAdminClanSkillSetAllOutlastsAStalledRow pins that one row a loaded
// database holds for 2.5 s is still stored: the clan already knows the skill,
// so a row given up on would be lost at the next restart.
func TestAdminClanSkillSetAllOutlastsAStalledRow(t *testing.T) {
	w := bootAdminClanWorld(t, 1000)
	if _, err := w.srv.DB.ExecContext(context.Background(),
		`CREATE TRIGGER clan_skill_stalled_row BEFORE INSERT ON clan_skills FOR EACH ROW SET @slept = SLEEP(IF(NEW.skill_id = 388, 2.5, 0))`); err != nil {
		t.Fatalf("stall clan_skills: %v", err)
	}
	t.Cleanup(func() {
		if _, err := w.srv.DB.ExecContext(context.Background(), `DROP TRIGGER IF EXISTS clan_skill_stalled_row`); err != nil {
			t.Errorf("drop trigger: %v", err)
		}
	})

	w.clanSkill(t, "set all")
	if stored := storedClanSkills(t, w.clanWorld); len(stored) != clanSkillCount {
		t.Fatalf("clan_skills after set all = %v, want all %d clan skills", stored, clanSkillCount)
	}
}

// TestAdminClanSkillSetAllRetriesAFailedRow pins that a row write the
// database fails once is written again, not dropped.
func TestAdminClanSkillSetAllRetriesAFailedRow(t *testing.T) {
	fault := &dbtest.Fault{}
	w := bootAdminClanWorld(t, 1000, gameservertest.WithDBFault(fault), gameservertest.WithCapturedLog())
	fault.FailNth("INSERT INTO clan_skills", 3)

	w.clanSkill(t, "set all")
	if stored := storedClanSkills(t, w.clanWorld); len(stored) != clanSkillCount {
		t.Fatalf("clan_skills after set all = %v, want all %d clan skills", stored, clanSkillCount)
	}
	if log := w.srv.LogText(); !strings.Contains(log, "clan: store clan skill") {
		t.Fatalf("server log lacks the failed write:\n%s", log)
	}
}
