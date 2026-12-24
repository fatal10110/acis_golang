package npc

import (
	"math/rand"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/attackable"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/creature"
	"github.com/fatal10110/acis_golang/internal/gameserver/skill/effect"
	"github.com/fatal10110/acis_golang/shared/commons/rnd"
	"github.com/fatal10110/acis_golang/shared/model/item"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
	"github.com/fatal10110/acis_golang/shared/skill/conditions"
	"github.com/fatal10110/acis_golang/shared/skill/creaturestat"
	"github.com/fatal10110/acis_golang/shared/skill/formulas"
	"github.com/fatal10110/acis_golang/shared/skill/stat"
)

// Attackable reports that h is an NPC-like combat target.
func (h *Hostile) Attackable() bool { return true }

// Playable reports whether h is player-controlled.
func (h *Hostile) Playable() bool { return false }

// Undead reports whether h has the undead NPC race.
func (h *Hostile) Undead() bool {
	return h != nil && h.Instance != nil && h.Instance.Template != nil && h.Instance.Template.Race == RaceUndead
}

// Invul reports whether h is currently invulnerable.
func (h *Hostile) Invul() bool { return h != nil && h.Live != nil && h.Live.Invul() }

// Invulnerable reports whether h ignores direct resource effects.
func (h *Hostile) Invulnerable() bool { return h.Invul() }

// lethalImmune are the NPCs a lethal strike never lands on.
var lethalImmune = map[int]bool{
	22215: true, // Tyrannosaurus
	22216: true, // Tyrannosaurus
	22217: true, // Tyrannosaurus
	35062: true, // Headquarters
	35368: true, // Bloody Lord Nurka
	35375: true, // Bloody Lord Nurka
	35410: true, // Gustav
	35629: true, // Lidia von Hellmann
}

// Lethalable reports whether h may receive lethal strikes.
func (h *Hostile) Lethalable() bool { return !lethalImmune[h.Instance.Template.ID] }

// PAtk returns this NPC's physical attack stat, truncated to a whole number.
func (h *Hostile) PAtk() float64 { return hostileSkillStats{h: h}.PAtk() }

// MagicCriticalRate returns this NPC's magic critical rate.
func (h *Hostile) MagicCriticalRate() float64 { return hostileSkillStats{h: h}.MagicCriticalRate() }

// SpiritshotCharged reports whether a spiritshot charge is currently active.
func (h *Hostile) SpiritshotCharged() bool {
	h.shotsMu.RLock()
	defer h.shotsMu.RUnlock()
	return h.shotsMask&item.ShotSpirit.Mask() != 0
}

// BlessedSpiritshotCharged reports whether a blessed spiritshot charge is active.
func (h *Hostile) BlessedSpiritshotCharged() bool { return false }

// Roll draws a uniform random integer in [0, n) from h's combat random source.
func (h *Hostile) Roll(n int) int {
	if n <= 0 {
		return 0
	}
	if h.roll != nil {
		return h.roll(n)
	}
	return rand.Intn(n)
}

// Gaussian draws a standard normal for the formulas that use one.
func (h *Hostile) Gaussian() float64 {
	if h.gaussian != nil {
		return h.gaussian()
	}
	return rnd.NextGaussian()
}

// RandomDamageSpread returns the random damage of the weapon in this NPC's
// right hand, 0 included, or -1 (RandomDamageMultiplier's "use the
// weaponless fallback" sentinel) when it holds none. The template's
// baseRandomDamage plays no part.
func (h *Hostile) RandomDamageSpread() int {
	if w := h.ActiveWeaponItem(); w != nil {
		return int(w.RandomDamage)
	}
	return -1
}

// HP returns current HP as a floating-point skill-resource value.
func (h *Hostile) HP() float64 {
	return h.health.Current()
}

// MaxHPValue returns maximum HP as a floating-point skill-resource value.
// A maximum is a whole-point value; current HP keeps its fraction.
func (h *Hostile) MaxHPValue() float64 {
	return creaturestat.NPCMaxHP(hostileChain{h}, hostileStatActor{h})
}

// RunSpeed returns this NPC's final run speed.
func (h *Hostile) RunSpeed() int {
	return creaturestat.NPCRunSpeed(hostileChain{h}, hostileStatActor{h})
}

