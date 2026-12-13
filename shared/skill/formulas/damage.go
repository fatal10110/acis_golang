package formulas

import (
	"math"

	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
)

// clampDamage enforces the floor every damage formula in this file shares:
// never negative, and never below 1 once an attack actually connects.
func clampDamage(damage float64) float64 {
	if damage < 0 {
		return 0
	}
	if damage < 1 {
		return 1
	}
	return damage
}

// PhysicalAttackInput is a normal (non-skill) physical attack's
// already-resolved inputs. Defence must already include the target's
// shield bonus when the block succeeded; a caller whose shield roll came
// back ShieldPerfect should return a flat 1 damage without calling
// PhysicalAttackDamage at all.
//
// The Crit* fields are only read when Crit is true; a non-critical attack
// can leave them at their zero value.
type PhysicalAttackInput struct {
	AttackPower float64
	Defence     float64

	Crit     bool
	SoulShot bool

	PosMul        float64 // PosMul(behind, inFront, crit)
	ElementalMul  float64
	RandomMul     float64
	RaceMul       float64
	WeaponVulnMul float64
	PvPMul        float64

	CritDamageMul     float64
	CritDamagePosMul  float64
	CritVulnMul       float64
	CritDamageAddBase float64 // raw critical-damage-add stat, pre 77/Defence scaling

	// NoDamage marks an attacker without damage permission: the attack
	// deals 0 whatever the other inputs.
	NoDamage bool
}

// PhysicalAttackDamage computes a normal physical attack's damage.
func PhysicalAttackDamage(in PhysicalAttackInput) float64 {
	if in.NoDamage {
		return 0
	}
	addCritPower := 0.0
	critDamMul, critDamPosMul, critVuln := 1.0, 1.0, 1.0
	if in.Crit {
		critDamMul = in.CritDamageMul
		critDamPosMul = in.CritDamagePosMul
		critVuln = in.CritVulnMul
		// The additive critical-damage stat is intentionally scaled by
		// defence here, then scaled again with the full critical bracket
		// below; that double scaling is part of the damage contract.
		addCritPower = in.CritDamageAddBase * 77. / in.Defence
	}

	var damage float64
	if in.Crit {
		damage = (float64(in.AttackPower*2.*critDamMul*critDamPosMul*critVuln*in.PosMul*in.RandomMul*in.RaceMul*in.PvPMul*in.ElementalMul*in.WeaponVulnMul) + addCritPower) * 77. / in.Defence
	} else {
		damage = (in.AttackPower * in.PosMul * in.RandomMul * in.RaceMul * in.PvPMul * in.ElementalMul * in.WeaponVulnMul) * 77. / in.Defence
	}

	if in.SoulShot {
		// Soulshot doubles the finished physical-hit damage after all
		// bracket multipliers and defence scaling have already applied.
		damage *= 2.
	}

	return clampDamage(damage)
}

// SkillPowerScalesWithHP reports whether SkillPowerFor scales skillType's
// power by the caster's HP ratio: DEATHLINK and FATAL do.
func SkillPowerScalesWithHP(skillType modelskill.SkillType) bool {
	switch skillType.Normalized() {
	case modelskill.SkillTypeDeathLink, modelskill.SkillTypeFatal:
		return true
	default:
		return false
	}
}

// SkillPowerFor returns the caster-relative skill power physical, magic, and
// mana damage formulas consume. DEATHLINK and FATAL grow as the caster's
// HP ratio falls; every other skill type returns power unchanged.
func SkillPowerFor(skillType modelskill.SkillType, power, hpRatio float64) float64 {
	switch skillType.Normalized() {
	case modelskill.SkillTypeDeathLink:
		return power * math.Pow(1.7165-hpRatio, 2) * 0.577
	case modelskill.SkillTypeFatal:
		return power + float64(power*math.Pow(1.7165-hpRatio, 3.5)*0.577)
	default:
		return power
	}
}

// PhysicalSkillInput is a physical skill's already-resolved inputs.
// Defence must already include the target's shield bonus, same as
// PhysicalAttackInput.
type PhysicalSkillInput struct {
	AttackPower float64
	SkillPower  float64 // includes any per-skill SoulShot power boost when SoulShot is true
	Defence     float64
	Shield      ShieldDefense

	Crit     bool
	SoulShot bool

	// RandomMul is the attacker's random damage multiplier; leave it at 1
	// for a charge-damage skill, which does not use random variance.
	RandomMul float64

	ElementalMul  float64
	RaceMul       float64
	WeaponVulnMul float64
	PvPMul        float64
	Evaded        bool

	// NoDamage marks an attacker without damage permission: the skill
	// still resolves against the target, but deals nothing, whatever the
	// shield outcome.
	NoDamage bool
}

