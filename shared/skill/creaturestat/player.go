package creaturestat

import (
	"math"

	"github.com/fatal10110/acis_golang/shared/model/item"
	"github.com/fatal10110/acis_golang/shared/skill/conditions"
	"github.com/fatal10110/acis_golang/shared/skill/formulas"
	"github.com/fatal10110/acis_golang/shared/skill/funcs"
	"github.com/fatal10110/acis_golang/shared/skill/stat"
	"github.com/fatal10110/acis_golang/shared/skill/statbonus"
)

// This file holds a player's finals: one function per stat, which picks the
// stat's base from the player's facts, runs it through the chain a Resolver
// holds and applies the stat's output step. A multiplier that depends on
// where the player is or what it is doing, and applies to a final's result,
// is the caller's.

// PlayerFacts is a player as its finals read it. The same value is the actor
// the chain runs for, so an implementation also satisfies whatever its
// modifiers' conditions ask of an effector (see conditions.Actor).
//
// A final allocates nothing of its own when the implementation boxes without
// a copy, as a pointer or a struct holding one pointer does.
type PlayerFacts interface {
	stat.PlayerActor
	PlayerWorn

	// Template returns the numbers of the player's class; ok is false for a
	// player without one.
	Template() (t PlayerTemplate, ok bool)
	// CharacterLevel is the player's level as it stands, which Level holds at
	// one or more (see PlayerLevel).
	CharacterLevel() int
	// Mount returns the mount the player rides; ok is false on foot, and for
	// a mount that has no data for its level.
	Mount() (m PlayerMount, ok bool)
	// Weapon is the template of the weapon the player fights with: the one in
	// its right hand, or its class's fists when that hand holds none. It is
	// nil when neither is known.
	Weapon() *item.Template
	// WeaponGradePenalty reports a held weapon above the player's grade.
	WeaponGradePenalty() bool
	// ArmorGradePenalty is the capped count of worn armor above the player's
	// grade.
	ArmorGradePenalty() int
	// SwampMoveBonus is the percentage the swamp the player stands in adds to
	// its move speed (negative to slow it), 0 outside one.
	SwampMoveBonus() int32
	// WeightSpeedMultiplier is what the player's carried weight leaves of its
	// move speed.
	WeightSpeedMultiplier() float64
}

// PlayerWorn is what a player wears.
type PlayerWorn interface {
	// Wears reports whether an item occupies the slot named by slot, a single
	// one of funcs.SlotLFinger..funcs.SlotFeet.
	Wears(slot int) bool
	// ChestItem is the template of the item in the chest slot, nil for none.
	ChestItem() *item.Template
}

// PlayerTemplate is the numbers of a player class its finals start from. A
// regeneration table holds one value per level, from level one.
type PlayerTemplate struct {
	STR, CON, DEX, INT, WIT, MEN   int
	PAtk, PDef, MAtk, MDef         float64
	RunSpeed, WalkSpeed, SwimSpeed int
	HPRegen, MPRegen, CPRegen      []float64
}

// PlayerMountKind is a kind of mount, as far as a rider's stats differ.
type PlayerMountKind uint8

const (
	// PlayerMountOther is a mount that is neither of the others: it lends its
	// rider what a strider does, except an attack speed.
	PlayerMountOther PlayerMountKind = iota
	// PlayerMountStrider is a ridden strider.
	PlayerMountStrider
	// PlayerMountWyvern is a ridden wyvern.
	PlayerMountWyvern
)

// PlayerMount is a ridden mount's own numbers, as its data has them for its
// level.
type PlayerMount struct {
	Kind   PlayerMountKind
	Level  int
	Hungry bool
	// A wyvern moves at FlySpeed, any other mount at RunSpeed.
	RunSpeed, FlySpeed, SwimSpeed int
	AtkSpd, PAtk, MAtk            float64
}

const (
	// playerAttackSpeed is the P.Atk. speed of a weapon that sets none.
	playerAttackSpeed = 300
	// playerBaseWeightLimit is the carrying limit before CON and the
	// configured multiplier.
	playerBaseWeightLimit = 69000
)

