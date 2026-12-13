package formulas

import (
	"math"
	"strings"

	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
	"github.com/fatal10110/acis_golang/shared/skill/stat"
	"github.com/fatal10110/acis_golang/shared/skill/statbonus"
)

// meleeAttackRange is the cast range (in game units) below which a
// non-magic skill still counts as "melee" for reflect purposes.
const meleeAttackRange = 40

// SkillSuccessInput is the fully-resolved modifier set an effect-landing
// roll multiplies together. Every field is a number the caster/target pair
// has already computed (base effect power, the target's stat-based
// resistance, the caster's magic-attack ratio, the level-difference scale)
// — this function only clamps and combines them, matching the doc.go
// convention of taking already-resolved numbers rather than actors.
type SkillSuccessInput struct {
	BaseChance    float64
	StatModifier  float64
	VulnModifier  float64
	MAtkModifier  float64
	LevelModifier float64
	IgnoreResists bool
	// Shield is the target's already-resolved shield-block outcome against
	// this cast. A perfect block fails the roll unconditionally, taking
	// priority over IgnoreResists.
	Shield ShieldDefense
}

// SkillSuccessRate returns the percent chance that an effect-landing roll
// against in succeeds: the product of every modifier, clamped to [1, 99].
// A perfect shield block fails the roll outright, before anything else is
// considered. A skill that ignores resistances otherwise skips the
// modifiers and clamp entirely, returning BaseChance as-is.
func SkillSuccessRate(in SkillSuccessInput) float64 {
	if in.Shield == ShieldPerfect {
		return 0
	}
	if in.IgnoreResists {
		return in.BaseChance
	}
	rate := in.BaseChance * in.StatModifier * in.VulnModifier * in.MAtkModifier * in.LevelModifier
	if rate < 1 {
		return 1
	}
	if rate > 99 {
		return 99
	}
	return rate
}

// SkillSucceeds reports whether an effect-landing roll lands, given rate
// (from SkillSuccessRate) and roll, a uniform random draw in [0, 100).
func SkillSucceeds(rate float64, roll int) bool {
	return float64(roll) < rate
}

// ResistAttribute is the target attribute that resists an effect type.
type ResistAttribute uint8

const (
	ResistNone ResistAttribute = iota
	ResistCON
	ResistMEN
)

// SkillResistAttribute returns the attribute that resists an effect of type
// typ: CON for a stun, bleed or poison, MEN for a magic skill's mental
// types, and none for anything else.
func SkillResistAttribute(typ string, magic bool) ResistAttribute {
	switch modelskill.SkillType(typ).Normalized() {
	case "STUN", "BLEED", "POISON":
		return ResistCON
	case "SLEEP", "DEBUFF", "WEAKNESS", "ERASE", "ROOT", "MUTE", "FEAR", "BETRAY", "CONFUSION", "AGGREDUCE_CHAR", "PARALYZE":
		if magic {
			return ResistMEN
		}
	}
	return ResistNone
}

// SkillStatModifier returns the landing term of a target whose resisting
// attribute attr has value: 2 - sqrt(attribute bonus), never below 0, and 1
// with no resisting attribute.
func SkillStatModifier(attr ResistAttribute, value int) float64 {
	switch attr {
	case ResistCON:
		return math.Max(0, 2-math.Sqrt(statbonus.CONBonus[value]))
	case ResistMEN:
		return math.Max(0, 2-math.Sqrt(statbonus.MENBonus[value]))
	default:
		return 1
	}
}

// ElementResistanceStat returns the stat a target resists element with; ok is
// false for a skill without one.
func ElementResistanceStat(element modelskill.Element) (stat.Stat, bool) {
	switch element {
	case modelskill.ElementWind:
		return stat.WindRes, true
	case modelskill.ElementFire:
		return stat.FireRes, true
	case modelskill.ElementWater:
		return stat.WaterRes, true
	case modelskill.ElementEarth:
		return stat.EarthRes, true
	case modelskill.ElementHoly:
		return stat.HolyRes, true
	case modelskill.ElementDark:
		return stat.DarkRes, true
	case modelskill.ElementValakas:
		return stat.ValakasRes, true
	default:
		return 0, false
	}
}

// SkillVulnerabilityBase returns the value a target's vulnerability stat is
// calculated from: the square root of its elemental multiplier against the
// skill, which is 1 for a skill without an element.
func SkillVulnerabilityBase(elementalMul float64) float64 {
	return math.Sqrt(elementalMul)
}