// MPValue returns current MP as a floating-point skill-resource value.
func (h *Hostile) MPValue() float64 {
	h.mpMu.RLock()
	defer h.mpMu.RUnlock()
	return h.mp
}

// MaxMPValue returns maximum MP as a floating-point skill-resource value,
// in whole points like MaxHPValue.
func (h *Hostile) MaxMPValue() float64 {
	return creaturestat.NPCMaxMP(hostileChain{h}, hostileStatActor{h})
}

// SetHP sets current HP, clamped to [0, MaxHP], and offers the targeters'
// health bar a refresh even when the value did not move. It has no effect on
// a dead NPC.
func (h *Hostile) SetHP(value float64) {
	maxHP := h.MaxHPValue()
	if value < 0 {
		value = 0
	}
	if value > maxHP {
		value = maxHP
	}
	if h.health.SetCurrent(value) {
		h.BroadcastStatus()
	}
}

// ShiftHP adds delta, which may be negative, to current HP, capped at MaxHP,
// and offers the targeters' health bar a refresh even when the value did not
// move. A change that would leave no HP writes nothing and reports true,
// leaving the death to the caller. A dead NPC stays as it is and reports
// false.
func (h *Hostile) ShiftHP(delta float64) (lethal bool) {
	written, lethal := h.health.Shift(delta, h.MaxHPValue())
	if written {
		h.BroadcastStatus()
	}
	return lethal
}

// SetMaxHpMp fills h's MP, then its HP, to their maxima and offers the
// targeters' health bar one refresh. A dead NPC keeps its values and
// reports nothing.
func (h *Hostile) SetMaxHpMp() {
	maxHP, maxMP := h.MaxHPValue(), h.MaxMPValue()
	alive := false
	h.whileAliveMP(func() {
		h.mp = maxMP
		alive = true
	})
	if !alive {
		return
	}
	h.health.SetCurrent(maxHP)
	h.BroadcastStatus()
}

// AddHP restores HP, clamped to MaxHP, and returns the applied amount. A
// restore that applied anything refreshes the health bar of the players
// targeting h; one that applied nothing stays silent.
func (h *Hostile) AddHP(amount float64) float64 {
	return h.publishVitals(h.health.Add(amount, h.MaxHPValue()))
}

// AddMP restores MP, clamped to MaxMP, and returns the applied amount. Like
// every vitals change it offers the targeters' health bar a refresh, which
// the bar's own segment check usually declines since HP did not move.
func (h *Hostile) AddMP(amount float64) float64 {
	return h.publishVitals(h.addMP(amount))
}

// ReduceMP subtracts MP, clamped at zero, and returns the applied amount,
// offering the targeters' health bar a refresh as AddMP does.
func (h *Hostile) ReduceMP(amount float64) float64 {
	return h.publishVitals(h.reduceMP(amount))
}

// publishVitals reports a vitals change when applied is non-zero, and
// returns applied.
func (h *Hostile) publishVitals(applied float64) float64 {
	if applied > 0 {
		h.BroadcastStatus()
	}
	return applied
}

// addMP is AddMP without the status report. A dead NPC gains nothing.
func (h *Hostile) addMP(amount float64) float64 {
	if amount <= 0 {
		return 0
	}
	maxMP := h.MaxMPValue()
	applied := 0.0
	h.whileAliveMP(func() {
		if h.mp >= maxMP {
			return
		}
		applied = min(amount, maxMP-h.mp)
		h.mp += applied
	})
	return applied
}

// reduceMP is ReduceMP without the status report. A dead NPC loses nothing.
func (h *Hostile) reduceMP(amount float64) float64 {
	if amount <= 0 {
		return 0
	}
	applied := 0.0
	h.whileAliveMP(func() {
		applied = min(amount, h.mp)
		h.mp -= applied
	})
	return applied
}

// whileAliveMP runs write, which changes mp, only while h is alive. Death
// is decided by HP, which a killing blow zeroes under the health lock
// before the dead flag follows, so the write holds that lock too: no MP
// change lands on a corpse, whichever queue the killing blow came from.
func (h *Hostile) whileAliveMP(write func()) {
	h.health.WhileAlive(func() {
		h.mpMu.Lock()
		defer h.mpMu.Unlock()
		write()
	})
}

