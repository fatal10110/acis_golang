package skill

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
	"github.com/fatal10110/acis_golang/shared/skill/stat"
)

// TestApplyKnownSkillsAttachesPassivesByAscendingID pins #5694: the learned
// skills come back in skill id order (the character_skills primary key), so
// same-phase passive modifiers apply in one fixed order. Float addition is
// not associative, so a different attach order changes the stat.
func TestApplyKnownSkillsAttachesPassivesByAscendingID(t *testing.T) {
	const lowID, highID = 9001, 9002
	// Variables, not constants: constant arithmetic is exact, so only
	// runtime float64 additions show the order dependence.
	base, low, high := 0.3, 0.1, 0.2
	passive := func(id int, v float64) modelskill.Definition {
		return modelskill.Definition{
			ID: modelskill.ID(id), Level: 1, Activation: modelskill.ActivationPassive,
			Funcs: []modelskill.FuncTemplate{{Op: modelskill.FuncAdd, Stat: "weightPenalty", Value: v}},
		}
	}
	// Guard the premise: the two attach orders differ in the last bit.
	want := float64(base+low) + high
	if other := float64(base+high) + low; want == other {
		t.Fatalf("test values do not discriminate attach order: %v == %v", want, other)
	}

	p := NewPersistence(nil, modelskill.NewTable([]modelskill.Definition{passive(lowID, low), passive(highID, high)}))
	// Map iteration order is random per range, so repeat over fresh
	// characters to make a regression fail reliably.
	for i := range 50 {
		c := &player.Character{ID: 1}
		if err := p.applyKnownSkills(c, player.SkillLevels{highID: 1, lowID: 1}); err != nil {
			t.Fatalf("applyKnownSkills() error = %v", err)
		}
		if got := c.CalcStat(stat.WeightPenalty, base); got != want {
			t.Fatalf("round %d: stat = %v, want %v (passives attached out of ascending id order)", i, got, want)
		}
	}
}