// SkillVulnerabilityStat returns the stat that turns SkillVulnerabilityBase
// into a target's vulnerability to an effect of type typ; ok is false for a
// type no stat covers, whose vulnerability is the base itself.
func SkillVulnerabilityStat(typ string) (stat.Stat, bool) {
	switch modelskill.SkillType(typ).Normalized() {
	case "BLEED":
		return stat.BleedVuln, true
	case "POISON":
		return stat.PoisonVuln, true
	case "STUN":
		return stat.StunVuln, true
	case "PARALYZE":
		return stat.ParalyzeVuln, true
	case "ROOT":
		return stat.RootVuln, true
	case "SLEEP":
		return stat.SleepVuln, true
	case "MUTE", "FEAR", "BETRAY", "AGGDEBUFF", "AGGREDUCE_CHAR", "ERASE", "CONFUSION":
		return stat.DerangementVuln, true
	case "DEBUFF", "WEAKNESS":
		return stat.DebuffVuln, true
	case "CANCEL":
		return stat.CancelVuln, true
	default:
		return 0, false
	}
}

// MAtkModifier returns the magic-attack term of a magic skill's landing roll:
// the caster's M.Atk, quadrupled under a blessed spiritshot, against the
// target's M.Def. A cubic casts with its own M.Atk. A caller uses 1 instead for
// a skill that is not magic.
func MAtkModifier(mAtk, mDef float64, bss bool) float64 {
	if bss {
		mAtk *= 4
	}
	return math.Sqrt(mAtk) / mDef * 11
}

// SkillLevelModifier returns the level-difference term of a landing roll: 1
// for a skill without a level dependency, else 1 plus 0.005 per level of
// advantage, or 0.01 per level of disadvantage. The skill's magic level, when
// it has one, stands in for the caster's level.
func SkillLevelModifier(targetLevel, casterLevel, magicLevel, levelDepend int) float64 {
	if levelDepend == 0 {
		return 1
	}
	level := casterLevel
	if magicLevel > 0 {
		level = magicLevel
	}
	delta := level + levelDepend - targetLevel
	scale := 0.005
	if delta < 0 {
		scale = 0.01
	}
	return 1 + float64(scale*float64(delta))
}

// EffectRolls reports whether an effect of a landed skill makes its own
// landing roll: only one whose data sets a non-negative effect power does, any
// other lands with the skill. A CANCEL effect always lands, so it draws
// nothing whatever its power.
func EffectRolls(powerSet bool, power float64, effectType string) bool {
	return powerSet && power >= 0 && !strings.EqualFold(effectType, "CANCEL")
}

// EffectFixedChance returns the percent chance of a rolling effect that
// nothing modifies: an effect without a type rolls its bare power. ok is false
// for a typed one, which resists as that type through the modifiers above.
func EffectFixedChance(effectType string, power float64) (float64, bool) {
	if effectType == "" {
		return power, true
	}
	return 0, false
}

// SkillReflectInput is the fully-resolved state needed to decide whether a
// target reflects an incoming skill back at its caster.
type SkillReflectInput struct {
	IgnoreResists  bool
	CanBeReflected bool
	Magic          bool
	CastRange      int
	// SkillType is the cast skill's uppercase type key (e.g. "BUFF",
	// "HOT"), used to exclude skill types that never bounce back regardless
	// of the target's reflect stat.
	SkillType modelskill.SkillType
	// ReflectChance is the target's already-resolved percent chance to
	// reflect this skill (REFLECT_SKILL_MAGIC or REFLECT_SKILL_PHYSIC).
	ReflectChance float64
}

// skillReflectExcludedTypes are skill types skill reflection never bounces
// back at the caster, regardless of the target's reflect stat or any chance
// roll.
var skillReflectExcludedTypes = map[modelskill.SkillType]bool{
	modelskill.SkillTypeBuff:            true,
	modelskill.SkillTypeReflect:         true,
	modelskill.SkillTypeHealPercent:     true,
	modelskill.SkillTypeManaHealPercent: true,
	modelskill.SkillTypeHOT:             true,
	modelskill.SkillTypeMPHOT:           true,
	modelskill.SkillTypeAggDebuff:       true,
	modelskill.SkillTypeCont:            true,
}