// ReduceHP applies skill HP damage and runs the once-only death path. The
// hit first rolls whether it breaks h's cast, whatever the damage
// permission. Hate, the shot-recharge roll, and the party/minion attacked
// call always run for a live hit, a zero-damage one included, one layer
// above the invul/damage-permission guard: an invulnerable NPC, or one hit
// by an attacker without damage permission, still aggroes and calls its
// party, but takes no damage. See reduceHP.
func (h *Hostile) ReduceHP(amount float64, attacker attackable.Combatant, def modelskill.Definition) {
	if h.AlikeDead() {
		return
	}
	h.breakCastOnDamage(amount)
	h.reduceHP(amount, attacker, skillRef(def))
}

// ReduceHPWithoutCastBreak is ReduceHP for a skill hit whose cast-break roll
// the caller already ran through BreakCastOnDamage, ahead of other per-hit
// work.
func (h *Hostile) ReduceHPWithoutCastBreak(amount float64, attacker attackable.Combatant, def modelskill.Definition) {
	h.reduceHP(amount, attacker, skillRef(def))
}

// reduceHP is ReduceHP without the cast-break roll, for HP loss that is not
// a damage hit of its own. A hit that works out to no damage (a
// damage-denied or non-player CHARGEDAM, a countered hit whose countered
// share is zero, a lethal strike on an NPC at 1 HP) still registers the hit
// and, for a permitted attacker on a vulnerable NPC, still wakes it and
// rolls the stun break; only the HP write and its status report need a
// positive amount. sk is the skill that dealt the loss.
func (h *Hostile) reduceHP(amount float64, attacker attackable.Combatant, sk modelskill.Ref) {
	if h.AlikeDead() {
		return
	}
	creature.InterruptDuelOnNPCHit(attacker)
	// A NaN amount (a zero-defence hit scaled by a zero multiplier) takes
	// nothing, like a negative one.
	if !(amount > 0) {
		amount = 0
	}
	h.testOverhit(attacker, amount)
	h.registerHit(attacker, amount, sk)
	if h.Invul() || !creature.CanDealDamage(attacker) {
		return
	}
	h.applyNonConsumptionDamageEffects(false)
	if amount == 0 {
		return
	}
	newlyDead := h.loseHP(amount)
	h.BroadcastStatus()
	if !newlyDead {
		return
	}
	h.Die(attacker, h.deathRewards())
}

// ConsumeMP pays one of h's own skill MP costs.
func (h *Hostile) ConsumeMP(amount float64) { h.ReduceMP(amount) }

// ConsumeHP pays one of h's own skill HP costs. The NPC is its own attacker
// here, and the cost is a consumption rather than a hit: it adds no hate,
// calls no party, and never wakes or stun-breaks the caster. An
// invulnerable NPC still pays it and still dies from it, with itself as the
// killer. The overhit check still runs against the NPC itself, so a lethal
// cost replaces an overhit a player armed and that player loses the bonus.
func (h *Hostile) ConsumeHP(amount float64) {
	if h.AlikeDead() {
		return
	}
	h.testOverhit(h, amount)
	if amount <= 0 {
		return
	}
	newlyDead := h.loseHP(amount)
	h.BroadcastStatus()
	if !newlyDead {
		return
	}
	h.Die(h, h.deathRewards())
}

// ReduceHPByDOT applies periodic damage and records it in the threat table
// at zero hate weight — every HP reduction feeds the hate list, DOT
// included (there is no isDOT gate on that path). A zero-damage tick
// registers the hit the same way and writes no HP.
func (h *Hostile) ReduceHPByDOT(amount float64, attacker effect.Actor, isDOT bool) {
	h.reduceHPByDOT(amount, attacker, isDOT, modelskill.Ref{})
}

// ReduceHPBySkillDOT is ReduceHPByDOT for one damage-over-time tick of the
// skill sk: the hit it registers names sk.
func (h *Hostile) ReduceHPBySkillDOT(amount float64, attacker effect.Actor, sk modelskill.Ref) {
	h.reduceHPByDOT(amount, attacker, true, sk)
}

func (h *Hostile) reduceHPByDOT(amount float64, attacker effect.Actor, isDOT bool, sk modelskill.Ref) {
	if h.AlikeDead() {
		return
	}
	amount = max(amount, 0)
	killer, _ := attacker.(attackable.Combatant)
	creature.InterruptDuelOnNPCHit(killer)
	h.testOverhit(killer, amount)
	h.registerHit(killer, amount, sk)
	if h.Invul() || !creature.CanDealDamage(killer) {
		return
	}
	h.applyNonConsumptionDamageEffects(isDOT)
	if amount == 0 {
		return
	}
	newlyDead := h.loseHP(amount)
	h.BroadcastStatus()
	if !newlyDead {
		return
	}
	h.Die(killer, h.deathRewards())
}