// PlayerExpertiseSkillID is the skill whose level is the highest item grade a
// player wears without penalty.
const PlayerExpertiseSkillID = 239

// maxArmorGradePenalty caps the count of over-grade armor.
const maxArmorGradePenalty = 4

// PlayerGradePenalty returns the grade penalties of a player at expertise (the
// level of its Expertise skill) wearing worn: whether a weapon is above its
// grade, and the capped count of other items that are, a full-body piece
// counting twice. Arrows never count.
func PlayerGradePenalty(expertise int, worn []*item.Template) (weapon bool, armor int) {
	for _, t := range worn {
		if (t.EtcItem != nil && t.EtcItem.Type == item.EtcItemArrow) || int(t.Crystal) <= expertise {
			continue
		}
		switch {
		case t.Weapon != nil:
			weapon = true
		case t.Slot == item.SlotFullArmor:
			armor += 2
		default:
			armor++
		}
	}
	return weapon, min(armor, maxArmorGradePenalty)
}

// PlayerWeightSpeedMultiplier is what the overload band (0, none, to 4) leaves
// of a player's move speed: all of it in bands 0 and 1, half in 2 and 3, none
// in 4.
func PlayerWeightSpeedMultiplier(band int) float64 {
	switch band {
	case 2, 3:
		return .5
	case 4:
		return 0
	default:
		return 1
	}
}

// PlayerLevel is the level a player's chain reads: at least one.
func PlayerLevel(level int) int { return max(level, 1) }

// PlayerLevelMod is the level-scaling factor of a player at level.
func PlayerLevelMod(level int) float64 { return (89 + float64(PlayerLevel(level))) / 100 }

// PlayerHasEquipped reports whether w wears something in any slot of
// slotMask, an OR of the funcs slot bits. funcs.FullBodyArmor asks for a
// full-body piece in the chest slot; formal wear sits there too but is not
// one, so it counts as a chest piece only.
func PlayerHasEquipped(w PlayerWorn, slotMask int) bool {
	for slot := funcs.SlotLFinger; slot <= funcs.SlotFeet; slot <<= 1 {
		if slotMask&slot != 0 && w.Wears(slot) {
			return true
		}
	}
	if slotMask&funcs.FullBodyArmor == 0 {
		return false
	}
	chest := w.ChestItem()
	return chest != nil && chest.Slot == item.SlotFullArmor
}

// PlayerHasWeapon reports whether rightHand, the template of the item in the
// right hand (nil for none), is a weapon.
func PlayerHasWeapon(rightHand *item.Template) bool {
	return rightHand != nil && rightHand.Kind == item.KindWeapon
}

// PlayerWeaponValue returns the value weapon sets for the stat named name,
// or fallback when it sets none or there is no weapon.
func PlayerWeaponValue(weapon *item.Template, name string, fallback float64) float64 {
	if weapon == nil {
		return fallback
	}
	for _, mod := range weapon.Modifiers {
		if mod.Stat == name && mod.Op == item.FuncSet {
			return mod.Value
		}
	}
	return fallback
}

// PlayerStat finalizes a base the caller picked for s, against target (nil
// for none) for skill (nil for none), with no output step. A stat that has a
// final of its own is read through that instead.
func PlayerStat(r Resolver, f PlayerFacts, s stat.Stat, base float64, target conditions.Actor, skill conditions.Skill) float64 {
	return Calc(r, s, f, base, target, skill)
}

// PlayerAttribute returns the base attribute s (one of stat.StatSTR ..
// stat.StatMEN): the class's value with the player's henna bonus and
// modifiers, truncated.
func PlayerAttribute(r Resolver, f PlayerFacts, s stat.Stat) int {
	t := playerTemplate(f)
	var base int
	switch s {
	case stat.StatSTR:
		base = t.STR
	case stat.StatCON:
		base = t.CON
	case stat.StatDEX:
		base = t.DEX
	case stat.StatINT:
		base = t.INT
	case stat.StatWIT:
		base = t.WIT
	case stat.StatMEN:
		base = t.MEN
	}
	return int(Calc(r, s, f, float64(base), nil, nil))
}