// SkillReflects reports whether the target reflects the skill back at its
// caster, given roll, a uniform random draw in [0, 100). Skills that
// ignore resistances, can't be reflected, or belong to an excluded skill
// type never reflect; neither does a non-magic skill cast beyond melee
// range.
func SkillReflects(in SkillReflectInput, roll int) bool {
	if in.IgnoreResists || !in.CanBeReflected {
		return false
	}
	if skillReflectExcludedTypes[in.SkillType] {
		return false
	}
	if !in.Magic && (in.CastRange == -1 || in.CastRange > meleeAttackRange) {
		return false
	}
	return float64(roll) < in.ReflectChance
}

// RevivePower returns the HP percentage a resurrection restores:
// skillPower scaled by the caster's already-resolved WIT bonus, with 20
// added on top when that product already exceeds skillPower by more than
// 20, never below skillPower, then hard-capped at 90. 0 and 100 skill power
// pass through unchanged.
func RevivePower(witBonus, skillPower float64) float64 {
	if skillPower == 0 || skillPower == 100 {
		return skillPower
	}

	revivePower := float64(skillPower * witBonus)
	if revivePower-skillPower > 20 {
		revivePower += 20
	}
	if revivePower < skillPower {
		revivePower = skillPower
	}
	if revivePower > 90 {
		revivePower = 90
	}
	return revivePower
}

// CancelSuccessRate returns the percent chance, clamped to [minRate,
// maxRate], that one cancel roll strips an active effect: effectPeriod is
// the effect's full period in seconds (its template time, not the time left;
// divided down with integer arithmetic); diffLevel is the cancel skill's magic
// level minus the target's level; baseRate is the cancel skill's power;
// vuln is the target's already-resolved cancel-vulnerability multiplier.
func CancelSuccessRate(effectPeriod, diffLevel int, baseRate, vuln float64, minRate, maxRate int) float64 {
	rate := (float64(2*diffLevel) + baseRate + float64(effectPeriod/120)) * vuln
	if rate < float64(minRate) {
		return float64(minRate)
	}
	if rate > float64(maxRate) {
		return float64(maxRate)
	}
	return rate
}

// CancelSucceeds reports whether one cancel roll strips the effect, given
// rate (from CancelSuccessRate) and roll, a uniform random draw in
// [0, 100).
func CancelSucceeds(rate float64, roll int) bool {
	return float64(roll) < rate
}

// EffectCancelSuccessRate returns the percent chance, clamped to [25, 75],
// that a self-contained cancel effect (as opposed to the targeted
// cancel-family skill covered by CancelSuccessRate) strips one candidate
// effect. Unlike CancelSuccessRate, every term is combined as an integer
// and only the power term is scaled by vulnerability: casterMagicLevel is
// the cancel effect's own owning-skill magic level, candidateMagicLevel and
// candidatePeriod are the candidate effect's owning-skill magic level and
// full period in seconds (its template time, not the time left), and power*vuln truncates to an integer
// before it's added in.
func EffectCancelSuccessRate(casterMagicLevel, candidateMagicLevel, candidatePeriod int, power, vuln float64) int {
	rate := 2*(casterMagicLevel-candidateMagicLevel) + candidatePeriod/120 + int(power*vuln)
	if rate < 25 {
		return 25
	}
	if rate > 75 {
		return 75
	}
	return rate
}

// EffectCancelDebuffSuccessRate returns the percent chance, clamped to
// [25, 75], that a targeted debuff-cancel effect strips one candidate
// debuff: casterMagicLevel is the cancel effect's own owning-skill magic
// level, candidateMagicLevel is the candidate debuff's owning-skill magic
// level, remainingSeconds is the candidate's remaining duration in
// seconds, and vuln is the target's already-resolved cancel-vulnerability
// multiplier for this cancel effect's own classification.
//
// This differs from EffectCancelSuccessRate in two ways the specified
// arithmetic requires exactly: the duration term divides by 1200 (not
// 120), and vuln is truncated to an integer *before* it scales the whole
// additive rate (not just a separate power term) — so a vuln under 1.0
// zeroes the rate outright (clamping it to the floor) and a vuln of 2.0 or
// higher doubles it, with nothing in between ever taking effect.
func EffectCancelDebuffSuccessRate(casterMagicLevel, candidateMagicLevel, remainingSeconds int, vuln float64) int {
	baseRate := int(vuln)
	rate := (2*(casterMagicLevel-candidateMagicLevel) + remainingSeconds/1200) * baseRate
	if rate < 25 {
		return 25
	}
	if rate > 75 {
		return 75
	}
	return rate
}
