package creaturestat_test

import (
	"testing"

	"github.com/fatal10110/acis_golang/shared/model/item"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
	"github.com/fatal10110/acis_golang/shared/skill/conditions"
	"github.com/fatal10110/acis_golang/shared/skill/creaturestat"
	"github.com/fatal10110/acis_golang/shared/skill/funcs"
	"github.com/fatal10110/acis_golang/shared/skill/modbuild"
	"github.com/fatal10110/acis_golang/shared/skill/modifier"
	"github.com/fatal10110/acis_golang/shared/skill/stat"
)

func plainPassive(id modelskill.ID, fns ...modelskill.FuncTemplate) *modelskill.Definition {
	return &modelskill.Definition{ID: id, Level: 1, Activation: modelskill.ActivationPassive, Funcs: fns}
}

func plainArmor(slot item.Slot, kind item.ArmorType, crystal item.CrystalType) creaturestat.PlayerWornItem {
	tmpl := &item.Template{Kind: item.KindArmor, Slot: slot, Crystal: crystal, Armor: &item.ArmorDetail{Type: kind}}
	return creaturestat.PlayerWornItem{Item: modbuild.ItemOwner{Inst: &item.Instance{}, Tmpl: tmpl}}
}

func plainInput() creaturestat.PlayerInput {
	return creaturestat.PlayerInput{
		Template: creaturestat.PlayerTemplate{STR: 40, CON: 43, DEX: 30, INT: 21, WIT: 11, MEN: 25, PAtk: 4, PDef: 80, MAtk: 6, MDef: 41, RunSpeed: 115},
		Level:    40,
	}
}

func TestPlainPlayerReportsConditionsItCannotAsk(t *testing.T) {
	heavy := &modelskill.Condition{Kind: "using", Attrs: map[string]string{"kind": "HEAVY"}}
	in := plainInput()
	in.Skills = []*modelskill.Definition{plainPassive(1,
		modelskill.FuncTemplate{Op: modelskill.FuncAdd, Stat: "maxHp", Value: 100, Condition: heavy},
		modelskill.FuncTemplate{Op: modelskill.FuncAdd, Stat: "maxHp", Value: 7},
	)}
	in.Worn = []creaturestat.PlayerWornItem{
		plainArmor(item.SlotChest, item.ArmorHeavy, item.CrystalNone),
		plainArmor(item.SlotLegs, item.ArmorHeavy, item.CrystalNone),
	}
	maxHP := func(in creaturestat.PlayerInput, wantUnevaluated int) float64 {
		t.Helper()
		p, unevaluated, err := creaturestat.NewPlainPlayer(in)
		if err != nil {
			t.Fatal(err)
		}
		if len(unevaluated) != wantUnevaluated {
			t.Fatalf("unevaluated = %d modifiers, want %d", len(unevaluated), wantUnevaluated)
		}
		if (p.Self == nil) != (in.Situation == nil) {
			t.Fatalf("Self = %v with situation %v", p.Self, in.Situation)
		}
		return creaturestat.PlayerMaxHP(p.Chain, p.Facts, 1000)
	}

	without := maxHP(in, 1)
	in.Situation = &creaturestat.PlayerSituation{}
	with := maxHP(in, 0)
	// The gated modifier adds its amount only where it can be asked.
	if with-without != 100 {
		t.Fatalf("max HP with a situation = %v, without = %v, want 100 apart", with, without)
	}
	// A chest piece alone is not worn armor of its type.
	in.Worn = in.Worn[:1]
	if got := maxHP(in, 0); got != without {
		t.Fatalf("max HP in a chest piece alone = %v, want %v", got, without)
	}
}

