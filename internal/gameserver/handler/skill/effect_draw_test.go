package skill

import (
	"slices"
	"testing"

	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
)

// drawCountingCaster records the bound of every draw made from its combat
// random source and answers 0.
type drawCountingCaster struct {
	positionedFakeActor
	bounds []int
}

func (c *drawCountingCaster) Roll(n int) int {
	c.bounds = append(c.bounds, n)
	return 0
}

// A rolling effect draws once from its caster's source to land, except a
// CANCEL one, which lands without drawing. An effect with no set power draws
// nothing either.
func TestEffectLandingDrawCount(t *testing.T) {
	for _, tc := range []struct {
		name     string
		tmpl     modelskill.EffectTemplate
		draws    []int
		resisted int
	}{
		{name: "cancel", tmpl: modelskill.EffectTemplate{EffectType: "CANCEL", EffectPower: 1, EffectPowerSet: true}},
		{name: "cancel any case", tmpl: modelskill.EffectTemplate{EffectType: "cancel", EffectPowerSet: true}},
		{name: "untyped", tmpl: modelskill.EffectTemplate{EffectPower: 100, EffectPowerSet: true}, draws: []int{100}},
		{name: "typed", tmpl: modelskill.EffectTemplate{EffectType: "DEBUFF", EffectPower: 100, EffectPowerSet: true}, draws: []int{100}},
		{name: "no set power", tmpl: modelskill.EffectTemplate{EffectType: "DEBUFF"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			caster := &drawCountingCaster{positionedFakeActor: positionedFakeActor{fakeActor: fakeActor{objectID: 1}}}
			target := &effectLandingFake{fakeActor: fakeActor{objectID: 2}, list: newTestList(nil)}
			tc.tmpl.Name, tc.tmpl.Time = "Buff", 60

			applyEffects(caster, target, modelskill.Definition{ID: 1, Level: 1}, []modelskill.EffectTemplate{tc.tmpl})

			if !slices.Equal(caster.bounds, tc.draws) {
				t.Errorf("draw bounds = %v, want %v", caster.bounds, tc.draws)
			}
			if got := len(target.list.All()); got != 1 {
				t.Errorf("landed effects = %d, want 1", got)
			}
		})
	}
}
