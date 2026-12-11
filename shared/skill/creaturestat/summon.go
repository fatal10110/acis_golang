package creaturestat

import (
	"math"

	"github.com/fatal10110/acis_golang/shared/skill/conditions"
	"github.com/fatal10110/acis_golang/shared/skill/formulas"
	"github.com/fatal10110/acis_golang/shared/skill/stat"
)

// The finals of a pet or servitor, one per stat: the base the stat starts
// from, the chain r resolves, and the step its result takes. Each reads the
// creature through SummonFacts, which is also the actor the chain runs for.

// SummonNumbers are the numbers of a summon its finals start from: a pet's of
// its level, a servitor's of its template. The regeneration ones are the
// template's for both.
type SummonNumbers struct {
	MaxHP, MaxMP     float64
	HPRegen, MPRegen float64
	PAtk, PDef       float64
	MAtk, MDef       float64
	CritRate         float64
}

// SummonFacts is a pet or servitor as its finals read it. An implementation
// holding one pointer reads without allocating.
type SummonFacts interface {
	stat.Actor
	// SummonNumbers returns the creature's numbers.
	SummonNumbers() SummonNumbers
}

// SummonAttribute is a summon's base attribute s given the one its data holds:
// the attribute's default when the data holds none.
func SummonAttribute(s stat.Stat, value int) int {
	if value > 0 {
		return value
	}
	switch s {
	case stat.StatSTR:
		return 40
	case stat.StatCON:
		return 21
	case stat.StatDEX:
		return 30
	case stat.StatINT:
		return 20
	case stat.StatWIT:
		return 43
	case stat.StatMEN:
		return 20
	}
	return value
}

// SummonLevel is the level a summon's stats are computed at: its own, at
// least one.
func SummonLevel(level int) int { return max(level, 1) }

// SummonLevelMod is the level-scaling factor of a summon at level.
func SummonLevelMod(level int) float64 { return (89 + float64(level)) / 100 }

// The speed and regeneration multipliers of each weight-penalty band a pet is
// in, from none (band 0) to fully overloaded.
var (
	summonLoadSpeed = [...]float64{1, 1, .5, .5, 0}
	summonLoadRegen = [...]float64{1, .5, .5, .5, .1}
)

// SummonMaxHP is the maximum HP, in whole points.
func SummonMaxHP(r Resolver, f SummonFacts) float64 {
	return math.Trunc(Calc(r, stat.MaxHP, f, f.SummonNumbers().MaxHP, nil, nil))
}

// SummonMaxMP is the maximum MP, in whole points.
func SummonMaxMP(r Resolver, f SummonFacts) float64 {
	return math.Trunc(Calc(r, stat.MaxMP, f, f.SummonNumbers().MaxMP, nil, nil))
}

// SummonHPRegen is the HP regenerated per tick: the base scaled by
// multiplier, through the chain, then by the weight-penalty band.
func SummonHPRegen(r Resolver, f SummonFacts, multiplier float64, band int) float64 {
	base := float64(f.SummonNumbers().HPRegen * multiplier)
	return Calc(r, stat.RegenerateHPRate, f, base, nil, nil) * summonLoadRegen[band]
}

// SummonMPRegen is the MP regenerated per tick: the base scaled by
// multiplier, through the chain, then by the weight-penalty band.
func SummonMPRegen(r Resolver, f SummonFacts, multiplier float64, band int) float64 {
	base := float64(f.SummonNumbers().MPRegen * multiplier)
	return Calc(r, stat.RegenerateMPRate, f, base, nil, nil) * summonLoadRegen[band]
}

// SummonPAtk is the physical attack against target (nil for none), in whole
// points. A summon without one starts from one.
func SummonPAtk(r Resolver, f SummonFacts, target conditions.Actor) float64 {
	return math.Trunc(Calc(r, stat.PowerAttack, f, summonPositive(f.SummonNumbers().PAtk), target, nil))
}

// SummonPDef is the physical defence against target (nil for none), in whole
// points. A summon without one starts from one.
func SummonPDef(r Resolver, f SummonFacts, target conditions.Actor) float64 {
	return math.Trunc(Calc(r, stat.PowerDefence, f, summonPositive(f.SummonNumbers().PDef), target, nil))
}

// SummonMAtk is the magic attack against target for skill (either nil for
// none), in whole points. A summon without one starts from one.
func SummonMAtk(r Resolver, f SummonFacts, target conditions.Actor, skill conditions.Skill) float64 {
	return math.Trunc(Calc(r, stat.MagicAttack, f, summonPositive(f.SummonNumbers().MAtk), target, skill))
}

// SummonMDef is the magic defence against target for skill (either nil for
// none), in whole points. A summon without one starts from one.
func SummonMDef(r Resolver, f SummonFacts, target conditions.Actor, skill conditions.Skill) float64 {
	return math.Trunc(Calc(r, stat.MagicDefence, f, summonPositive(f.SummonNumbers().MDef), target, skill))
}

// SummonAccuracy is the physical accuracy, with its fraction.
func SummonAccuracy(r Resolver, f SummonFacts) float64 {
	return Calc(r, stat.AccuracyCombat, f, 0, nil, nil)
}

// SummonEvasionRate is the physical evasion against target (nil for none),
// with its fraction.
func SummonEvasionRate(r Resolver, f SummonFacts, target conditions.Actor) float64 {
	return Calc(r, stat.EvasionRate, f, 0, target, nil)
}

