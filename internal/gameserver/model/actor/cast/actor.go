package cast

import (
	"time"

	modelactor "github.com/fatal10110/acis_golang/internal/gameserver/model/actor"
	"github.com/fatal10110/acis_golang/internal/gameserver/skill/effect"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
	"github.com/fatal10110/acis_golang/shared/skill/conditions"
	"github.com/fatal10110/acis_golang/shared/skill/stat"
)

// Actor is the creature a cast controller casts for: what its casts read and
// what they take from it. NPCs, summons and players implement it themselves.
type Actor interface {
	// Kind decides which rules the actor's casts follow (NewController).
	Kind() modelactor.Kind

	AttackSpeed() int
	MagicAttackSpeed() int
	CalcStat(st stat.Stat, base float64) float64
	EffectList() *effect.List

	HP() float64
	MPValue() float64
	// ConsumeMP and ConsumeHP pay a skill's own cost, always whole points.
	// Paying one may end the cast: the actor calls back into its controller.
	ConsumeMP(amount float64)
	ConsumeHP(amount float64)

	SkillDisabled(key int32) bool
	DisableSkill(key int32, delay time.Duration)
	AddSkillReuse(ref modelskill.Ref, key int32, delay time.Duration)

	SpiritshotCharged() bool
	BlessedSpiritshotCharged() bool
	// HeldItemTypeMask is the item-type bits of the caster's weapon and
	// shield, which a skill's weaponsAllowed list must share one bit with.
	HeldItemTypeMask() int32
}

// PlayableActor is what the casts of a player or its summon need on top of
// Actor. An NPC's casts are held by no blanket skill lock, no <cond> clause
// and no Olympiad ban, and an NPC carries no items for a skill to cost.
type PlayableActor interface {
	Actor
	conditions.Source

	// AllSkillsDisabled reports the blanket skill lock CanCast gates on.
	AllSkillsDisabled() bool
	// SkillItemCount is how many units of itemID a skill's item cost is
	// checked against: the player's own, for a summon its owner's.
	SkillItemCount(itemID int) int
	// ActingPlayerInOlympiad reports whether the player acting for the
	// caster (the player itself, or a summon's owner) is in Olympiad mode,
	// where hero and RESURRECT skills are refused.
	ActingPlayerInOlympiad() bool
}

// playerCaster is what a player's casts need on top of PlayableActor.
type playerCaster interface {
	PlayableActor

	// SkillMastery rolls whether def's cast skips its reuse.
	SkillMastery(def *modelskill.Definition) bool
	ConsumeItem(itemID, count int) bool
	// GroundTargetUnset reports whether a ground-targeted cast has no signet
	// point set.
	GroundTargetUnset() bool
	// ExitSignetGround drops the caster's live ground-signet effect on abort.
	ExitSignetGround()
	// EnableAllSkills lifts the blanket skill lock on abort.
	EnableAllSkills()
	// IncreaseCharges and DecreaseCharges apply a skill's Force/Soul charges
	// at hit time.
	IncreaseCharges(count, max int) bool
	DecreaseCharges(count int) bool

	// HasSummon, Mounted, AttackingNow and InBoat hold back a servitor
	// summon: a summon already out, a mount, a swing in flight, a boat. The
	// attack stance that outlives a swing does not count as one.
	HasSummon() bool
	Mounted() bool
	AttackingNow() bool
	InBoat() bool
}

// mp and hp are the caster's MP and HP in whole points, as a skill's cost is.
func (c *Controller) mp() int { return int(c.actor.MPValue()) }
func (c *Controller) hp() int { return int(c.actor.HP()) }

func (c *Controller) attackSpeed(magic bool) int {
	if magic {
		return c.actor.MagicAttackSpeed()
	}
	return c.actor.AttackSpeed()
}

// reuseRate is the caster's reuse-delay multiplier for a magic or physical
// skill, its live mReuse or pReuse stat.
func (c *Controller) reuseRate(magic bool) float64 {
	if magic {
		return c.actor.CalcStat(stat.MagicReuseRate, 1)
	}
	return c.actor.CalcStat(stat.PReuse, 1)
}

// mpInitialCost is def's up-front MP cost, scaled by the caster's skill
// MP-consume rate.
func (c *Controller) mpInitialCost(def *modelskill.Definition) int {
	return c.scaleMP(def, def.MPInitialConsume)
}

// mpCost is def's MP cost at the hit. A dance or song costs more for each one
// already active on the caster; the sum is then scaled by the caster's skill
// MP-consume rate.
func (c *Controller) mpCost(def *modelskill.Definition) int {
	mp := def.MPConsume
	if def.Dance {
		mp += c.actor.EffectList().DanceCount() * def.Extra().NextDanceCost
	}
	return c.scaleMP(def, mp)
}

// scaleMP applies the consume rate def's MP costs are scaled by: the dance
// rate for a dance or song, else the magical or physical one.
func (c *Controller) scaleMP(def *modelskill.Definition, mp int) int {
	rate := stat.PhysicalMpConsumeRate
	switch {
	case def.Dance:
		rate = stat.DanceMpConsumeRate
	case def.Magic:
		rate = stat.MagicalMpConsumeRate
	}
	return int(c.actor.CalcStat(rate, float64(mp)))
}

// allSkillsDisabled reports the caster's blanket skill lock.
func (c *Controller) allSkillsDisabled() bool {
	return c.playable != nil && c.playable.AllSkillsDisabled()
}

// skillItemCount is how many units of itemID the caster can pay a skill with;
// an NPC carries none.
func (c *Controller) skillItemCount(itemID int) int {
	if c.playable == nil {
		return 0
	}
	return c.playable.SkillItemCount(itemID)
}

// consumeItem takes a skill's own item cost and reports whether it was paid.
// A summon's cast only checks its owner's stack: it takes nothing and counts
// as paid.
func (c *Controller) consumeItem(itemID, count int) bool {
	if c.player != nil {
		return c.player.ConsumeItem(itemID, count)
	}
	return c.playable != nil
}
