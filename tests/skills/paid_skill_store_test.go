package skills

import (
	"context"
	"testing"

	modelskill "github.com/fatal10110/acis_golang/internal/gameserver/model/skill"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
)

// storedProgression reads one class's stored level, exp and sp: the
// characters row for class index 0, its character_subclasses row otherwise.
func storedProgression(t *testing.T, srv *gameservertest.Server, objID, classIndex int32) (level int, exp int64, sp int) {
	t.Helper()
	srv.FlushPersistence(t)
	query, args := "SELECT level, exp, sp FROM characters WHERE obj_Id = ?", []any{objID}
	if classIndex != 0 {
		query, args = "SELECT level, exp, sp FROM character_subclasses WHERE char_obj_id = ? AND class_index = ?", []any{objID, classIndex}
	}
	if err := srv.DB.QueryRowContext(context.Background(), query, args...).Scan(&level, &exp, &sp); err != nil {
		t.Fatalf("read class %d progression: %v", classIndex, err)
	}
	return level, exp, sp
}

// TestSubclassLearnStoresItsCostOnTheSubclassRow learns a skill while a
// subclass is active. Before any character save, the subclass's row carries
// the SP the skill cost, next to the skill row of that class index, and the
// base class's row keeps its own SP.
func TestSubclassLearnStoresItsCostOnTheSubclassRow(t *testing.T) {
	t.Parallel()
	const baseSP = 999
	srv, c, objID := bootLearner(t, generalLearnOpts(t, baseSP)...)
	ctx := context.Background()
	// The class played, 0, becomes subclass index 1 over base class 1, at
	// the level and exp the row had, with 50 SP to spend.
	for _, q := range []string{
		"UPDATE characters SET base_class = 1 WHERE obj_Id = ?",
		"INSERT INTO character_subclasses (char_obj_id, class_id, exp, sp, level, class_index) SELECT obj_Id, 0, exp, 50, level, 1 FROM characters WHERE obj_Id = ?",
	} {
		if _, err := srv.DB.ExecContext(ctx, q, objID); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	baseLevel, baseExp, _ := storedProgression(t, srv, objID, 0)
	startInWorld(t, c)
	selectTrainer(t, srv, c, objID, 0)

	c.Send(encodeRequestAcquireSkill(3, 1, 0))
	assertSPStatus(t, c.Read(), objID, 0)
	drainUntilQuiet(t, c)

	// character_skills writes run on the persistence worker.
	srv.FlushPersistence(t)
	known, err := srv.KnownSkills.ListKnownSkills(ctx, objID, 1)
	if err != nil {
		t.Fatalf("list subclass known skills: %v", err)
	}
	if known[3] != 1 {
		t.Fatalf("subclass known skills = %v, want skill 3 at level 1", known)
	}
	if level, exp, sp := storedProgression(t, srv, objID, 1); level != baseLevel || exp != baseExp || sp != 0 {
		t.Fatalf("subclass row = level %d exp %d sp %d, want %d/%d/0: the cost lands with the skill row", level, exp, sp, baseLevel, baseExp)
	}
	if _, _, sp := storedProgression(t, srv, objID, 0); sp != baseSP {
		t.Fatalf("base class row sp = %d, want %d untouched", sp, baseSP)
	}
}

// TestEnchantStoresItsCostWithTheSkill enchants a skill whose enchant costs
// exp and SP. Before any character save, the stored row carries both costs
// paid, next to the enchanted skill row.
func TestEnchantStoresItsCostWithTheSkill(t *testing.T) {
	t.Parallel()
	const spCost, expCost = 1_000, 5_000
	srv, c, objID := seedEnchanter(t, 1, gameservertest.WithSkillTrees(&modelskill.Trees{Enchant: []modelskill.EnchantSkill{
		{ID: 1, Level: 101, Exp: expCost, SP: spCost, Rate76: 100},
	}}))
	_, exp0, sp0 := storedProgression(t, srv, objID, 0)
	startInWorld(t, c)
	selectTrainer(t, srv, c, objID, duelistParentClass)

	c.Send(encodeRequestExEnchantSkill(1, 101))
	drainUntilQuiet(t, c)
	assertKnownSkills(t, srv, objID, map[int]int{1: 101})
	if _, exp, sp := storedProgression(t, srv, objID, 0); exp != exp0-expCost || sp != sp0-spCost {
		t.Fatalf("stored exp/sp = %d/%d, want %d/%d: the cost lands with the skill row", exp, sp, exp0-expCost, sp0-spCost)
	}
}
