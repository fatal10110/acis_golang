package pets

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/creature"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/pet"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/summon"
	"github.com/fatal10110/acis_golang/internal/gameserver/skill/effect"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
	"github.com/fatal10110/acis_golang/shared/skill/creaturestat"
	"github.com/fatal10110/acis_golang/shared/skill/modbuild"
	"github.com/fatal10110/acis_golang/shared/skill/modifier"
)

const (
	plainSummonPassiveSkill = modelskill.ID(9701)
	plainSummonBuffSkill    = modelskill.ID(9702)
)

// plainSummonPassive is a template passive of a summon: ungated functions on
// the attributes, HP, accuracy, evasion and speeds, and a P.Atk. bonus a
// summon at half its HP or less gets.
func plainSummonPassive() modelskill.Definition {
	lowHP := &modelskill.Condition{Kind: "player", Attrs: map[string]string{"hp": "50"}}
	return modelskill.Definition{
		ID: plainSummonPassiveSkill, Level: 1, Activation: modelskill.ActivationPassive,
		Funcs: []modelskill.FuncTemplate{
			{Op: modelskill.FuncAdd, Stat: "STR", Value: 2},
			{Op: modelskill.FuncAdd, Stat: "DEX", Value: 3},
			{Op: modelskill.FuncMul, Stat: "maxHp", Value: 1.1},
			{Op: modelskill.FuncAdd, Stat: "maxHp", Value: 60},
			{Op: modelskill.FuncAdd, Stat: "accCombat", Value: 4},
			{Op: modelskill.FuncAdd, Stat: "rEvas", Value: 4},
			{Op: modelskill.FuncMul, Stat: "pAtkSpd", Value: 1.08},
			{Op: modelskill.FuncMul, Stat: "mAtkSpd", Value: 1.15},
			{Op: modelskill.FuncMul, Stat: "rCrit", Value: 1.2},
			{Op: modelskill.FuncAdd, Stat: "pAtk", Value: 120, Condition: lowHP},
		},
	}
}

// plainSummonBuff are the functions of an effect on a summon.
func plainSummonBuff() []modelskill.FuncTemplate {
	return []modelskill.FuncTemplate{
		{Op: modelskill.FuncMul, Stat: "mAtk", Value: 1.55},
		{Op: modelskill.FuncAdd, Stat: "runSpd", Value: 33},
		{Op: modelskill.FuncMul, Stat: "mDef", Value: 1.23},
	}
}

// summonSheet is the finals a client reads of a summon.
type summonSheet struct {
	PAtk, PDef, MAtk, MDef, MaxHP, MaxMP, HPRegen  float64
	Accuracy, EvasionRate, CritRate, MagicCritRate float64
	PAtkSpd, MAtkSpd, MoveSpeed                    float64
	STR, CON, DEX, INT, WIT, MEN                   int
}

// plainSummonScenario compares a summon the server runs with the plain one
// built from the same data, as it spawns, hurt and under an effect.
type plainSummonScenario struct {
	actor *summon.Actor
	// numbers and attributes are the template's or the level row's, as the
	// plain input's.
	in creaturestat.SummonInput
	// atkSpd and runSpeed are the template's, for the finals that take them.
	atkSpd   float64
	runSpeed int
}

func (s *plainSummonScenario) server(t *testing.T) summonSheet {
	t.Helper()
	var sheet summonSheet
	runOn(t, s.actor.Queue(), func() {
		a := s.actor
		sheet = summonSheet{
			PAtk: a.PAtk(), PDef: a.PDef(), MAtk: a.MAtk(), MDef: a.MDef(),
			MaxHP: a.MaxHPValue(), MaxMP: a.MaxMPValue(), HPRegen: a.HPRegenRate(),
			Accuracy: a.Accuracy(), EvasionRate: a.EvasionRate(),
			CritRate: a.CriticalRate(), MagicCritRate: a.MagicCriticalRate(),
			PAtkSpd: a.PAtkSpd(s.atkSpd), MAtkSpd: a.MAtkSpd(), MoveSpeed: a.MoveSpeed(),
			STR: a.STR(), CON: a.CON(), DEX: a.DEX(), INT: a.INT(), WIT: a.WIT(), MEN: a.MEN(),
		}
	})
	return sheet
}