func TestPlainPlayerEffectConditionsAreTakenAsAttached(t *testing.T) {
	fns, err := modbuild.StatFuncs(modbuild.OwnerSkill(modelskill.Ref{ID: 2, Level: 1}), []modelskill.FuncTemplate{{
		Op: modelskill.FuncAdd, Stat: "maxHp", Value: 100,
		AttachCondition: &modelskill.ConditionClause{Root: modelskill.Condition{Kind: "player", Attrs: map[string]string{"hp": "50"}}},
	}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	plain := plainInput()
	bare, _, err := creaturestat.NewPlainPlayer(plain)
	if err != nil {
		t.Fatal(err)
	}
	plain.Effects = fns
	buffed, unevaluated, err := creaturestat.NewPlainPlayer(plain)
	if err != nil {
		t.Fatal(err)
	}
	gain := creaturestat.PlayerMaxHP(buffed.Chain, buffed.Facts, 1000) - creaturestat.PlayerMaxHP(bare.Chain, bare.Facts, 1000)
	if len(unevaluated) != 0 || gain != 100 {
		t.Fatalf("gain = %v with %d unevaluated, want the effect's 100 and none", gain, len(unevaluated))
	}
}

// TestPlainPlayerAttachConditions proves a worn item's or a passive's
// modifier counts only where its attached <cond> holds: an item's is tested
// with the player as its target, a passive's with none.
func TestPlainPlayerAttachConditions(t *testing.T) {
	level := func(n string) map[string]string { return map[string]string{"level": n} }
	knows := map[string]string{"active_skill_id": "1"}
	ofItem := func(kind string, attrs map[string]string, v float64) item.StatModifier {
		return item.StatModifier{
			Op: item.FuncAdd, Stat: "gainMp", Value: v,
			AttachCondition: &item.UseCondition{Root: item.Condition{Kind: kind, Attrs: attrs}},
		}
	}
	ofSkill := func(kind string, attrs map[string]string, v float64) modelskill.FuncTemplate {
		return modelskill.FuncTemplate{
			Op: modelskill.FuncAdd, Stat: "gainMp", Value: v,
			AttachCondition: &modelskill.ConditionClause{Root: modelskill.Condition{Kind: kind, Attrs: attrs}},
		}
	}
	helmet := plainArmor(item.SlotHead, item.ArmorLight, item.CrystalNone)
	helmet.Item.Tmpl.Modifiers = []item.StatModifier{
		ofItem("player", level("40"), 1),
		ofItem("player", level("41"), 2),
		ofItem("target", knows, 4),
	}
	in := plainInput() // level 40
	in.Worn = []creaturestat.PlayerWornItem{helmet}
	in.Skills = []*modelskill.Definition{plainPassive(1,
		ofSkill("player", level("40"), 8),
		ofSkill("player", level("41"), 16),
		ofSkill("target", knows, 32),
	)}
	in.Situation = &creaturestat.PlayerSituation{}
	p, unevaluated, err := creaturestat.NewPlainPlayer(in)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := creaturestat.PlayerRechargeMP(p.Chain, p.Facts, 0), float64(1+4+8); got != want || len(unevaluated) != 0 {
		t.Fatalf("recharge = %v with %d unevaluated, want %v and none", got, len(unevaluated), want)
	}
}

// TestPlainPlayerModifierOrder pins the canonical order: additions that round
// differently by order give the same bits however the skills are listed.
func TestPlainPlayerModifierOrder(t *testing.T) {
	add := func(id modelskill.ID, v float64) *modelskill.Definition {
		return plainPassive(id, modelskill.FuncTemplate{Op: modelskill.FuncAdd, Stat: "gainMp", Value: v})
	}
	a, b, c := add(1, 0.1), add(2, 0.2), add(3, 0.3)
	for _, skills := range [][]*modelskill.Definition{{a, b, c}, {c, b, a}, {b, c, a}} {
		in := plainInput()
		in.Skills = skills
		p, _, err := creaturestat.NewPlainPlayer(in)
		if err != nil {
			t.Fatal(err)
		}
		x, y, z := 0.1, 0.2, 0.3
		if got, want := creaturestat.PlayerRechargeMP(p.Chain, p.Facts, 0), x+y+z; got != want {
			t.Fatalf("recharge = %v, want %v (ascending skill id)", got, want)
		}
	}
}

func TestPlainPlayerRejectsImpossibleInput(t *testing.T) {
	ring := plainArmor(item.SlotLRFinger, item.ArmorNone, item.CrystalNone)
	chest := plainArmor(item.SlotChest, item.ArmorLight, item.CrystalNone)
	for name, change := range map[string]func(*creaturestat.PlayerInput){
		"three rings":     func(in *creaturestat.PlayerInput) { in.Worn = []creaturestat.PlayerWornItem{ring, ring, ring} },
		"two chest items": func(in *creaturestat.PlayerInput) { in.Worn = []creaturestat.PlayerWornItem{chest, chest} },
		"no slot": func(in *creaturestat.PlayerInput) {
			in.Worn = []creaturestat.PlayerWornItem{plainArmor(item.SlotNone, item.ArmorNone, item.CrystalNone)}
		},
		"no template": func(in *creaturestat.PlayerInput) { in.Worn = []creaturestat.PlayerWornItem{{}} },
		"skill twice": func(in *creaturestat.PlayerInput) {
			in.Skills = []*modelskill.Definition{plainPassive(1), plainPassive(1)}
		},
		"nil skill": func(in *creaturestat.PlayerInput) { in.Skills = []*modelskill.Definition{nil} },
	} {
		in := plainInput()
		change(&in)
		if _, _, err := creaturestat.NewPlainPlayer(in); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

func TestPlainPlayerHennaAndSecondRing(t *testing.T) {
	in := plainInput()
	in.Henna = creaturestat.PlayerHenna{STR: 4, CON: -3, DEX: 2, INT: -1, WIT: 1, MEN: 5}
	ring := plainArmor(item.SlotLRFinger, item.ArmorNone, item.CrystalNone)
	in.Worn = []creaturestat.PlayerWornItem{ring, ring}
	p, _, err := creaturestat.NewPlainPlayer(in)
	if err != nil {
		t.Fatal(err)
	}
	f := p.Facts
	if got, want := [6]int{f.STR(), f.CON(), f.DEX(), f.INT(), f.WIT(), f.MEN()}, [6]int{44, 40, 32, 20, 12, 30}; got != want {
		t.Fatalf("attributes = %v, want %v", got, want)
	}
	if !f.Wears(funcs.SlotLFinger) || !f.Wears(funcs.SlotRFinger) {
		t.Fatal("the two rings do not wear both fingers")
	}
}

func TestPlayerGradePenalty(t *testing.T) {
	armor := func(slot item.Slot, crystal item.CrystalType) *item.Template {
		return plainArmor(slot, item.ArmorLight, crystal).Item.Tmpl
	}
	sword := &item.Template{Kind: item.KindWeapon, Crystal: item.CrystalC, Weapon: &item.WeaponDetail{}}
	arrows := &item.Template{Kind: item.KindEtcItem, Crystal: item.CrystalS, EtcItem: &item.EtcItemDetail{Type: item.EtcItemArrow}}
	for _, tc := range []struct {
		name      string
		expertise int
		worn      []*item.Template
		weapon    bool
		armor     int
	}{
		{"nothing worn", 0, nil, false, 0},
		{"within grade", int(item.CrystalC), []*item.Template{sword, armor(item.SlotHead, item.CrystalC)}, false, 0},
		{"weapon and a helmet over", int(item.CrystalD), []*item.Template{sword, armor(item.SlotHead, item.CrystalC), arrows}, true, 1},
		{"full body counts twice", 0, []*item.Template{armor(item.SlotFullArmor, item.CrystalD)}, false, 2},
		{"capped at four", 0, []*item.Template{
			armor(item.SlotFullArmor, item.CrystalD), armor(item.SlotHead, item.CrystalD),
			armor(item.SlotGloves, item.CrystalD), armor(item.SlotFeet, item.CrystalD),
		}, false, 4},
	} {
		weapon, count := creaturestat.PlayerGradePenalty(tc.expertise, tc.worn)
		if weapon != tc.weapon || count != tc.armor {
			t.Errorf("%s: penalty = %v, %d, want %v, %d", tc.name, weapon, count, tc.weapon, tc.armor)
		}
	}
}

func TestPlainFinalsAllocateNothing(t *testing.T) {
	in := plainInput()
	in.Situation = &creaturestat.PlayerSituation{}
	in.Skills = []*modelskill.Definition{plainPassive(1, modelskill.FuncTemplate{Op: modelskill.FuncAdd, Stat: "pAtk", Value: 3})}
	p, _, err := creaturestat.NewPlainPlayer(in)
	if err != nil {
		t.Fatal(err)
	}
	if n := testing.AllocsPerRun(100, func() { creaturestat.PlayerPAtk(p.Chain, p.Facts, p.Self) }); n != 0 {
		t.Errorf("player P.Atk. allocates %v times", n)
	}
	npc, _, err := creaturestat.NewPlainNPC(creaturestat.NPCInput{Level: 20, STR: 40, Numbers: creaturestat.NPCNumbers{PAtk: 50}})
	if err != nil {
		t.Fatal(err)
	}
	if n := testing.AllocsPerRun(100, func() { creaturestat.NPCPAtk(npc.Chain, npc.Facts, nil) }); n != 0 {
		t.Errorf("NPC P.Atk. allocates %v times", n)
	}
}

func TestPlainNPCReportsConditionsItCannotAsk(t *testing.T) {
	night := &modelskill.Condition{Kind: "game", Attrs: map[string]string{"night": "true"}}
	in := creaturestat.NPCInput{
		Level: 20,
		// A template passive applies whatever its activation.
		Passives: []*modelskill.Definition{{ID: 1, Level: 1, Funcs: []modelskill.FuncTemplate{
			{Op: modelskill.FuncAdd, Stat: "maxHp", Value: 100, Condition: night},
		}}},
		Numbers: creaturestat.NPCNumbers{MaxHP: 500},
	}
	hp := func() (float64, []modifier.Mod[modbuild.Owner], conditions.Actor) {
		t.Helper()
		n, unevaluated, err := creaturestat.NewPlainNPC(in)
		if err != nil {
			t.Fatal(err)
		}
		return creaturestat.NPCMaxHP(n.Chain, n.Facts), unevaluated, n.Self
	}
	without, unevaluated, self := hp()
	if len(unevaluated) != 1 || unevaluated[0].Stat != stat.MaxHP || self != nil {
		t.Fatalf("without a situation: unevaluated = %+v, self = %v", unevaluated, self)
	}
	in.Situation = &creaturestat.NPCSituation{Situation: creaturestat.Situation{Night: true}, TemplateID: 20001}
	with, unevaluated, self := hp()
	if len(unevaluated) != 0 || with <= without {
		t.Fatalf("at night: max HP = %v (day-blind %v), unevaluated = %d", with, without, len(unevaluated))
	}
	if id, ok := self.TargetID(); !ok || id != 20001 {
		t.Fatalf("TargetID = %d, %v, want 20001", id, ok)
	}
}