// applyNonConsumptionDamageEffects applies the creature-wide HP-reduction
// side effects an NPC keeps: non-DOT HP reduction stops SLEEP and
// IMMOBILE_UNTIL_ATTACKED, and has a 1-in-10 chance to break STUN. An NPC
// adds only a duel-interrupt check on the attacker and otherwise keeps the
// creature rule unchanged, including the isDOT gate on the whole block —
// unlike a player, whose gate is !isHPConsumption alone and who
// stun-breaks separately on !isDOT. HP consumption never reaches this
// block: it goes through ConsumeHP instead. There is no sit/stand-up clause
// (Player-only). Callers must run this after AddDamageHate: the hate lands
// before the HP reduction reaches this block, so a sleep-stop's synchronous
// wake-think (the sleep effect's exit -> hooks_cc.go's
// thinkAndRefreshExit) always sees the hit's hate already in the threat
// table.
func (h *Hostile) applyNonConsumptionDamageEffects(isDOT bool) {
	if isDOT {
		return
	}
	list := h.EffectListIfBuilt()
	list.StopByType(effect.TypeSleep)
	list.StopByType(effect.TypeImmobileUntilAttacked)

	if h.Stunned() && h.Roll(10) == 0 {
		list.StopByType(effect.TypeStun)
	}
}

// CanBeHealed reports whether h may receive HP/MP restoration.
func (h *Hostile) CanBeHealed() bool {
	return !h.Dead() && !h.Invul()
}

// HealEffectiveness returns the percentage multiplier applied to incoming heals.
func (h *Hostile) HealEffectiveness() float64 {
	return creaturestat.NPCHealEffectiveness(hostileChain{h}, hostileStatActor{h})
}

// HealProficiency returns the flat heal-power bonus h contributes.
func (h *Hostile) HealProficiency() float64 {
	return creaturestat.NPCHealProficiency(hostileChain{h}, hostileStatActor{h})
}

// RechargeMP applies h's MP recharge multiplier to amount.
func (h *Hostile) RechargeMP(amount float64) float64 {
	return creaturestat.NPCRechargeMP(hostileChain{h}, hostileStatActor{h}, amount)
}

// HealInput resolves h's side of an outgoing HEAL. Any charged spiritshot
// quadruples an NPC's M.Atk term.
func (h *Hostile) HealInput(def modelskill.Definition) (formulas.HealInput, bool) {
	return creature.ResolveHealInput(def, h.HealProficiency(), h.Against(h.ConditionActor(), nil).MAtk(), formulas.HealShotScalingNPC), true
}

// PhysicalSkillInput resolves the damage formula input for a physical skill
// cast by caster against h.
func (h *Hostile) PhysicalSkillInput(caster creature.FormulaActor, def modelskill.Definition) (formulas.PhysicalSkillInput, bool) {
	raceMul := h.RaceMultiplier(caster)
	return creature.ResolvePhysicalSkillInput(caster, h, def, creature.Playable(caster) && h.Kind().Playable(), raceMul)
}

// MagicDamageInput resolves the damage formula input for a magic skill cast by
// caster against h, rolling resist when magicFailures is set.
func (h *Hostile) MagicDamageInput(caster creature.FormulaActor, def modelskill.Definition, magicFailures bool) (formulas.MagicDamageInput, bool) {
	return creature.ResolveMagicDamageInput(caster, h, def, creature.Playable(caster) && h.Kind().Playable(), magicFailures)
}

// BlowInput resolves the damage formula input for a blow skill cast by caster
// against h.
func (h *Hostile) BlowInput(caster creature.FormulaActor, def modelskill.Definition) (formulas.BlowInput, bool) {
	return creature.ResolveBlowInput(caster, h, def, creature.Playable(caster) && h.Kind().Playable())
}

func (h *Hostile) CounterSkillPhysical() float64 {
	return creaturestat.NPCCounterSkillPhysical(hostileChain{h}, hostileStatActor{h}, h.ConditionActor())
}

