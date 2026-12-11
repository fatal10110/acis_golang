package xml

import (
	"path/filepath"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	gameskill "github.com/fatal10110/acis_golang/internal/gameserver/skill"
	"github.com/fatal10110/acis_golang/internal/gameserver/skill/effect"
	"github.com/fatal10110/acis_golang/shared/model/skill"
	"github.com/rs/zerolog"
)

// TestShippedDeathPenaltyPassiveBuilds checks that the loaded death penalty
// passive builds its funcs and applies at every level.
func TestShippedDeathPenaltyPassiveBuilds(t *testing.T) {
	t.Parallel()
	dir := datapackPath(t, filepath.Join("data", "xml", "skills"))
	table, err := LoadSkillDefinitions(dir, zerolog.Nop())
	if err != nil {
		t.Fatalf("LoadSkillDefinitions(%q) error: %v", dir, err)
	}

	for level := 1; level <= 15; level++ {
		def, ok := table.Get(5076, level)
		if !ok {
			t.Fatalf("skill 5076 level %d not loaded", level)
		}
		if def.Activation != skill.ActivationPassive {
			t.Fatalf("skill 5076 level %d activation = %v, want passive", level, def.Activation)
		}
		funcs, err := effect.PassiveFuncs(*def)
		if err != nil {
			t.Fatalf("PassiveFuncs(skill 5076 level %d) error: %v", level, err)
		}
		if got, want := len(funcs), 9; got != want {
			t.Fatalf("PassiveFuncs(skill 5076 level %d) = %d funcs, want %d", level, got, want)
		}
	}

	if err := gameskill.NewPersistence(nil, table).ApplyTransientPassiveSkill(&player.Character{}, 5076, 0, 15); err != nil {
		t.Fatalf("ApplyTransientPassiveSkill(skill 5076 level 15) error: %v", err)
	}
}
