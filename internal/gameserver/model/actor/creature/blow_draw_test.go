package creature

import (
	"slices"
	"testing"

	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
	"github.com/fatal10110/acis_golang/shared/skill/conditions"
)

// scriptedBlowActor answers each draw with the next scripted roll and records
// the draw's bound.
type scriptedBlowActor struct {
	physicalAttackActor
	rolls  []int
	bounds []int
}

func (a *scriptedBlowActor) Roll(n int) int {
	a.bounds = append(a.bounds, n)
	roll := a.rolls[0]
	a.rolls = a.rolls[1:]
	return roll
}

func (a *scriptedBlowActor) Against(conditions.Actor, conditions.Skill) SkillStats { return a }

// A blow with no base land rate draws nothing; a failed landing roll is the
// blow's only draw; a landed blow also draws its random damage.
func TestResolveBlowInputDrawCount(t *testing.T) {
	for _, tc := range []struct {
		name      string
		landRate  int
		rolls     []int
		bounds    []int
		landed    bool
		randomMul float64
	}{
		{name: "no base land rate"},
		{name: "failed landing roll", landRate: 50, rolls: []int{999}, bounds: []int{1000}},
		{name: "landed", landRate: 50, rolls: []int{0, 3}, bounds: []int{1000, 11}, landed: true, randomMul: 0.98},
	} {
		t.Run(tc.name, func(t *testing.T) {
			attacker := &scriptedBlowActor{physicalAttackActor: physicalAttackActor{id: 1}, rolls: tc.rolls}
			target := &scriptedBlowActor{physicalAttackActor: physicalAttackActor{id: 2, pDef: 50}, rolls: []int{99}}
			def := modelskill.Definition{SkillType: "BLOW"}.WithExtra(modelskill.Extra{BaseLandRate: tc.landRate})

			in, ok := ResolveBlowInput(attacker, target, def, false)

			if !ok || in.Landed != tc.landed || in.RandomMul != tc.randomMul {
				t.Fatalf("ResolveBlowInput() = landed %v, random %v, ok %v; want %v, %v, true", in.Landed, in.RandomMul, ok, tc.landed, tc.randomMul)
			}
			if !slices.Equal(attacker.bounds, tc.bounds) {
				t.Errorf("attacker draw bounds = %v, want %v", attacker.bounds, tc.bounds)
			}
		})
	}
}