// PhysicalSkillDamage computes a physical skill's damage.
func PhysicalSkillDamage(in PhysicalSkillInput) float64 {
	if in.NoDamage {
		return 0
	}
	if in.Shield == ShieldPerfect {
		return 1
	}
	ssMul := 1.0
	if in.SoulShot {
		ssMul = 2.04
	}

	damage := ((float64(in.AttackPower*ssMul) + in.SkillPower) * in.RandomMul * in.RaceMul * in.PvPMul * in.ElementalMul * in.WeaponVulnMul) * 77. / in.Defence
	if in.Crit {
		damage *= 2.
	}

	return clampDamage(damage)
}

// BlowInput is a blow-type skill's already-resolved inputs. A blow is
// always a critical hit, so — unlike PhysicalAttackInput — the crit-family
// multipliers here are always read.
type BlowInput struct {
	AttackPower float64
	SkillPower  float64 // includes any per-skill SoulShot power boost when SoulShot is true
	Defence     float64
	Shield      ShieldDefense

	SoulShot bool
	IsPvP    bool

	// RandomMul is a fresh 95-105% roll (independent of the attacker's
	// general random damage multiplier); PosMul should be computed with
	// crit=true.
	RandomMul float64
	PosMul    float64

	PvPMul            float64 // only meaningful when IsPvP
	CritDamageMul     float64
	CritDamagePosMul  float64 // caller passes the blow-adjusted crit-position multiplier, not the raw stat
	CritVulnMul       float64
	DaggerVulnMul     float64
	CritDamageAddBase float64 // raw critical-damage-add stat, pre ×6 scaling
	Landed            bool
	Crit              bool
	Evaded            bool
}

// BlowRateInput is the resolved state for a blow's independent landing roll.
type BlowRateInput struct {
	BaseRate, DexMul, BlowMul float64
	Behind, Front, Backstab   bool
}

// BlowLandRate returns the per-mille chance a blow lands: twice the skill's
// base rate scaled by the attacker's DEX, blow-rate and position multipliers,
// capped at 800, or 1000 for Backstab. Backstab from the front is 30 whatever
// the multipliers, and a skill with no base rate never lands.
func BlowLandRate(in BlowRateInput) float64 {
	if in.BaseRate == 0 {
		return 0
	}
	if in.Backstab && in.Front {
		return 30
	}
	posMul := 1.1
	if in.Behind {
		posMul = 1.15
	} else if in.Front {
		posMul = 1
	}
	rate := in.BaseRate * 2 * in.DexMul * in.BlowMul * posMul
	cap := 800.
	if in.Backstab {
		cap = 1000
	}
	return math.Min(rate, cap)
}

// BlowSucceeds reports whether a blow lands, given roll, a uniform random draw
// in [0, 1000).
func BlowSucceeds(in BlowRateInput, roll int) bool {
	return BlowLandRate(in) > float64(roll)
}

// BlowDamage computes a blow-type skill's damage. Unlike the other damage
// formulas, a successful PvP blow divides by 70 instead of 77, and the
// critical-damage-add contribution is scaled by a flat ×6 instead of by
// 77/Defence.
func BlowDamage(in BlowInput) float64 {
	attackPower := in.AttackPower
	if in.SoulShot {
		attackPower *= 2.
	}

	pvpMul := 1.0
	divisor := 77.
	if in.IsPvP {
		pvpMul = in.PvPMul
		divisor = 70.
	}

	addCritPower := float64(in.CritDamageAddBase * 6)

	damage := (float64((attackPower+in.SkillPower)*in.CritDamageMul*in.RandomMul*in.CritDamagePosMul*in.PosMul*pvpMul*in.CritVulnMul*in.DaggerVulnMul) + addCritPower) * divisor / in.Defence

	return math.Max(1, damage)
}

// MagicFailure is the outcome of the magic-success roll that gates magic
// damage. Half and full resist skip the magic-crit multiplier and apply
// before PvP/elemental scaling; Keep skips crit but leaves the base amount.
type MagicFailure int

