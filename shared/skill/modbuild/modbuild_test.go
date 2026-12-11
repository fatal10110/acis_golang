package modbuild

import (
	"testing"

	"github.com/fatal10110/acis_golang/shared/model/item"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
	"github.com/fatal10110/acis_golang/shared/skill/conditions"
	"github.com/fatal10110/acis_golang/shared/skill/modifier"
	"github.com/fatal10110/acis_golang/shared/skill/stat"
)

// plainActor is a stat owner that can answer no condition.
type plainActor struct{}

func (plainActor) STR() int          { return 0 }
func (plainActor) CON() int          { return 0 }
func (plainActor) DEX() int          { return 0 }
func (plainActor) INT() int          { return 0 }
func (plainActor) WIT() int          { return 0 }
func (plainActor) MEN() int          { return 0 }
func (plainActor) Level() int        { return 80 }
func (plainActor) LevelMod() float64 { return 1 }
func (plainActor) IsSummon() bool    { return false }

// wearer is a stat owner that also answers the one condition these tests
// ask: what it wears. Any other condition method panics.
type wearer struct {
	conditions.PlayerActor
	mask int
}

func (wearer) STR() int                      { return 0 }
func (wearer) CON() int                      { return 0 }
func (wearer) DEX() int                      { return 0 }
func (wearer) INT() int                      { return 0 }
func (wearer) WIT() int                      { return 0 }
func (wearer) MEN() int                      { return 0 }
func (wearer) Level() int                    { return 80 }
func (wearer) LevelMod() float64             { return 1 }
func (wearer) IsSummon() bool                { return false }
func (w wearer) IsWearingType(mask int) bool { return w.mask&mask != 0 }

var (
	_ stat.Actor             = wearer{}
	_ conditions.PlayerActor = wearer{}
)

var lightMask = int(item.ArmorLight.Mask())

func usingLight() modelskill.Condition {
	return modelskill.Condition{Kind: "using", Attrs: map[string]string{"kind": "LIGHT"}}
}

// mastery is a passive with one gated func, one with an attached <cond> and
// one unconditioned.
func mastery() modelskill.Definition {
	gate := usingLight()
	return modelskill.Definition{
		ID: 142, Level: 1, Activation: modelskill.ActivationPassive,
		Funcs: []modelskill.FuncTemplate{
			{Op: modelskill.FuncAdd, Stat: "pDef", Value: 3, Condition: &gate},
			{Op: modelskill.FuncAdd, Stat: "pDef", Value: 5, AttachCondition: &modelskill.ConditionClause{Root: usingLight()}},
			{Op: modelskill.FuncAdd, Stat: "pDef", Value: 7},
		},
	}
}

func pDef(mods []modifier.Mod[Owner], actor stat.Actor) float64 {
	calc := modifier.NewCalculator[Owner](nil)
	for _, m := range mods {
		calc.AddMod(m)
	}
	return calc.Calc(actor, 100, nil, nil)
}

func TestPlainOwnerPassiveGatedByWornArmor(t *testing.T) {
	t.Parallel()
	mods, err := PassiveFuncs(mastery(), OwnerSkill)
	if err != nil {
		t.Fatal(err)
	}
	for name, tc := range map[string]struct {
		mask int
		want float64
	}{
		"light armor": {lightMask, 115},
		"no armor":    {0, 107},
	} {
		actor := wearer{mask: tc.mask}
		if got := pDef(Attachable(mods, actor), actor); got != tc.want {
			t.Errorf("%s: pDef = %v, want %v", name, got, tc.want)
		}
		if got := Unevaluable(mods, actor); got != nil {
			t.Errorf("%s: unevaluable = %v, want none", name, got)
		}
	}
}

// A holder that cannot answer conditions is told which mods it would lose.
func TestUnevaluableReportsEveryConditionedMod(t *testing.T) {
	t.Parallel()
	mods, err := PassiveFuncs(mastery(), OwnerSkill)
	if err != nil {
		t.Fatal(err)
	}
	for name, actor := range map[string]stat.Actor{"stat actor only": plainActor{}, "no actor": nil} {
		got := Unevaluable(mods, actor)
		if len(got) != 2 || got[0].Value != 3 || got[1].Value != 5 {
			t.Errorf("%s: unevaluable = %+v, want the gated and the attach-conditioned mods", name, got)
		}
	}
	if got := Unevaluable(mods[2:], plainActor{}); got != nil {
		t.Errorf("unconditioned mods: unevaluable = %+v, want none", got)
	}
}

func TestItemGatedModifierIsUnevaluableWithoutConditionActor(t *testing.T) {
	t.Parallel()
	tmpl := &item.Template{ID: 1, Modifiers: []item.StatModifier{
		{Op: item.FuncAdd, Stat: "pDef", Value: 3, Condition: &item.Condition{Kind: "using", Attrs: map[string]string{"kind": "LIGHT"}}},
		{Op: item.FuncAdd, Stat: "pDef", Value: 7},
	}}
	mods, err := ItemModifierFuncs(ItemOwner{Tmpl: tmpl}, OwnerItem)
	if err != nil {
		t.Fatal(err)
	}
	if got := Unevaluable(mods, plainActor{}); len(got) != 1 || got[0].Value != 3 {
		t.Errorf("unevaluable = %+v, want the gated mod", got)
	}
}

// An item owner is its instance alone, and its enchant level is read live.
func TestPlainOwnerItem(t *testing.T) {
	t.Parallel()
	worn := &item.Instance{ObjectID: 1}
	other := &item.Instance{ObjectID: 2}
	tmpl := &item.Template{ID: 1, Modifiers: []item.StatModifier{{Op: item.FuncEnchant, Stat: "pDef"}}}

	mods, err := ItemModifierFuncs(ItemOwner{Inst: worn, Tmpl: tmpl}, OwnerItem)
	if err != nil {
		t.Fatal(err)
	}
	if got := pDef(mods, plainActor{}); got != 100 {
		t.Errorf("unenchanted pDef = %v, want 100", got)
	}
	worn.EnchantLevel = 5
	if got := pDef(mods, plainActor{}); got != 109 {
		t.Errorf("+5 pDef = %v, want 109", got)
	}

	owner := mods[0].Owner
	if !owner.Is(OwnerItem(ItemOwner{Inst: worn})) {
		t.Error("the same instance without a template should be the same owner")
	}
	for name, o := range map[string]Owner{
		"another instance":       OwnerItem(ItemOwner{Inst: other, Tmpl: tmpl}),
		"the instance's augment": OwnerAugmentation(worn),
		"a skill":                OwnerSkill(modelskill.Ref{ID: 1, Level: 1}),
		"the zero owner":         {},
	} {
		if owner.Is(o) || o.Is(owner) {
			t.Errorf("item owner equals %s", name)
		}
	}
}
