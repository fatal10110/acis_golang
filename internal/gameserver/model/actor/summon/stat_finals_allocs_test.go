package summon

import (
	"testing"

	"github.com/fatal10110/acis_golang/shared/skill/creaturestat"
)

// The finals take the summon's facts and chain as interfaces, and its
// adapters hold one pointer each, so a final allocates nothing once the
// summon holds the stat's calculator.
func TestSummonFinalsAllocateNothing(t *testing.T) {
	pet := mustPet(t, PetConfig{ObjectID: 1, Level: 40, Stats: CombatStats{
		MaxHP: 2444, MaxMP: 1000, HPRegen: 7.5, MPRegen: 2.7, PAtk: 100, PDef: 80, MAtk: 60, MDef: 50, CritRate: 4,
	}})
	chain, facts := summonChain{pet}, summonStatActor{pet}

	var got float64
	allocs := testing.AllocsPerRun(100, func() {
		got = creaturestat.SummonMaxHP(chain, facts) + creaturestat.SummonMaxMP(chain, facts) +
			creaturestat.SummonHPRegen(chain, facts, 1, 0) + creaturestat.SummonMPRegen(chain, facts, 1, 0) +
			creaturestat.SummonPAtk(chain, facts, nil) + creaturestat.SummonPDef(chain, facts, nil) +
			creaturestat.SummonMAtk(chain, facts, nil, nil) + creaturestat.SummonMDef(chain, facts, nil, nil) +
			creaturestat.SummonAccuracy(chain, facts) + creaturestat.SummonEvasionRate(chain, facts, nil) +
			creaturestat.SummonCriticalRate(chain, facts, 4, nil) + creaturestat.SummonMagicCriticalRate(chain, facts, nil, nil) +
			creaturestat.SummonAttackSpeed(chain, facts, 300, false) + creaturestat.SummonMagicAttackSpeed(chain, facts, true) +
			creaturestat.SummonMoveSpeed(chain, facts, 120, -50, 2) +
			creaturestat.SummonHealEffectiveness(chain, facts) + creaturestat.SummonHealProficiency(chain, facts) +
			creaturestat.SummonRechargeMP(chain, facts, 10) + creaturestat.SummonCancelVulnerability(chain, facts) +
			creaturestat.SummonAttackCancel(chain, facts, 15) + creaturestat.SummonCounterSkillPhysical(chain, facts, nil) +
			creaturestat.SummonReflectChance(chain, facts, false, nil) +
			float64(creaturestat.SummonPoleAttackAngle(chain, facts)+creaturestat.SummonAttackCountMax(chain, facts)) +
			float64(creaturestat.SummonWeightLimit(chain, facts, 54510, nil)) +
			creaturestat.SummonWeightPenalty(chain, facts, nil)
	})
	if allocs != 0 {
		t.Errorf("summon finals allocate %v times, want 0", allocs)
	}
	if got <= 0 {
		t.Errorf("summon finals sum to %v, want a positive sum", got)
	}
}
