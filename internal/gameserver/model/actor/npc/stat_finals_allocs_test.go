package npc

import (
	"testing"

	"github.com/fatal10110/acis_golang/shared/skill/creaturestat"
)

// The finals take the NPC's facts and chain as interfaces, and its adapters
// hold one pointer each, so a final of an NPC no effect touched allocates
// nothing and creates it no stat calculator.
func TestNPCFinalsAllocateNothing(t *testing.T) {
	tmpl := &Template{
		ID: 30001, TemplateID: 30001, Type: "Merchant", Level: 70, STR: 40, CON: 43, DEX: 30, INT: 21, WIT: 20, MEN: 20,
		HPMax: 2444, MPMax: 1000, HPRegen: 7.5, MPRegen: 2.7, PAtk: 100, PDef: 80, MAtk: 60, MDef: 50,
		CritRate: 4, AtkSpd: 253, RunSpeed: 120, WalkSpeed: 50,
	}
	inst, err := NewInstance(1, tmpl)
	if err != nil {
		t.Fatal(err)
	}
	folk, err := NewFolk(inst)
	if err != nil {
		t.Fatal(err)
	}
	hostile, err := NewHostile(&Instance{
		ObjectID: 101,
		Template: &Template{ID: 9001, Type: "Monster", Level: 20, PAtk: 100, PDef: 80, RunSpeed: 120},
		Kind:     KindMonster,
	}, newHostileLive(t), &hostileMove{}, &hostileAttack{})
	if err != nil {
		t.Fatal(err)
	}

	var got float64
	for name, finals := range map[string]func(){
		"hostile": func() { got = sumNPCFinals(hostileChain{hostile}, hostileStatActor{hostile}) },
		"folk":    func() { got = sumNPCFinals(folkChain{folk}, folk.statActor()) },
		"fixed":   func() { got = sumNPCFinals(builtinChain{}, templateStatActor{t: tmpl}) },
	} {
		if allocs := testing.AllocsPerRun(100, finals); allocs != 0 {
			t.Errorf("%s finals allocate %v times, want 0", name, allocs)
		}
		if got <= 0 {
			t.Errorf("%s finals sum to %v, want a positive sum", name, got)
		}
	}
}

// sumNPCFinals reads every final that needs no value of the caller's.
func sumNPCFinals[R creaturestat.Resolver, F creaturestat.NPCFacts](chain R, facts F) float64 {
	speed, base := creaturestat.NPCMoveSpeed(chain, facts, true)
	return creaturestat.NPCMaxHP(chain, facts) + creaturestat.NPCMaxMP(chain, facts) +
		creaturestat.NPCHPRegen(chain, facts, 1) + creaturestat.NPCMPRegen(chain, facts, 1) +
		creaturestat.NPCPAtk(chain, facts, nil) + creaturestat.NPCPDef(chain, facts, 1, nil) +
		creaturestat.NPCMAtk(chain, facts, nil, nil) + creaturestat.NPCMDef(chain, facts, 1, nil, nil) +
		float64(creaturestat.NPCAccuracy(chain, facts)+creaturestat.NPCEvasion(chain, facts, nil)) +
		creaturestat.NPCCriticalRate(chain, facts, nil) + creaturestat.NPCMagicCriticalRate(chain, facts, nil, nil) +
		float64(creaturestat.NPCAttackSpeed(chain, facts)+creaturestat.NPCMagicAttackSpeed(chain, facts)) +
		float64(creaturestat.NPCRunSpeed(chain, facts)+base) + speed +
		creaturestat.NPCHealEffectiveness(chain, facts) + creaturestat.NPCHealProficiency(chain, facts) +
		creaturestat.NPCRechargeMP(chain, facts, 10) + creaturestat.NPCCancelVulnerability(chain, facts) +
		creaturestat.NPCAttackCancel(chain, facts, 15) + creaturestat.NPCCounterSkillPhysical(chain, facts, nil) +
		creaturestat.NPCReflectChance(chain, facts, true, nil) +
		float64(creaturestat.NPCPoleAttackAngle(chain, facts)+creaturestat.NPCAttackCountMax(chain, facts))
}