// PlayerPAtk returns the physical attack against target, truncated. A rider
// attacks from its mount's instead of its class and weapon, calculated
// against no target.
func PlayerPAtk(r Resolver, f PlayerFacts, target conditions.Actor) float64 {
	if m, ok := playerRidden(f); ok {
		return math.Trunc(Calc(r, stat.PowerAttack, f, m.PAtk, nil, nil))
	}
	base := playerPositive(playerTemplate(f).PAtk)
	return math.Trunc(Calc(r, stat.PowerAttack, f, PlayerWeaponValue(f.Weapon(), "pAtk", base), target, nil))
}

// PlayerMAtk returns the magic attack against target for skill, truncated. A
// rider casts from its mount's instead of its class and weapon, calculated
// against no target for no skill.
func PlayerMAtk(r Resolver, f PlayerFacts, target conditions.Actor, skill conditions.Skill) float64 {
	if m, ok := playerRidden(f); ok {
		return math.Trunc(Calc(r, stat.MagicAttack, f, m.MAtk, nil, nil))
	}
	base := playerPositive(playerTemplate(f).MAtk)
	return math.Trunc(Calc(r, stat.MagicAttack, f, PlayerWeaponValue(f.Weapon(), "mAtk", base), target, skill))
}

// PlayerPDef returns the physical defence against target, truncated.
func PlayerPDef(r Resolver, f PlayerFacts, target conditions.Actor) float64 {
	return math.Trunc(Calc(r, stat.PowerDefence, f, playerPositive(playerTemplate(f).PDef), target, nil))
}

// PlayerMDef returns the magic defence against target for skill, truncated.
func PlayerMDef(r Resolver, f PlayerFacts, target conditions.Actor, skill conditions.Skill) float64 {
	return math.Trunc(Calc(r, stat.MagicDefence, f, playerPositive(playerTemplate(f).MDef), target, skill))
}

// PlayerAttackSpeed returns the P.Atk. speed. A wyvern rider attacks at a
// flat 300, 150 while the wyvern is hungry, whatever its modifiers; a strider
// rider from the strider's P.Atk. speed, halved while it is hungry.
func PlayerAttackSpeed(r Resolver, f PlayerFacts) int {
	if m, ok := playerRidden(f); ok {
		switch m.Kind {
		case PlayerMountWyvern:
			if m.Hungry {
				return 150
			}
			return 300
		case PlayerMountStrider:
			base := m.AtkSpd
			if m.Hungry {
				base /= 2
			}
			return int(Calc(r, stat.PowerAttackSpeed, f, base, nil, nil))
		}
	}
	return int(Calc(r, stat.PowerAttackSpeed, f, PlayerWeaponValue(f.Weapon(), "pAtkSpd", playerAttackSpeed), nil, nil))
}

// PlayerCastSpeed returns the casting speed used by magic-skill timing. A
// hungry mount halves its base and the armor grade penalty cuts it, both
// before the chain.
func PlayerCastSpeed(r Resolver, f PlayerFacts) int {
	base := float64(formulas.AttackSpeedBase)
	if m, ok := playerRidden(f); ok && m.Hungry {
		base /= 2
	}
	if agp := f.ArmorGradePenalty(); agp > 0 {
		base *= math.Pow(0.84, float64(agp))
	}
	return int(Calc(r, stat.MagicAttackSpeed, f, base, nil, nil))
}

// PlayerAccuracy returns the physical accuracy; the weapon grade penalty
// takes 20 off the chain's result.
func PlayerAccuracy(r Resolver, f PlayerFacts) int {
	val := Calc(r, stat.AccuracyCombat, f, 0, nil, nil)
	if f.WeaponGradePenalty() {
		val -= 20
	}
	return int(val)
}

// PlayerEvasion returns the physical evasion against target; the armor grade
// penalty takes 2 a piece off the chain's result. A player without a class
// evades by its level.
func PlayerEvasion(r Resolver, f PlayerFacts, target conditions.Actor) int {
	if _, ok := f.Template(); !ok {
		return f.CharacterLevel()
	}
	val := Calc(r, stat.EvasionRate, f, 0, target, nil)
	if agp := f.ArmorGradePenalty(); agp > 0 {
		val -= float64(2 * float64(agp))
	}
	return int(val)
}