// plain builds the plain summon with the server's present situation.
func (s *plainSummonScenario) plain(t *testing.T) summonSheet {
	t.Helper()
	in := s.in
	runOn(t, s.actor.Queue(), func() {
		in.Situation = &creaturestat.SummonSituation{Situation: creaturestat.Situation{
			HPRatio: s.actor.HP() / s.actor.MaxHPValue(),
			MPRatio: s.actor.MPValue() / s.actor.MaxMPValue(),
			Running: s.actor.Running(),
		}}
	})
	if !s.actor.Running() {
		t.Fatal("the summon walks: the plain run speed would be the wrong stance")
	}
	p, unevaluated, err := creaturestat.NewPlainSummon(in)
	if err != nil {
		t.Fatalf("NewPlainSummon: %v", err)
	}
	if len(unevaluated) != 0 {
		t.Fatalf("%d modifiers unevaluated with a situation", len(unevaluated))
	}
	r, f := p.Chain, p.Facts
	return summonSheet{
		PAtk: creaturestat.SummonPAtk(r, f, nil), PDef: creaturestat.SummonPDef(r, f, nil),
		MAtk: creaturestat.SummonMAtk(r, f, nil, nil), MDef: creaturestat.SummonMDef(r, f, nil, nil),
		MaxHP: creaturestat.SummonMaxHP(r, f), MaxMP: creaturestat.SummonMaxMP(r, f),
		HPRegen:  creaturestat.SummonHPRegen(r, f, creature.DefaultRegenMultipliers.HP, 0),
		Accuracy: creaturestat.SummonAccuracy(r, f), EvasionRate: creaturestat.SummonEvasionRate(r, f, nil),
		CritRate: creaturestat.SummonCriticalRate(r, f, nil), MagicCritRate: creaturestat.SummonMagicCriticalRate(r, f, nil, nil),
		PAtkSpd: creaturestat.SummonAttackSpeed(r, f, s.atkSpd, false), MAtkSpd: creaturestat.SummonMagicAttackSpeed(r, f, false),
		MoveSpeed: creaturestat.SummonMoveSpeed(r, f, s.runSpeed, 0, 0),
		STR:       f.STR(), CON: f.CON(), DEX: f.DEX(), INT: f.INT(), WIT: f.WIT(), MEN: f.MEN(),
	}
}

func (s *plainSummonScenario) compare(t *testing.T, stage string) summonSheet {
	t.Helper()
	plain, server := s.plain(t), s.server(t)
	if plain != server {
		t.Fatalf("%s: plain stats differ from the server's\nplain  %+v\nserver %+v", stage, plain, server)
	}
	return plain
}

// run drives the scenario: as spawned, hurt below the passive's HP gate, then
// under an effect.
func (s *plainSummonScenario) run(t *testing.T) {
	t.Helper()
	// Without a situation the passive's HP gate cannot be asked: it is
	// reported, and the finals leave it out.
	_, unevaluated, err := creaturestat.NewPlainSummon(s.in)
	if err != nil {
		t.Fatalf("NewPlainSummon: %v", err)
	}
	if len(unevaluated) != 1 {
		t.Fatalf("%d modifiers unevaluated without a situation, want the one gated P.Atk.", len(unevaluated))
	}

	standing := s.compare(t, "as spawned")
	runOn(t, s.actor.Queue(), func() { s.actor.SetHP(s.actor.MaxHPValue() * 0.3) })
	hurt := s.compare(t, "at low HP")
	if hurt.PAtk <= standing.PAtk {
		t.Fatalf("P.Atk. at low HP = %v, want above %v", hurt.PAtk, standing.PAtk)
	}

	runOn(t, s.actor.Queue(), func() {
		effect.Apply(s.actor, s.actor, effect.Skill{ID: plainSummonBuffSkill, Level: 1, SkillType: "BUFF"},
			[]modelskill.EffectTemplate{{Name: "Buff", Time: 600, Funcs: plainSummonBuff()}})
	})
	buffFuncs, err := modbuild.StatFuncs(modbuild.OwnerSkill(modelskill.Ref{ID: plainSummonBuffSkill, Level: 1}), plainSummonBuff(), nil)
	if err != nil {
		t.Fatalf("buff funcs: %v", err)
	}
	s.in.Effects = []modifier.Mod[modbuild.Owner](buffFuncs)
	buffed := s.compare(t, "buffed")
	if buffed.MAtk <= hurt.MAtk || buffed.MoveSpeed <= hurt.MoveSpeed {
		t.Fatalf("buffed M.Atk. %v and move speed %v, want above %v and %v", buffed.MAtk, buffed.MoveSpeed, hurt.MAtk, hurt.MoveSpeed)
	}
}