const (
	MagicFailureNone MagicFailure = iota
	MagicFailureKeep
	MagicFailureHalf
	MagicFailureFull
)

// MagicFailureLevelGap is the maximum target-minus-caster level difference
// that can still produce a half-damage resist instead of a full resist.
const MagicFailureLevelGap = 9

// MagicFailureOutcome decides the magic-damage resist branch from the
// already-resolved success rolls. enabled is the MagicFailures switch; a
// successful first roll is a clean hit. A non-player caster that fails the
// first roll keeps full (non-crit) damage. A player caster that fails then
// succeeds the independent second roll with levelDiff <= MagicFailureLevelGap
// deals half damage; otherwise damage is 1.
func MagicFailureOutcome(enabled, firstSucceeds, casterIsPlayer, secondSucceeds bool, levelDiff int) MagicFailure {
	if !enabled || firstSucceeds {
		return MagicFailureNone
	}
	if !casterIsPlayer {
		return MagicFailureKeep
	}
	if secondSucceeds && levelDiff <= MagicFailureLevelGap {
		return MagicFailureHalf
	}
	return MagicFailureFull
}

// MagicDamageInput is a magic skill's already-resolved inputs. MDef must
// already include the target's shield bonus, same as PhysicalAttackInput's
// Defence. Failure is the already-resolved magic-success outcome; callers
// that skip the roll leave it at MagicFailureNone. Shield is the already-
// resolved block outcome; ShieldPerfect returns 1 without applying shots,
// crit, resist, PvP, or elemental scaling.
type MagicDamageInput struct {
	MAtk       float64
	MDef       float64
	SkillPower float64

	SoulShot        bool
	BlessedSoulShot bool
	MagicCrit       bool
	Failure         MagicFailure

	PvPMul       float64
	ElementalMul float64
	Shield       ShieldDefense

	// NoDamage marks an attacker without damage permission: the skill
	// deals nothing, whatever the shield outcome, and never rolls a
	// magic failure.
	NoDamage bool
}

// MagicDamage computes a magic skill's damage. A resist outcome skips the
// magic-crit multiplier and applies half / flat-1 before PvP and elemental
// scaling, matching the live magic-damage contract. A perfect shield block
// returns 1 before those steps, and an attacker without damage permission
// deals 0 before any of them.
func MagicDamage(in MagicDamageInput) float64 {
	if in.NoDamage {
		return 0
	}
	if in.Shield == ShieldPerfect {
		return 1
	}
	mAtk := in.MAtk
	if in.BlessedSoulShot {
		mAtk *= 4
	} else if in.SoulShot {
		mAtk *= 2
	}

	damage := 91 * math.Sqrt(mAtk) / in.MDef * in.SkillPower
	switch in.Failure {
	case MagicFailureHalf:
		damage /= 2
	case MagicFailureFull:
		damage = 1
	case MagicFailureNone:
		if in.MagicCrit {
			damage *= 4
		}
	}

	damage *= in.PvPMul
	damage *= in.ElementalMul

	return damage
}

// ManaDamageInput is a mana-drain skill's already-resolved inputs.
type ManaDamageInput struct {
	MAtk        float64
	MDef        float64
	SkillPower  float64
	TargetMaxMp float64

	SoulShot        bool
	BlessedSoulShot bool

	// VulnMul is the target's skill-type vulnerability multiplier (e.g.
	// DRAIN); pass 1 when not applicable.
	VulnMul  float64
	Affected bool
}

// MagicAffectedInput is the resolved state for calcMagicAffected.
type MagicAffectedInput struct {
	MAtk, MDef, VulnMul float64
	Defended            bool
}

// MagicAffected applies the magic landing threshold using gaussian.
func MagicAffected(in MagicAffectedInput, gaussian float64) bool {
	defence := 0.
	if in.Defended {
		defence = in.MDef
	}
	attack := float64(2 * in.MAtk * in.VulnMul)
	return (attack-defence)/(attack+defence)+float64(0.5*gaussian) > 0
}

// ManaDamage computes a mana-drain skill's damage.
func ManaDamage(in ManaDamageInput) float64 {
	mAtk := in.MAtk
	if in.BlessedSoulShot {
		mAtk *= 4
	} else if in.SoulShot {
		mAtk *= 2
	}

	damage := (math.Sqrt(mAtk) * in.SkillPower * (in.TargetMaxMp / 97)) / in.MDef
	damage *= in.VulnMul

	return damage
}