// CancelVulnerability returns h's CANCEL_VULN multiplier for the cancel and
// cancel-debuff success-rate formulas. classification is unused:
// CANCEL_VULN applies uniformly, without the per-classification switch the
// other _VULN stats use.
func (h *Hostile) CancelVulnerability(_ string) float64 {
	return creaturestat.NPCCancelVulnerability(hostileChain{h}, hostileStatActor{h})
}

// SkillReflectInput resolves h's reflected-skill chance for def.
func (h *Hostile) SkillReflectInput(def modelskill.Definition) formulas.SkillReflectInput {
	return formulas.SkillReflectInput{
		IgnoreResists:  def.IgnoreResists,
		CanBeReflected: def.CanBeReflected,
		Magic:          def.Magic,
		CastRange:      def.CastRange,
		ReflectChance:  creaturestat.NPCReflectChance(hostileChain{h}, hostileStatActor{h}, def.Magic, conditions.SkillOf(def.Extra().Stat)),
	}
}

// ManaDamageInput resolves the MP-damage formula input for a magic skill cast
// by caster against h.
func (h *Hostile) ManaDamageInput(caster creature.FormulaActor, def modelskill.Definition) (formulas.ManaDamageInput, bool) {
	return creature.ResolveManaDamageInput(caster, h, h.MaxMPValue(), def)
}

// LethalInput resolves a lethal-strike roll against h.
func (h *Hostile) LethalInput(caster creature.FormulaActor, def modelskill.Definition) (formulas.LethalInput, bool) {
	if h.Invul() || !creature.CanDealDamage(caster) {
		return formulas.LethalInput{}, false
	}
	if caster == nil {
		return formulas.LethalInput{}, false
	}
	attacker := caster
	return formulas.LethalInput{
		Chance1:       def.Extra().LethalChance1,
		Chance2:       def.Extra().LethalChance2,
		MagicLevel:    def.MagicLevel,
		AttackerLevel: attacker.Level(),
		TargetLevel:   h.Level(),
		LethalMul:     attacker.Against(h.ConditionActor(), nil).CalcStat(stat.LethalRate, 1),
	}, true
}

// ApplyLethalOutcome applies a lethal-strike tier to h. The HP loss rolls
// no cast break of its own.
func (h *Hostile) ApplyLethalOutcome(outcome formulas.LethalOutcome, caster attackable.Combatant, def modelskill.Definition) {
	switch outcome {
	case formulas.LethalFull:
		h.reduceHP(h.HP()-1, caster, skillRef(def))
	case formulas.LethalHalf:
		h.reduceHP(h.HP()/2, caster, skillRef(def))
	}
}

// RaceMultiplier returns the physical-attack race term when h's template
// race has a paired attack/resist stat, or 1 otherwise.
func (h *Hostile) RaceMultiplier(attacker creature.FormulaActor) float64 {
	if attacker == nil {
		return 1
	}
	atk, res, ok := raceStats(h.Instance.Template.Race)
	if !ok {
		return 1
	}
	self := h.ConditionActor()
	return 1 + ((attacker.Against(self, nil).CalcStat(atk, 1) - creaturestat.NPCRaceResistance(hostileChain{h}, hostileStatActor{h}, res, self)) / 100)
}

func raceStats(r Race) (atk, res stat.Stat, ok bool) {
	switch r {
	case RaceMagicCreature:
		return stat.PAtkMCreatures, stat.PDefMCreatures, true
	case RaceBeast:
		return stat.PAtkBeasts, stat.PDefBeasts, true
	case RaceAnimal:
		return stat.PAtkAnimals, stat.PDefAnimals, true
	case RacePlant:
		return stat.PAtkPlants, stat.PDefPlants, true
	case RaceDragon:
		return stat.PAtkDragons, stat.PDefDragons, true
	case RaceGiant:
		return stat.PAtkGiants, stat.PDefGiants, true
	case RaceBug:
		return stat.PAtkInsects, stat.PDefInsects, true
	default:
		return 0, 0, false
	}
}

// WeaponGradePenalty reports false: NPCs carry no weapon grade to be
// under-skilled for.
func (h *Hostile) WeaponGradePenalty() bool { return false }

// skillRef names def's skill and level.
func skillRef(def modelskill.Definition) modelskill.Ref {
	return modelskill.Ref{ID: def.ID, Level: def.Level}
}
