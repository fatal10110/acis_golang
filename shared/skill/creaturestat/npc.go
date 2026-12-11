package creaturestat

import (
	"math"

	"github.com/fatal10110/acis_golang/shared/skill/conditions"
	"github.com/fatal10110/acis_golang/shared/skill/formulas"
	"github.com/fatal10110/acis_golang/shared/skill/stat"
)

// The finals of a non-player creature, one per stat: the base the stat starts
// from, the chain r resolves, and the step its result takes. Each reads the
// creature through NPCFacts, which is also the actor the chain runs for.

// NPCNumbers are the numbers of a non-player creature's template its finals
// start from.
type NPCNumbers struct {
	MaxHP, MaxMP        float64
	HPRegen, MPRegen    float64
	PAtk, PDef          float64
	MAtk, MDef          float64
	CritRate            float64
	AttackSpeed         float64
	RunSpeed, WalkSpeed float64
}

// NPCFacts is a non-player creature as its finals read it. An implementation
// holding one pointer reads without allocating.
type NPCFacts interface {
	stat.Actor
	// NPCNumbers returns the creature's template numbers.
	NPCNumbers() NPCNumbers
}

// NPCLevel is the level a non-player creature's stats are computed at: its
// template's, at least one.
func NPCLevel(templateLevel int) int { return max(templateLevel, 1) }

// NPCLevelMod is the level-scaling factor of a non-player creature at level.
func NPCLevelMod(level int) float64 { return (89 + float64(level)) / 100 }

// NPCMaxHP is the maximum HP, in whole points.
func NPCMaxHP(r Resolver, n NPCFacts) float64 {
	return math.Trunc(Calc(r, stat.MaxHP, n, n.NPCNumbers().MaxHP, nil, nil))
}

// NPCMaxMP is the maximum MP, in whole points.
func NPCMaxMP(r Resolver, n NPCFacts) float64 {
	return math.Trunc(Calc(r, stat.MaxMP, n, n.NPCNumbers().MaxMP, nil, nil))
}

// NPCHPRegen is the HP regenerated per tick, from the template base scaled by
// multiplier.
func NPCHPRegen(r Resolver, n NPCFacts, multiplier float64) float64 {
	return Calc(r, stat.RegenerateHPRate, n, float64(n.NPCNumbers().HPRegen*multiplier), nil, nil)
}

// NPCMPRegen is the MP regenerated per tick, from the template base scaled by
// multiplier.
func NPCMPRegen(r Resolver, n NPCFacts, multiplier float64) float64 {
	return Calc(r, stat.RegenerateMPRate, n, float64(n.NPCNumbers().MPRegen*multiplier), nil, nil)
}

// NPCPAtk is the physical attack against target (nil for none), in whole
// points.
func NPCPAtk(r Resolver, n NPCFacts, target conditions.Actor) float64 {
	return math.Trunc(Calc(r, stat.PowerAttack, n, n.NPCNumbers().PAtk, target, nil))
}

// NPCPDef is the physical defence against target (nil for none), in whole
// points, from the template base scaled by multiplier.
func NPCPDef(r Resolver, n NPCFacts, multiplier float64, target conditions.Actor) float64 {
	base := float64(n.NPCNumbers().PDef * multiplier)
	return math.Trunc(Calc(r, stat.PowerDefence, n, base, target, nil))
}

// NPCMAtk is the magic attack against target for skill (either nil for none),
// in whole points. A template without one starts from one.
func NPCMAtk(r Resolver, n NPCFacts, target conditions.Actor, skill conditions.Skill) float64 {
	return math.Trunc(Calc(r, stat.MagicAttack, n, npcPositive(n.NPCNumbers().MAtk), target, skill))
}

// NPCMDef is the magic defence against target for skill (either nil for
// none), in whole points, from the template base scaled by multiplier. A
// template without one starts from one.
func NPCMDef(r Resolver, n NPCFacts, multiplier float64, target conditions.Actor, skill conditions.Skill) float64 {
	base := float64(npcPositive(n.NPCNumbers().MDef) * multiplier)
	return math.Trunc(Calc(r, stat.MagicDefence, n, base, target, skill))
}

// NPCAccuracy is the physical accuracy.
func NPCAccuracy(r Resolver, n NPCFacts) int {
	return int(Calc(r, stat.AccuracyCombat, n, 0, nil, nil))
}

// NPCEvasion is the physical evasion against target (nil for none).
func NPCEvasion(r Resolver, n NPCFacts, target conditions.Actor) int {
	return int(Calc(r, stat.EvasionRate, n, 0, target, nil))
}

