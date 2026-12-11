package creaturestat_test

import (
	"testing"

	"github.com/fatal10110/acis_golang/shared/skill/conditions"
	"github.com/fatal10110/acis_golang/shared/skill/creaturestat"
	"github.com/fatal10110/acis_golang/shared/skill/stat"
)

// chainRun is what a final handed its chain.
type chainRun struct {
	stat   stat.Stat
	base   float64
	target conditions.Actor
	skill  conditions.Skill
}

// recordingChain adds add to the base it is given and keeps what it was run
// with.
type recordingChain struct {
	add float64
	run *chainRun
}

func (c recordingChain) Calc(s stat.Stat, _ stat.Actor, base float64, target conditions.Actor, skill conditions.Skill) float64 {
	*c.run = chainRun{stat: s, base: base, target: target, skill: skill}
	return base + c.add
}

type npcFacts struct {
	*fakeActor
	numbers creaturestat.NPCNumbers
}

func (f npcFacts) NPCNumbers() creaturestat.NPCNumbers { return f.numbers }

type summonFacts struct {
	*fakeActor
	numbers creaturestat.SummonNumbers
}

func (f summonFacts) SummonNumbers() creaturestat.SummonNumbers { return f.numbers }

type target struct{ conditions.Actor }

type skill struct{ conditions.Skill }

func TestFinalsChooseTheBaseAndShapeTheResult(t *testing.T) {
	npc := npcFacts{numbers: creaturestat.NPCNumbers{
		MaxHP: 100.4, MaxMP: 50.4, HPRegen: 3, MPRegen: 2, PAtk: -3, PDef: 40.5, MAtk: 0, MDef: -1,
		CritRate: 600, AttackSpeed: 253, RunSpeed: 120.9, WalkSpeed: 50.9,
	}}
	pet := summonFacts{numbers: creaturestat.SummonNumbers{
		MaxHP: 100.4, MaxMP: 50.4, HPRegen: 3, MPRegen: 2, PAtk: -3, PDef: 0, MAtk: 20, MDef: -1, CritRate: 4,
	}}
	var foe target
	var cast skill

	var run chainRun
	chain := recordingChain{add: 0.25, run: &run}
	for _, tc := range []struct {
		name  string
		final func() float64
		want  float64
		run   chainRun
	}{
		{"npc max HP", func() float64 { return creaturestat.NPCMaxHP(chain, npc) }, 100, chainRun{stat: stat.MaxHP, base: 100.4}},
		{"npc max MP", func() float64 { return creaturestat.NPCMaxMP(chain, npc) }, 50, chainRun{stat: stat.MaxMP, base: 50.4}},
		{"npc HP regen", func() float64 { return creaturestat.NPCHPRegen(chain, npc, 2) }, 6.25, chainRun{stat: stat.RegenerateHPRate, base: 6}},
		{"npc MP regen", func() float64 { return creaturestat.NPCMPRegen(chain, npc, 3) }, 6.25, chainRun{stat: stat.RegenerateMPRate, base: 6}},
		// A non-positive P.Atk stays as it is: only the floor of the stat holds it.
		{"npc P.Atk", func() float64 { return creaturestat.NPCPAtk(chain, npc, foe) }, 1, chainRun{stat: stat.PowerAttack, base: -3, target: foe}},
		{"npc P.Def", func() float64 { return creaturestat.NPCPDef(chain, npc, 2, foe) }, 81, chainRun{stat: stat.PowerDefence, base: 81, target: foe}},
		{"npc M.Atk", func() float64 { return creaturestat.NPCMAtk(chain, npc, foe, cast) }, 1, chainRun{stat: stat.MagicAttack, base: 1, target: foe, skill: cast}},
		{"npc M.Def", func() float64 { return creaturestat.NPCMDef(chain, npc, 3, foe, cast) }, 3, chainRun{stat: stat.MagicDefence, base: 3, target: foe, skill: cast}},
		{"npc critical rate", func() float64 { return creaturestat.NPCCriticalRate(chain, npc, foe) }, 500, chainRun{stat: stat.CriticalRate, base: 600, target: foe}},
		{"npc magic critical rate", func() float64 { return creaturestat.NPCMagicCriticalRate(chain, npc, foe, cast) }, 8.25, chainRun{stat: stat.MCriticalRate, base: 8, target: foe, skill: cast}},
		{"npc attack speed", func() float64 { return float64(creaturestat.NPCAttackSpeed(chain, npc)) }, 253, chainRun{stat: stat.PowerAttackSpeed, base: 253}},
		{"npc run speed", func() float64 { return float64(creaturestat.NPCRunSpeed(chain, npc)) }, 121, chainRun{stat: stat.RunSpeed, base: 120.9}},
		{"npc walking move speed", func() float64 {
			speed, _ := creaturestat.NPCMoveSpeed(chain, npc, false)
			return speed
		}, 50.25, chainRun{stat: stat.RunSpeed, base: 50}},
		{"npc running move speed", func() float64 {
			speed, _ := creaturestat.NPCMoveSpeed(chain, npc, true)
			return speed
		}, 120.25, chainRun{stat: stat.RunSpeed, base: 120}},
		{"npc physical reflect", func() float64 { return creaturestat.NPCReflectChance(chain, npc, false, cast) }, 0.25, chainRun{stat: stat.ReflectSkillPhysic, skill: cast}},
		{"npc magic reflect", func() float64 { return creaturestat.NPCReflectChance(chain, npc, true, cast) }, 0.25, chainRun{stat: stat.ReflectSkillMagic, skill: cast}},

		{"summon max HP", func() float64 { return creaturestat.SummonMaxHP(chain, pet) }, 100, chainRun{stat: stat.MaxHP, base: 100.4}},
		{"summon P.Atk", func() float64 { return creaturestat.SummonPAtk(chain, pet, foe) }, 1, chainRun{stat: stat.PowerAttack, base: 1, target: foe}},
		{"summon P.Def", func() float64 { return creaturestat.SummonPDef(chain, pet, foe) }, 1, chainRun{stat: stat.PowerDefence, base: 1, target: foe}},
		{"summon M.Atk", func() float64 { return creaturestat.SummonMAtk(chain, pet, foe, cast) }, 20, chainRun{stat: stat.MagicAttack, base: 20, target: foe, skill: cast}},
		{"summon M.Def", func() float64 { return creaturestat.SummonMDef(chain, pet, foe, cast) }, 1, chainRun{stat: stat.MagicDefence, base: 1, target: foe, skill: cast}},
		{"summon accuracy", func() float64 { return creaturestat.SummonAccuracy(chain, pet) }, 0.25, chainRun{stat: stat.AccuracyCombat}},
		{"summon critical rate", func() float64 { return creaturestat.SummonCriticalRate(chain, pet, foe) }, 4, chainRun{stat: stat.CriticalRate, base: 4, target: foe}},
		{"summon HP regen unloaded", func() float64 { return creaturestat.SummonHPRegen(chain, pet, 2, 0) }, 6.25, chainRun{stat: stat.RegenerateHPRate, base: 6}},
		// The load scales what the chain gave, not the base.
		{"summon HP regen overloaded", func() float64 { return creaturestat.SummonHPRegen(chain, pet, 2, 4) }, 0.625, chainRun{stat: stat.RegenerateHPRate, base: 6}},
		{"summon MP regen loaded", func() float64 { return creaturestat.SummonMPRegen(chain, pet, 3, 1) }, 3.125, chainRun{stat: stat.RegenerateMPRate, base: 6}},
		{"summon attack speed", func() float64 { return creaturestat.SummonAttackSpeed(chain, pet, 300, false) }, 300.25, chainRun{stat: stat.PowerAttackSpeed, base: 300}},
		{"hungry attack speed", func() float64 { return creaturestat.SummonAttackSpeed(chain, pet, 300, true) }, 150.25, chainRun{stat: stat.PowerAttackSpeed, base: 150}},
		{"hungry casting speed", func() float64 { return creaturestat.SummonMagicAttackSpeed(chain, pet, true) }, 166.75, chainRun{stat: stat.MagicAttackSpeed, base: 166.5}},
		{"summon move speed", func() float64 { return creaturestat.SummonMoveSpeed(chain, pet, 120, 0, 0) }, 120.25, chainRun{stat: stat.RunSpeed, base: 120}},
		// The swamp and then the load scale the base the chain starts from.
		{"summon move speed in a swamp, loaded", func() float64 { return creaturestat.SummonMoveSpeed(chain, pet, 120, -50, 2) }, 30.25, chainRun{stat: stat.RunSpeed, base: 30}},
	} {
		run = chainRun{}
		if got := tc.final(); got != tc.want {
			t.Errorf("%s = %v, want %v", tc.name, got, tc.want)
		}
		if run != tc.run {
			t.Errorf("%s ran the chain with %+v, want %+v", tc.name, run, tc.run)
		}
	}
}