// PlayerCriticalRate returns the physical critical rate against target,
// truncated and capped at 500.
func PlayerCriticalRate(r Resolver, f PlayerFacts, target conditions.Actor) float64 {
	return float64(min(int(Calc(r, stat.CriticalRate, f, PlayerWeaponValue(f.Weapon(), "rCrit", 4), target, nil)), 500))
}

// PlayerMagicCriticalRate returns the magic critical rate against target for
// skill.
func PlayerMagicCriticalRate(r Resolver, f PlayerFacts, target conditions.Actor, skill conditions.Skill) float64 {
	return Calc(r, stat.MCriticalRate, f, 8, target, skill)
}

// PlayerBaseRunSpeed is the run speed before the move-speed steps: the
// class's, or a rider's mount's (its fly speed on a wyvern).
func PlayerBaseRunSpeed(f PlayerFacts) int {
	if m, ok := playerRidden(f); ok {
		return m.RunSpeed
	}
	return playerTemplate(f).RunSpeed
}

// PlayerBaseWalkSpeed is the class's walk speed; a mount does not change it.
func PlayerBaseWalkSpeed(f PlayerFacts) int { return playerTemplate(f).WalkSpeed }

// PlayerBaseSwimSpeed is the class's swim speed, or a rider's mount's.
func PlayerBaseSwimSpeed(f PlayerFacts) int {
	if m, ok := playerRidden(f); ok {
		return m.SwimSpeed
	}
	return playerTemplate(f).SwimSpeed
}

// PlayerRunSpeed returns the run speed, 0 for a player without a class.
func PlayerRunSpeed(r Resolver, f PlayerFacts) float64 {
	if _, ok := f.Template(); !ok {
		return 0
	}
	return playerMoveSpeed(r, f, PlayerBaseRunSpeed(f))
}

// PlayerWalkSpeed returns the walk speed, 0 for a player without a class.
func PlayerWalkSpeed(r Resolver, f PlayerFacts) float64 {
	if _, ok := f.Template(); !ok {
		return 0
	}
	return playerMoveSpeed(r, f, PlayerBaseWalkSpeed(f))
}

// PlayerSwimSpeed returns the move speed in water, whichever of running and
// walking the player does, 0 for a player without a class.
func PlayerSwimSpeed(r Resolver, f PlayerFacts) float64 {
	if _, ok := f.Template(); !ok {
		return 0
	}
	return playerMoveSpeed(r, f, PlayerBaseSwimSpeed(f))
}

// playerMoveSpeed runs a base speed through the swamp bonus, the weight and
// armor grade maluses and the RunSpeed chain. Each step narrows to float32
// the way the client-facing float speed does.
func playerMoveSpeed(r Resolver, f PlayerFacts, base int) float64 {
	speed := float32(base)
	if bonus := f.SwampMoveBonus(); bonus != 0 {
		speed = float32(float64(speed) * (float64(100+bonus) / 100))
	}
	speed = float32(float64(speed) * f.WeightSpeedMultiplier())
	if agp := f.ArmorGradePenalty(); agp > 0 {
		speed = float32(float64(speed) * math.Pow(0.84, float64(agp)))
	}
	return float64(float32(Calc(r, stat.RunSpeed, f, float64(speed), nil, nil)))
}

// PlayerAttackRange returns the attack range of the weapon's family.
func PlayerAttackRange(r Resolver, f PlayerFacts) int {
	base := 40
	if w := f.Weapon(); w != nil && w.Weapon != nil {
		switch w.Weapon.Type {
		case item.WeaponBow:
			base = 500
		case item.WeaponPole:
			base = 66
		}
	}
	return int(Calc(r, stat.PowerAttackRange, f, float64(base), nil, nil))
}

// PlayerPoleAttackAngle returns the forward cone pole attacks hit in.
func PlayerPoleAttackAngle(r Resolver, f PlayerFacts) int {
	return int(Calc(r, stat.PowerAttackAngle, f, 120, nil, nil))
}

