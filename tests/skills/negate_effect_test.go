package skills

import (
	"slices"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
)

// TestNegateEffectStripsSeededEffects casts a skill whose Negate effect, not a
// NEGATE skill type, does the stripping, as Vitalize does. Unlike the NEGATE
// skill, the effect judges a candidate's type and level independently — either
// its skill type or its effect type matches, and either abnormal level may be
// within the gate — and it strips a stack-order-99 effect too.
func TestNegateEffectStripsSeededEffects(t *testing.T) {
	seeds := []modelskill.Definition{
		negateSeed(negSeedWeakPoison, "POISON", "", 2, -1, 1),
		negateSeed(negSeedStrongPoison, "POISON", "", 4, -1, 1),
		negateSeed(negSeedPoisonInDebuff, "DEBUFF", "POISON", 9, 2, 1),
		negateSeed(negSeedBleedInPoison, "POISON", "BLEED", 1, 1, 1),
		negateSeed(negSeedParalyzeTagged, "DEBUFF", "PARALYZE", -1, -1, 1),
		negateSeed(negSeedUndispellable, "POISON", "", 1, -1, 99),
	}
	all := []int{negSeedWeakPoison, negSeedStrongPoison, negSeedPoisonInDebuff, negSeedBleedInPoison, negSeedParalyzeTagged, negSeedUndispellable}
	negate := modelskill.Definition{
		ID:            3202,
		Level:         1,
		Activation:    modelskill.ActivationActive,
		Target:        modelskill.TargetSelf,
		StaticHitTime: true,
		SkillType:     "BUFF",
		AbnormalLevel: -1,
		Effects:       []modelskill.EffectTemplate{{Name: "Negate", StackType: "none"}},
	}.WithExtra(modelskill.Extra{
		EffectAbnormalLevel: -1,
		NegateLevel:         3,
		NegateTypes:         []string{"POISON"},
	})
	want := []int{negSeedStrongPoison, negSeedParalyzeTagged}

	srv := gameservertest.Boot(t,
		gameservertest.WithCharacter("Newbie", 5, 0),
		gameservertest.WithWantChars(1),
		gameservertest.WithSkills(skillPersistence(t, append(slices.Clone(seeds), negate))),
	)
	c, objID := srv.Client, srv.SoleObjectID(t)
	for _, id := range all {
		seedKnownSkill(t, srv, objID, id, 1)
	}
	seedKnownSkill(t, srv, objID, int(negate.ID), 1)
	startInWorld(t, c)
	onPlayerQueue(t, srv, objID, func(pc *player.Character) { pc.SetRollSource(func(int) int { return 0 }) })

	for i, id := range all {
		castSelfUntilIcons(t, c, int32(id), all[:i+1])
	}
	drainUntilQuiet(t, c)

	castSelfUntilIcons(t, c, int32(negate.ID), want)
	// The negating effect itself carries no icon and outlives the strip.
	got := slices.DeleteFunc(negateEffectSkills(t, srv, objID), func(id int) bool { return id == int(negate.ID) })
	if !slices.Equal(got, want) {
		t.Fatalf("effects after negate = %v, want %v", got, want)
	}
}

// TestShippedAntidoteLevelGate casts the shipped potion and Cure Poison skills
// on a player carrying a level 3 and a level 8 poison: each strips only the
// poison within its own negate level.
func TestShippedAntidoteLevelGate(t *testing.T) {
	const weak, strong = negSeedWeakPoison, negSeedStrongPoison
	seeds := []modelskill.Definition{
		negateSeed(weak, "POISON", "", 3, -1, 1),
		negateSeed(strong, "POISON", "", 8, -1, 1),
	}
	for _, tc := range []struct {
		name  string
		skill modelskill.ID
		level int
	}{
		{name: "Antidote", skill: 2042, level: 1},
		{name: "Cure Poison", skill: 1012, level: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			negate := shippedSkill(t, tc.skill, tc.level)
			gate := negate.Extra().NegateLevel
			if gate < 3 || gate >= 8 {
				t.Fatalf("shipped negate level = %d, want one that splits the seeded levels 3 and 8", gate)
			}
			// Both are self-cast here: the level gate, not targeting, is
			// under test.
			negate.Target = modelskill.TargetSelf
			negate.StaticHitTime = true

			srv := gameservertest.Boot(t,
				gameservertest.WithCharacter("Newbie", 40, 0),
				gameservertest.WithWantChars(1),
				gameservertest.WithSkills(skillPersistence(t, append(slices.Clone(seeds), negate))),
			)
			c, objID := srv.Client, srv.SoleObjectID(t)
			for _, id := range []int{weak, strong} {
				seedKnownSkill(t, srv, objID, id, 1)
			}
			seedKnownSkill(t, srv, objID, int(tc.skill), tc.level)
			startInWorld(t, c)
			onPlayerQueue(t, srv, objID, func(pc *player.Character) { pc.SetRollSource(func(int) int { return 0 }) })

			castSelfUntilIcons(t, c, int32(weak), []int{weak})
			castSelfUntilIcons(t, c, int32(strong), []int{weak, strong})
			drainUntilQuiet(t, c)

			castSelfUntilIcons(t, c, int32(tc.skill), []int{strong})
			if got := negateEffectSkills(t, srv, objID); !slices.Equal(got, []int{strong}) {
				t.Fatalf("effects after %s = %v, want %v", tc.name, got, []int{strong})
			}
		})
	}
}
