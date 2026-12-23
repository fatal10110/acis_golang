package sql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"reflect"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/data/sql/sqltest"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/shortcut"
	"github.com/fatal10110/acis_golang/internal/gameserver/skill/effect"
	"github.com/fatal10110/acis_golang/shared/model/location"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
)

// heldRowsText reads every row query selects, as text.
func heldRowsText(t *testing.T, db *sql.DB, query string) [][]string {
	t.Helper()
	rows, err := db.QueryContext(context.Background(), query)
	if err != nil {
		t.Fatalf("%s: %v", query, err)
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		t.Fatal(err)
	}
	out := [][]string{}
	for rows.Next() {
		vals, ptrs := make([]any, len(cols)), make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			t.Fatal(err)
		}
		row := make([]string, len(cols))
		for i, v := range vals {
			if b, ok := v.([]byte); ok {
				v = string(b)
			}
			row[i] = fmt.Sprint(v)
		}
		out = append(out, row)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// TestUnstorableShortcutsAreReported: a shortcut whose slot or id the columns
// refuse is reported refused, which its caller gives up on.
func TestUnstorableShortcutsAreReported(t *testing.T) {
	store := NewShortcutStore(sqltest.SharedDB(t))
	for _, sc := range []shortcut.Shortcut{
		{Slot: -1, Type: shortcut.Action, ID: 5},
		{Slot: 2, Type: shortcut.Action, ID: -1},
	} {
		if err := store.Save(context.Background(), 7302, 0, sc); !errors.Is(err, shortcut.ErrRowRefused) {
			t.Errorf("save slot %d id %d = %v, want %v", sc.Slot, sc.ID, err, shortcut.ErrRowRefused)
		}
	}
}

// TestHeldPlayerWritesRunAgain runs each character write that is held until it
// lands a second time, as one that landed unreported is: it reports no error,
// which would hold it for good, and the rows stay as the first run left them.
func TestHeldPlayerWritesRunAgain(t *testing.T) {
	ctx := context.Background()
	db := sqltest.SharedDB(t)
	const id = 7301
	if _, err := db.ExecContext(ctx, "INSERT INTO characters (account_name, obj_Id, char_name) VALUES ('replay', ?, 'Replay')", id); err != nil {
		t.Fatal(err)
	}
	chars, shortcuts, recipes := NewCharacterStore(db), NewShortcutStore(db), NewRecipeBookStore(db)
	memos, skills, saved := NewMemoStore(db), NewCharacterSkillStore(db), NewSkillSaveStore(db)
	state := []effect.SaveRow{{Skill: modelskill.Ref{ID: 1204, Level: 1}, EffectCount: 1, EffectCurTime: 3, BuffIndex: 1}}
	const row = "SELECT * FROM characters WHERE obj_Id = 7301"

	for _, tc := range []struct {
		name, rows string
		run        func() error
	}{
		{"shortcut", "SELECT * FROM character_shortcuts WHERE char_obj_id = 7301", func() error {
			return shortcuts.Save(ctx, id, 0, shortcut.Shortcut{Slot: 2, Page: 1, Type: shortcut.Action, ID: 5, Level: -1})
		}},
		{"shortcut delete", "SELECT * FROM character_shortcuts WHERE char_obj_id = 7301", func() error { return shortcuts.Delete(ctx, id, 0, 2, 1) }},
		{"recipe", "SELECT * FROM character_recipebook WHERE charId = 7301", func() error { return recipes.Insert(ctx, id, 686) }},
		{"recipe delete", "SELECT * FROM character_recipebook WHERE charId = 7301", func() error { return recipes.Delete(ctx, id, 686) }},
		{"memo", "SELECT * FROM character_memo WHERE charId = 7301", func() error { return memos.SetMemo(ctx, id, "k", "v") }},
		{"memo delete", "SELECT * FROM character_memo WHERE charId = 7301", func() error { return memos.UnsetMemo(ctx, id, "k") }},
		{"skill state", "SELECT * FROM character_skills_save WHERE char_obj_id = 7301", func() error { return saved.Replace(ctx, id, 0, state) }},
		{"skill state clear", "SELECT * FROM character_skills_save WHERE char_obj_id = 7301", func() error {
			_, err := saved.DeleteByCharacter(ctx, id, 0)
			return err
		}},
		{"known skill", "SELECT * FROM character_skills WHERE char_obj_id = 7301", func() error { return skills.SetKnownSkill(ctx, id, 0, 3, 1) }},
		{"known skill delete", "SELECT * FROM character_skills WHERE char_obj_id = 7301", func() error { return skills.DeleteKnownSkill(ctx, id, 0, 3) }},
		{"paid skill", "SELECT s.skill_level, c.level, c.exp, c.sp FROM characters c JOIN character_skills s ON s.char_obj_id = c.obj_Id WHERE c.obj_Id = 7301", func() error {
			return skills.SetKnownSkillPaid(ctx, id, 0, 3, 2, player.Progression{CharLevel: 9, Exp: 900, SP: 70})
		}},
		{"access level", row, func() error { return chars.SetAccessLevel(ctx, id, 7, "Title") }},
		{"offline access level", row, func() error { return chars.SetAccessLevelKeepingTitle(ctx, id, 3) }},
		{"punishment", row, func() error { return chars.SetPunishment(ctx, id, 1, 60000) }},
		{"punishment with a move", row, func() error { return chars.SetPunishmentAt(ctx, id, 2, 90000, location.Location{X: 1, Y: 2, Z: 3}) }},
		{"replaced punishment", row, func() error {
			_, err := chars.ReplacePunishment(ctx, id, 2, 1, 30000)
			return err
		}},
		{"noble", row, func() error { return chars.SetNoble(ctx, id, true) }},
		{"sex", row, func() error { return chars.SetSex(ctx, id, 1) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := heldRowsText(t, db, tc.rows)
			if err := tc.run(); err != nil {
				t.Fatalf("first run: %v", err)
			}
			first := heldRowsText(t, db, tc.rows)
			if reflect.DeepEqual(first, before) {
				t.Fatalf("the first run changed nothing: %v", first)
			}
			if err := tc.run(); err != nil {
				t.Fatalf("second run: %v", err)
			}
			if second := heldRowsText(t, db, tc.rows); !reflect.DeepEqual(second, first) {
				t.Fatalf("rows after the second run = %v, want %v", second, first)
			}
		})
	}
}