// PlayerAttackCountMax returns how many targets a pole attack hits, the
// primary one included.
func PlayerAttackCountMax(r Resolver, f PlayerFacts) int {
	return int(Calc(r, stat.AttackCountMax, f, 0, nil, nil))
}

// PlayerAttackCancel returns the chance, from rate, that damage breaks the
// player's cast.
func PlayerAttackCancel(r Resolver, f PlayerFacts, rate float64) float64 {
	return Calc(r, stat.AttackCancel, f, rate, nil, nil)
}

// PlayerSkillMastery returns the skill mastery power formulas.SkillMasteryRate
// takes.
func PlayerSkillMastery(r Resolver, f PlayerFacts) float64 {
	return Calc(r, stat.SkillMastery, f, 0, nil, nil)
}

// PlayerMaxHP returns the maximum HP from base, the class's value at the
// player's level, in whole points.
func PlayerMaxHP(r Resolver, f PlayerFacts, base float64) float64 {
	return playerMaximum(r, f, stat.MaxHP, base)
}

// PlayerMaxMP is PlayerMaxHP for MP.
func PlayerMaxMP(r Resolver, f PlayerFacts, base float64) float64 {
	return playerMaximum(r, f, stat.MaxMP, base)
}

// PlayerMaxCP is PlayerMaxHP for CP.
func PlayerMaxCP(r Resolver, f PlayerFacts, base float64) float64 {
	return playerMaximum(r, f, stat.MaxCP, base)
}

// playerMaximum drops the fraction of a maximum: every restore, refill, full
// check and percent-of-max formula measures against the whole number. A
// player without a class keeps its base.
func playerMaximum(r Resolver, f PlayerFacts, s stat.Stat, base float64) float64 {
	if _, ok := f.Template(); ok {
		base = Calc(r, s, f, base, nil, nil)
	}
	return math.Trunc(base)
}

// PlayerHPRegen returns the HP regeneration rate at the configured multiple
// rate of the class's base, before the multipliers and bonuses of where the
// player is and what it is doing.
func PlayerHPRegen(r Resolver, f PlayerFacts, rate float64) float64 {
	return playerRegen(r, f, stat.RegenerateHPRate, playerTemplate(f).HPRegen, rate)
}

// PlayerMPRegen is PlayerHPRegen for MP.
func PlayerMPRegen(r Resolver, f PlayerFacts, rate float64) float64 {
	return playerRegen(r, f, stat.RegenerateMPRate, playerTemplate(f).MPRegen, rate)
}

// PlayerCPRegen is PlayerHPRegen for CP.
func PlayerCPRegen(r Resolver, f PlayerFacts, rate float64) float64 {
	return playerRegen(r, f, stat.RegenerateCPRate, playerTemplate(f).CPRegen, rate)
}

// playerRegen starts from table's value at the player's level, 0 past it.
func playerRegen(r Resolver, f PlayerFacts, s stat.Stat, table []float64, rate float64) float64 {
	base := 0.0
	if i := PlayerLevel(f.CharacterLevel()) - 1; i < len(table) {
		base = table[i] * rate
	}
	return Calc(r, s, f, base, nil, nil)
}

// PlayerHealEffectiveness returns the percentage of an incoming heal the
// player receives.
func PlayerHealEffectiveness(r Resolver, f PlayerFacts) float64 {
	return Calc(r, stat.HealEffectiveness, f, 100, nil, nil)
}

// PlayerHealProficiency returns the flat heal power the player adds.
func PlayerHealProficiency(r Resolver, f PlayerFacts) float64 {
	return Calc(r, stat.HealProficiency, f, 0, nil, nil)
}

// PlayerRechargeMP returns the MP a recharge of amount gives the player.
func PlayerRechargeMP(r Resolver, f PlayerFacts, amount float64) float64 {
	return Calc(r, stat.RechargeMPRate, f, amount, nil, nil)
}

// PlayerWeightLimit returns the carrying limit under the configured
// multiplier, truncated. self is the player as its conditions test it.
func PlayerWeightLimit(r Resolver, f PlayerFacts, multiplier float64, self conditions.Actor) int {
	base := playerBaseWeightLimit * statbonus.CONBonus[f.CON()] * multiplier
	return int(Calc(r, stat.WeightLimit, f, base, self, nil))
}

