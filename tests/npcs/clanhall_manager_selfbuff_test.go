package npcs

import (
	"testing"
	"time"

	"github.com/rs/zerolog"

	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	"github.com/fatal10110/acis_golang/internal/gameserver/data/sql/sqltest"
	gamexml "github.com/fatal10110/acis_golang/internal/gameserver/data/xml"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/location"
	modelskill "github.com/fatal10110/acis_golang/internal/gameserver/model/skill"
	skillstate "github.com/fatal10110/acis_golang/internal/gameserver/skill"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/internal/testsupport/datapack"
)

// Reference: ClanHallManagerNpcAI.thinkIdle. Once more than 300000 ms passed
// since its last check, a clan hall manager lands on itself skill 4367
// level 1 when its hall has no support magic function (type 9), and 4366
// plus the function's level with one. Folk.addEffect keeps only Buff and
// Debuff effects, so the shipped skills' ManaHealOverTime effects never
// stay on the manager.

// hallBuff is a stand-in clan hall manager buff id whose effect a civilian
// NPC keeps.
func hallBuff(id int) modelskill.Definition {
	return modelskill.Definition{
		ID: modelskill.ID(id), Level: 1, Activation: modelskill.ActivationActive, Target: modelskill.TargetOne, SkillType: "BUFF",
		Effects: []modelskill.EffectTemplate{{Name: "Buff", Time: 1200, StackType: "hall_buff_test", StackOrder: 1}},
	}
}

// TestClanHallManagerSelfBuff: an idling clan hall manager lands its own
// support buff, the one its hall's support magic function level picks; the
// shipped buffs, mana over time, never stay on it.
func TestClanHallManagerSelfBuff(t *testing.T) {
	t.Parallel()
	shipped, err := gamexml.LoadSkillDefinitions(datapack.Path(t, "data", "xml", "skills"), zerolog.Nop())
	if err != nil {
		t.Fatal(err)
	}
	standIn := modelskill.NewTable([]modelskill.Definition{hallBuff(4367), hallBuff(4368)})
	db := sqltest.SharedDB(t)
	end := time.Now().Add(48 * time.Hour).UnixMilli()
	supportMagic := [][5]int64{{9, 2, 2500, hallDayMs, end}}
	for _, tc := range []struct {
		name      string
		defs      *modelskill.Table
		functions [][5]int64
		// want is the buff the manager holds after idling, 0 for none.
		want int
	}{
		{name: "shipped buff without support magic", defs: shipped},
		{name: "shipped buff with support magic level 2", defs: shipped, functions: supportMagic},
		{name: "no support magic", defs: standIn, want: 4367},
		{name: "support magic level 2", defs: standIn, functions: supportMagic, want: 4368},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := bootHallManager(t, hallManagerSetup{
				functions: tc.functions,
				extra: []gameservertest.Option{
					gameservertest.WithAITask(),
					gameservertest.WithSkills(skillstate.NewPersistence(gamesql.NewSkillSaveStore(db), tc.defs, gamesql.NewCharacterSkillStore(db))),
				},
			})
			tmpl := folkTemplate("ClanHallManagerNpc", hallManagerID)
			tmpl.Name, tmpl.MPMax = "Black", 1493
			manager := w.srv.SpawnCastingFolkNPCAt(t, tmpl, location.Location{X: w.at.X + 40, Y: w.at.Y, Z: w.at.Z}, tc.defs)
			if n := len(manager.EffectList().All()); n != 0 {
				t.Fatalf("manager holds %d effects before idling, want none", n)
			}
			w.settleAI(t)
			for _, id := range []int{4367, 4368} {
				level, ok := manager.EffectList().ActiveBySkillID(id)
				if id == tc.want && (!ok || level != 1) {
					t.Fatalf("buff %d = level %d, %v; want level 1 landed", id, level, ok)
				}
				if id != tc.want && ok {
					t.Fatalf("buff %d landed, want %d", id, tc.want)
				}
			}
		})
	}
}