// SummonEvasion is the physical evasion against target (nil for none), in
// whole points.
func SummonEvasion(r Resolver, f SummonFacts, target conditions.Actor) int {
	return int(SummonEvasionRate(r, f, target))
}

// SummonCriticalRate is the physical critical rate from base against target
// (nil for none), in whole points and at most 500.
func SummonCriticalRate(r Resolver, f SummonFacts, base float64, target conditions.Actor) float64 {
	return float64(min(int(Calc(r, stat.CriticalRate, f, base, target, nil)), 500))
}

// SummonMagicCriticalRate is the magic critical rate against target for skill
// (either nil for none).
func SummonMagicCriticalRate(r Resolver, f SummonFacts, target conditions.Actor, skill conditions.Skill) float64 {
	return Calc(r, stat.MCriticalRate, f, 8, target, skill)
}

// SummonAttackSpeed is the physical attack speed from base, which is halved
// for a hungry pet.
func SummonAttackSpeed(r Resolver, f SummonFacts, base float64, hungry bool) float64 {
	if hungry {
		base /= 2
	}
	return Calc(r, stat.PowerAttackSpeed, f, base, nil, nil)
}

// SummonMagicAttackSpeed is the casting speed. Every summon starts from the
// shared casting-speed base, which is halved for a hungry pet.
func SummonMagicAttackSpeed(r Resolver, f SummonFacts, hungry bool) float64 {
	base := float64(formulas.AttackSpeedBase)
	if hungry {
		base /= 2
	}
	return Calc(r, stat.MagicAttackSpeed, f, base, nil, nil)
}

// SummonMoveSpeed is the move speed from the base speed of the summon's
// stance: the bonus in percent of the swamp it stands in (0 outside one) and
// then its weight-penalty band scale the base, and the run-speed chain
// finalizes it. Every step is narrowed to float32 like the client-facing
// speed.
func SummonMoveSpeed(r Resolver, f SummonFacts, stanceSpeed int, swampBonus int32, band int) float64 {
	base := float64(stanceSpeed)
	if swampBonus != 0 {
		base = float64(float32(base * (float64(100+swampBonus) / 100)))
	}
	if band != 0 {
		base = float64(float32(base * summonLoadSpeed[band]))
	}
	return float64(float32(Calc(r, stat.RunSpeed, f, base, nil, nil)))
}

// SummonHealEffectiveness is the percentage of a heal the summon receives.
func SummonHealEffectiveness(r Resolver, f SummonFacts) float64 {
	return Calc(r, stat.HealEffectiveness, f, 100, nil, nil)
}

// SummonHealProficiency is the bonus to the heals the summon casts.
func SummonHealProficiency(r Resolver, f SummonFacts) float64 {
	return Calc(r, stat.HealProficiency, f, 0, nil, nil)
}

// SummonRechargeMP is the MP the summon gains from a recharge of amount.
func SummonRechargeMP(r Resolver, f SummonFacts, amount float64) float64 {
	return Calc(r, stat.RechargeMPRate, f, amount, nil, nil)
}

// SummonCancelVulnerability is the multiplier of a cancel's success rate
// against the summon.
func SummonCancelVulnerability(r Resolver, f SummonFacts) float64 {
	return Calc(r, stat.CancelVuln, f, 1, nil, nil)
}

// SummonAttackCancel is the summon's rate of losing a cast to damage, from the
// rate base the hit gives.
func SummonAttackCancel(r Resolver, f SummonFacts, base float64) float64 {
	return Calc(r, stat.AttackCancel, f, base, nil, nil)
}

// SummonCounterSkillPhysical is the rate the summon counters a physical skill
// at. Its conditional modifiers test self as the target.
func SummonCounterSkillPhysical(r Resolver, f SummonFacts, self conditions.Actor) float64 {
	return Calc(r, stat.CounterSkillPhysical, f, 0, self, nil)
}

// SummonReflectChance is the chance the summon reflects skill, magic or
// physical.
func SummonReflectChance(r Resolver, f SummonFacts, magic bool, skill conditions.Skill) float64 {
	s := stat.ReflectSkillPhysic
	if magic {
		s = stat.ReflectSkillMagic
	}
	return Calc(r, s, f, 0, nil, skill)
}

// SummonPoleAttackAngle is the forward cone of a pole attack, in degrees.
func SummonPoleAttackAngle(r Resolver, f SummonFacts) int {
	return int(Calc(r, stat.PowerAttackAngle, f, 120, nil, nil))
}

// SummonAttackCountMax is how many targets a pole attack may take.
func SummonAttackCountMax(r Resolver, f SummonFacts) int {
	return int(Calc(r, stat.AttackCountMax, f, 0, nil, nil))
}

// SummonWeightLimit is how much weight a pet may carry, from the base its CON
// gives. Its conditional modifiers test self as the target.
func SummonWeightLimit(r Resolver, f SummonFacts, base float64, self conditions.Actor) int {
	return int(Calc(r, stat.WeightLimit, f, base, self, nil))
}

// SummonWeightPenalty is the carried weight a pet's weight penalty ignores.
// Its conditional modifiers test self as the target.
func SummonWeightPenalty(r Resolver, f SummonFacts, self conditions.Actor) float64 {
	return Calc(r, stat.WeightPenalty, f, 0, self, nil)
}

// summonPositive is v when it is positive, else one.
func summonPositive(v float64) float64 {
	if v > 0 {
		return v
	}
	return 1
}