func TestSummonAttributeDefaults(t *testing.T) {
	for s, want := range map[stat.Stat]int{
		stat.StatSTR: 40, stat.StatCON: 21, stat.StatDEX: 30,
		stat.StatINT: 20, stat.StatWIT: 43, stat.StatMEN: 20,
	} {
		if got := creaturestat.SummonAttribute(s, 0); got != want {
			t.Errorf("SummonAttribute(%v, 0) = %d, want %d", s, got, want)
		}
		if got := creaturestat.SummonAttribute(s, 7); got != 7 {
			t.Errorf("SummonAttribute(%v, 7) = %d, want 7", s, got)
		}
	}
}

func TestLevelClamps(t *testing.T) {
	if got := creaturestat.NPCLevel(0); got != 1 {
		t.Errorf("NPCLevel(0) = %d, want 1", got)
	}
	if got := creaturestat.SummonLevel(-3); got != 1 {
		t.Errorf("SummonLevel(-3) = %d, want 1", got)
	}
	if got, want := creaturestat.NPCLevelMod(11), 1.0; got != want {
		t.Errorf("NPCLevelMod(11) = %v, want %v", got, want)
	}
	if got, want := creaturestat.SummonLevelMod(11), 1.0; got != want {
		t.Errorf("SummonLevelMod(11) = %v, want %v", got, want)
	}
}