func TestPlainPetStatsMatchServer(t *testing.T) {
	t.Parallel()
	wolf := regenWolfTemplate()
	wolf.Passives = []modelskill.Ref{{ID: plainSummonPassiveSkill, Level: 1}}
	h := bootOwnerWithCollarOpts(t, []gameservertest.Option{
		gameservertest.WithNPCs(npc.NewTable([]*npc.Template{wolf, treeTemplate()})),
		gameservertest.WithSkills(petSkillTable(t, plainSummonPassive())),
	})
	saved := pet.State{Level: wolfLevel, Exp: wolfLevelExp, CurHP: wolfMaxHP, CurMP: wolfMaxMP, Fed: wolfMaxMeal}
	if err := h.srv.Pets.Save(t.Context(), h.collarID, saved); err != nil {
		t.Fatalf("seed pets row: %v", err)
	}
	actor, _ := h.spawnWolf(t)

	// A pet's numbers are its level's; its regeneration is the template's.
	row := wolf.Pet.Levels[wolfLevel]
	passive := plainSummonPassive()
	s := &plainSummonScenario{
		actor: actor, atkSpd: wolf.AtkSpd, runSpeed: int(wolf.RunSpeed),
		in: creaturestat.SummonInput{
			Numbers: creaturestat.SummonNumbers{
				MaxHP: row.MaxHP, MaxMP: row.MaxMP, HPRegen: wolf.HPRegen, MPRegen: wolf.MPRegen,
				PAtk: row.PAtk, PDef: row.PDef, MAtk: row.MAtk, MDef: row.MDef, CritRate: wolf.CritRate,
			},
			Level: wolfLevel,
			STR:   wolf.STR, CON: wolf.CON, DEX: wolf.DEX, INT: wolf.INT, WIT: wolf.WIT, MEN: wolf.MEN,
			Passives: []*modelskill.Definition{&passive},
		},
	}
	s.run(t)
}

func TestPlainServitorStatsMatchServer(t *testing.T) {
	t.Parallel()
	// The template leaves CON, INT, WIT and MEN unset: a servitor reads their
	// defaults.
	cat := &npc.Template{
		ID: killableServitorNPCID, TemplateID: killableServitorNPCID, Type: "Servitor", Name: "Kat the Cat", Level: 20,
		STR: 60, DEX: 35,
		HPMax: 500, MPMax: 100, HPRegen: 2.5, MPRegen: 0.9,
		PAtk: 140, PDef: 95, MAtk: 60, MDef: 70, CritRate: 4,
		AtkSpd: 300, RunSpeed: 120, WalkSpeed: 60,
		CollisionRadius: 8, CollisionHeight: 20, CorpseTime: servitorCorpseTime,
		Passives: []modelskill.Ref{{ID: plainSummonPassiveSkill, Level: 1}},
	}
	passive := plainSummonPassive()
	o := bootServitorOwnerWithSkills(t, []modelskill.Definition{passive},
		gameservertest.WithNPCs(npc.NewTable([]*npc.Template{cat})))
	actor := o.summonServitor(t)

	s := &plainSummonScenario{
		actor: actor, atkSpd: cat.AtkSpd, runSpeed: int(cat.RunSpeed),
		in: creaturestat.SummonInput{
			Numbers: creaturestat.SummonNumbers{
				MaxHP: cat.HPMax, MaxMP: cat.MPMax, HPRegen: cat.HPRegen, MPRegen: cat.MPRegen,
				PAtk: cat.PAtk, PDef: cat.PDef, MAtk: cat.MAtk, MDef: cat.MDef, CritRate: cat.CritRate,
			},
			Level: cat.Level,
			STR:   cat.STR, CON: cat.CON, DEX: cat.DEX, INT: cat.INT, WIT: cat.WIT, MEN: cat.MEN,
			Passives: []*modelskill.Definition{&passive},
		},
	}
	s.run(t)
}