// PlayerWeightAllowance returns how much carried weight the overload bands
// leave out, untruncated. self is the player as its conditions test it.
func PlayerWeightAllowance(r Resolver, f PlayerFacts, self conditions.Actor) float64 {
	return Calc(r, stat.WeightPenalty, f, 0, self, nil)
}

// PlayerStorageBonus returns the slots the player's s modifiers add to a
// storage or list limit, truncated.
func PlayerStorageBonus(r Resolver, f PlayerFacts, s stat.Stat) int {
	return int(Calc(r, s, f, 0, nil, nil))
}

// PlayerFallDamage returns the damage of a fall that would deal damage to an
// unmodified player, truncated.
func PlayerFallDamage(r Resolver, f PlayerFacts, damage float64) int {
	return int(Calc(r, stat.Fall, f, damage, nil, nil))
}

// PlayerShieldRate returns the chance to block attacker with a shield.
func PlayerShieldRate(r Resolver, f PlayerFacts, attacker conditions.Actor) float64 {
	return Calc(r, stat.ShieldRate, f, 0, attacker, nil)
}

// PlayerShieldDefenceAngle returns the forward cone a shield covers.
func PlayerShieldDefenceAngle(r Resolver, f PlayerFacts) int {
	return int(Calc(r, stat.ShieldDefenceAngle, f, 120, nil, nil))
}

// PlayerSkillReflect returns the chance to reflect skill, a magic or a
// physical one.
func PlayerSkillReflect(r Resolver, f PlayerFacts, magic bool, skill conditions.Skill) float64 {
	s := stat.ReflectSkillPhysic
	if magic {
		s = stat.ReflectSkillMagic
	}
	return Calc(r, s, f, 0, nil, skill)
}

// PlayerCounterSkillPhysical returns the chance to counter a physical skill.
// self is the player as its conditions test it.
func PlayerCounterSkillPhysical(r Resolver, f PlayerFacts, self conditions.Actor) float64 {
	return Calc(r, stat.CounterSkillPhysical, f, 0, self, nil)
}

// PlayerCancelVulnerability returns the multiplier on a cancel's chance
// against the player.
func PlayerCancelVulnerability(r Resolver, f PlayerFacts) float64 {
	return Calc(r, stat.CancelVuln, f, 1, nil, nil)
}

// PlayerTransferDamagePercent returns the percentage of damage the player's
// servitor takes for it.
func PlayerTransferDamagePercent(r Resolver, f PlayerFacts) float64 {
	return Calc(r, stat.TransferDamagePercent, f, 0, nil, nil)
}

// playerTemplate is f's template numbers, all zero without a class.
func playerTemplate(f PlayerFacts) PlayerTemplate {
	t, ok := f.Template()
	if !ok {
		return PlayerTemplate{}
	}
	return t
}

// playerPositive is a class's attack or defence base: one unless positive.
func playerPositive(v float64) float64 {
	if v > 0 {
		return v
	}
	return 1
}

// playerRidden returns what f's mount lends it: its numbers with the run
// speed of its way of moving, halved speeds when it outlevels its rider by
// more than 9 and halved again while it is hungry, and P.Atk. and M.Atk.
// reduced once it outlevels its rider by more than 4.
func playerRidden(f PlayerFacts) (PlayerMount, bool) {
	m, ok := f.Mount()
	if !ok {
		return PlayerMount{}, false
	}
	if m.Kind == PlayerMountWyvern {
		m.RunSpeed = m.FlySpeed
	}
	gap := m.Level - f.CharacterLevel()
	if gap > 9 {
		m.RunSpeed /= 2
		m.SwimSpeed /= 2
	}
	if gap > 4 {
		// 0.5 at 5 levels, down 0.05 a level to 0.25 from 10 levels on.
		mul := 0.5 - float64(float64(min(gap, 10)-5)*0.05)
		m.PAtk *= mul
		m.MAtk *= mul
	}
	if m.Hungry {
		m.RunSpeed /= 2
		m.SwimSpeed /= 2
	}
	return m, true
}
