package effect

import (
	"testing"

	"github.com/fatal10110/acis_golang/shared/model/item"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
	"github.com/fatal10110/acis_golang/shared/skill/conditions"
	"github.com/fatal10110/acis_golang/shared/skill/funcs"
	"github.com/fatal10110/acis_golang/shared/skill/stat"
)

type passingCondition struct{}

func (passingCondition) Test(stat.Actor, conditions.Actor, conditions.Skill) bool { return true }

// benchChain is a chain with a Mod in every phase, a gated one and an item's
// enchant bonus, around a finalize step.
func benchChain() (*Calculator, stat.Actor) {
	skill := ModOwnerSkill(modelskill.Ref{ID: 1, Level: 1})
	weapon := ModOwnerItem(ItemOwner{
		Inst: &item.Instance{ObjectID: 1, EnchantLevel: 6},
		Tmpl: &item.Template{Crystal: item.CrystalS, Weapon: &item.WeaponDetail{Type: item.WeaponBow}},
	})
	c := NewCalculator(funcs.PAtkMod)
	for _, m := range []Mod{
		{Op: OpSet, Value: 100, Owner: weapon},
		{Op: OpBaseMul, Value: 0.1, Owner: skill},
		{Op: OpBaseAdd, Value: 3, Owner: skill},
		{Op: OpEnchant, Owner: weapon},
		{Op: OpMul, Value: 1.15, Owner: skill, Cond: passingCondition{}},
		{Op: OpDiv, Value: 1.05, Owner: skill},
		{Op: OpAdd, Value: 17.3, Owner: skill},
		{Op: OpSub, Value: 2.5, Owner: skill},
		{Op: OpAddMul, Value: 5, Owner: skill},
		{Op: OpSubDiv, Value: 3, Owner: skill},
	} {
		m.Stat = stat.PowerAttack
		c.AddMod(m)
	}
	return &c, oracleActor{attribute: 40, levelMod: 1.29}
}

var benchResult float64

func BenchmarkCalc(b *testing.B) {
	chain, actor := benchChain()
	empty := NewCalculator(nil)
	builtin := NewCalculator(funcs.PAtkMod)
	for _, bc := range []struct {
		name string
		calc *Calculator
	}{
		{"empty", &empty},
		{"builtin", &builtin},
		{"chain", chain},
	} {
		b.Run(bc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				benchResult = bc.calc.Calc(actor, 100, nil, nil)
			}
		})
	}
}

// TestCalcDoesNotAllocate: every stat read goes through Calc, so neither the
// owner type nor an item's enchant read may put anything on the heap.
func TestCalcDoesNotAllocate(t *testing.T) {
	chain, actor := benchChain()
	if n := testing.AllocsPerRun(100, func() { benchResult = chain.Calc(actor, 100, nil, nil) }); n != 0 {
		t.Errorf("Calc allocates %v times per call, want 0", n)
	}
}
