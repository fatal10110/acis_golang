package clan

import (
	"context"
	"testing"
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
