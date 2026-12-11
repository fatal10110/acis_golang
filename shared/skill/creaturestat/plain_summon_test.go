package creaturestat_test

import (
	"testing"

	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
	"github.com/fatal10110/acis_golang/shared/skill/creaturestat"
)

func TestPlainSummonReportsConditionsItCannotAsk(t *testing.T) {
	night := &modelskill.Condition{Kind: "game", Attrs: map[string]string{"night": "true"}}
	in := creaturestat.SummonInput{
		Level: 20,
		Passives: []*modelskill.Definition{{ID: 1, Level: 1, Funcs: []modelskill.FuncTemplate{
			{Op: modelskill.FuncAdd, Stat: "maxHp", Value: 100, Condition: night},
		}}},
		Numbers: creaturestat.SummonNumbers{MaxHP: 500},
	}
	build := func() (float64, int, bool) {
		t.Helper()
		s, unevaluated, err := creaturestat.NewPlainSummon(in)
		if err != nil {
			t.Fatal(err)
		}
		return creaturestat.SummonMaxHP(s.Chain, s.Facts), len(unevaluated), s.Self == nil
	}
	without, n, noSelf := build()
	if n != 1 || !noSelf {
		t.Fatalf("without a situation: unevaluated = %d, no self = %v", n, noSelf)
	}
	in.Situation = &creaturestat.SummonSituation{Situation: creaturestat.Situation{Night: true}}
	with, n, noSelf := build()
	if n != 0 || noSelf || with <= without {
		t.Fatalf("at night: max HP = %v (day-blind %v), unevaluated = %d, no self = %v", with, without, n, noSelf)
	}
}

func TestPlainSummonIsNoNPCAndReadsTemplateSkills(t *testing.T) {
	s, _, err := creaturestat.NewPlainSummon(creaturestat.SummonInput{
		Situation: &creaturestat.SummonSituation{Skills: map[int]int{4001: 3}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if id, ok := s.Self.TargetID(); ok {
		t.Fatalf("TargetID = %d, true: a summon is no NPC", id)
	}
	if r, ok := s.Self.RaceOrdinal(); ok {
		t.Fatalf("RaceOrdinal = %d, true: a summon is no NPC", r)
	}
	if level, ok := s.Self.ActiveSkillLevel(4001); !ok || level != 3 {
		t.Fatalf("ActiveSkillLevel(4001) = %d, %v, want 3", level, ok)
	}
	if s.Self.IsRiding() || s.Self.IsFlying() {
		t.Fatal("a summon neither rides nor flies")
	}
}

func TestPlainSummonDefaultsMissingAttributesAndLevel(t *testing.T) {
	s, _, err := creaturestat.NewPlainSummon(creaturestat.SummonInput{})
	if err != nil {
		t.Fatal(err)
	}
	f := s.Facts
	got := [...]int{f.STR(), f.CON(), f.DEX(), f.INT(), f.WIT(), f.MEN()}
	if want := [...]int{40, 21, 30, 20, 43, 20}; got != want {
		t.Fatalf("default attributes = %v, want %v", got, want)
	}
	if f.Level() != 1 || !f.IsSummon() {
		t.Fatalf("level = %d, summon = %v, want 1, true", f.Level(), f.IsSummon())
	}
}

func TestPlainSummonFinalsAllocateNothing(t *testing.T) {
	s, _, err := creaturestat.NewPlainSummon(creaturestat.SummonInput{Level: 20, STR: 40, Numbers: creaturestat.SummonNumbers{PAtk: 50}})
	if err != nil {
		t.Fatal(err)
	}
	if n := testing.AllocsPerRun(100, func() { creaturestat.SummonPAtk(s.Chain, s.Facts, nil) }); n != 0 {
		t.Errorf("summon P.Atk. allocates %v times", n)
	}
}

func TestPlainSummonRejectsNilPassive(t *testing.T) {
	if _, _, err := creaturestat.NewPlainSummon(creaturestat.SummonInput{Passives: []*modelskill.Definition{nil}}); err == nil {
		t.Fatal("a nil passive definition was accepted")
	}
}