// NPCCriticalRate is the physical critical rate against target (nil for
// none), in whole points and at most 500.
func NPCCriticalRate(r Resolver, n NPCFacts, target conditions.Actor) float64 {
	return float64(min(int(Calc(r, stat.CriticalRate, n, n.NPCNumbers().CritRate, target, nil)), 500))
}

// NPCMagicCriticalRate is the magic critical rate against target for skill
// (either nil for none).
func NPCMagicCriticalRate(r Resolver, n NPCFacts, target conditions.Actor, skill conditions.Skill) float64 {
	return Calc(r, stat.MCriticalRate, n, 8, target, skill)
}

// NPCAttackSpeed is the physical attack speed.
func NPCAttackSpeed(r Resolver, n NPCFacts) int {
	return int(Calc(r, stat.PowerAttackSpeed, n, n.NPCNumbers().AttackSpeed, nil, nil))
}

// NPCMagicAttackSpeed is the casting speed.
func NPCMagicAttackSpeed(r Resolver, n NPCFacts) int {
	return int(Calc(r, stat.MagicAttackSpeed, n, formulas.AttackSpeedBase, nil, nil))
}

// NPCRunSpeed is the run speed in whole points, whatever the stance.
func NPCRunSpeed(r Resolver, n NPCFacts) int {
	return int(Calc(r, stat.RunSpeed, n, n.NPCNumbers().RunSpeed, nil, nil))
}

// NPCMoveSpeed is the move speed of the stance, narrowed to float32 like the
// client-facing speed, and the base it was computed from: the template run or
// walk speed in whole points.
func NPCMoveSpeed(r Resolver, n NPCFacts, running bool) (speed float64, base int) {
	numbers := n.NPCNumbers()
	base = int(numbers.WalkSpeed)
	if running {
		base = int(numbers.RunSpeed)
	}
	return float64(float32(Calc(r, stat.RunSpeed, n, float64(base), nil, nil))), base
}

// NPCHealEffectiveness is the percentage of a heal the creature receives.
func NPCHealEffectiveness(r Resolver, n NPCFacts) float64 {
	return Calc(r, stat.HealEffectiveness, n, 100, nil, nil)
}

// NPCHealProficiency is the bonus to the heals the creature casts.
func NPCHealProficiency(r Resolver, n NPCFacts) float64 {
	return Calc(r, stat.HealProficiency, n, 0, nil, nil)
}

// NPCRechargeMP is the MP the creature gains from a recharge of amount.
func NPCRechargeMP(r Resolver, n NPCFacts, amount float64) float64 {
	return Calc(r, stat.RechargeMPRate, n, amount, nil, nil)
}

// NPCCancelVulnerability is the multiplier of a cancel's success rate against
// the creature.
func NPCCancelVulnerability(r Resolver, n NPCFacts) float64 {
	return Calc(r, stat.CancelVuln, n, 1, nil, nil)
}

// NPCAttackCancel is the creature's rate of losing a cast to damage, from the
// rate base the hit gives.
func NPCAttackCancel(r Resolver, n NPCFacts, base float64) float64 {
	return Calc(r, stat.AttackCancel, n, base, nil, nil)
}

// NPCCounterSkillPhysical is the rate the creature counters a physical skill
// at. Its conditional modifiers test self as the target.
func NPCCounterSkillPhysical(r Resolver, n NPCFacts, self conditions.Actor) float64 {
	return Calc(r, stat.CounterSkillPhysical, n, 0, self, nil)
}

// NPCReflectChance is the chance the creature reflects skill, magic or
// physical.
func NPCReflectChance(r Resolver, n NPCFacts, magic bool, skill conditions.Skill) float64 {
	s := stat.ReflectSkillPhysic
	if magic {
		s = stat.ReflectSkillMagic
	}
	return Calc(r, s, n, 0, nil, skill)
}

// NPCRaceResistance is the creature's resistance res to attacks on its race.
// Its conditional modifiers test self as the target.
func NPCRaceResistance(r Resolver, n NPCFacts, res stat.Stat, self conditions.Actor) float64 {
	return Calc(r, res, n, 1, self, nil)
}

// NPCPoleAttackAngle is the forward cone of a pole attack, in degrees.
func NPCPoleAttackAngle(r Resolver, n NPCFacts) int {
	return int(Calc(r, stat.PowerAttackAngle, n, 120, nil, nil))
}

// NPCAttackCountMax is how many targets a pole attack may take.
func NPCAttackCountMax(r Resolver, n NPCFacts) int {
	return int(Calc(r, stat.AttackCountMax, n, 0, nil, nil))
}

// npcPositive is v, or one for a template number that is not positive.
func npcPositive(v float64) float64 {
	if v <= 0 {
		return 1
	}
	return v
}
