package skill

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor"
	"github.com/fatal10110/acis_golang/internal/gameserver/party"
	"github.com/fatal10110/acis_golang/internal/gameserver/skill/effect"
	"github.com/fatal10110/acis_golang/shared/commons/rnd"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
)

type magicCaster interface {
	Actor
	Level() int
}

// weaponGradePenalized optionally reports whether the caster's equipped
// weapon grade is insufficient for the skill being cast (a flat magic-
// resist penalty); a caster without one is treated as unpenalized.
type weaponGradePenalized interface {
	WeaponGradePenalty() bool
}

type spoilHandler struct{ roll func(int) int }

func (spoilHandler) Types() []modelskill.SkillType {
	return []modelskill.SkillType{modelskill.SkillTypeSpoil}
}

// Use marks every live, unspoiled target as spoiled by the caster when the
// magic-resist roll succeeds.
func (h spoilHandler) Use(cast Cast) {
	caster, ok := cast.Caster.(magicCaster)
	if !ok {
		return
	}
	roll := rnd.Get
	if h.roll != nil {
		roll = h.roll
	}
	penalty := false
	if p, ok := cast.Caster.(weaponGradePenalized); ok {
		penalty = p.WeaponGradePenalty()
	}

	spoiler := effect.Spoiler{ObjectID: caster.ObjectID(), Level: caster.Level(), GradePenalty: penalty}
	for _, obj := range cast.Targets {
		target, ok := asNPC(obj)
		if !ok {
			continue
		}
		outcome := effect.Spoil(target, spoiler, cast.Skill.MagicLevel, cast.Skill.LevelDepend, roll)
		notify, ok := asPlayer(cast.Caster)
		if !ok {
			continue
		}
		switch outcome {
		case effect.SpoilAlready:
			notify.NotifySpoilAlready()
		case effect.SpoilResisted:
			notify.NotifyResistedSkill(actorName(target), cast.Skill.ID, 1)
		case effect.SpoilMarked:
			notify.NotifySpoilSuccess()
		}
	}
}

type sweepHandler struct{ ids objectIDAllocator }

// partyLooter hands an item its holder swept to its party, by the party's
// loot rule; LootForParty reports false when the holder is in no party.
type partyLooter interface {
	LootForParty(itemID int32, count int, spoil bool, origin party.LootOrigin) bool
}

func (sweepHandler) Types() []modelskill.SkillType {
	return []modelskill.SkillType{modelskill.SkillTypeSweep}
}

// Use drains every target's spoil pool into a player caster's inventory as
// earned items, then fully clears the pool — including its spoiler marker,
// reset together with it — and applies the
// skill's own self-targeted effects, if any. A caster that is not a player,
// or a handler without ids to create items with, leaves every pool alone.
// Sweeping has no slot check. A partied sweeper's items follow the party's
// loot rule, the swept monster deciding who is in range.
func (h sweepHandler) Use(cast Cast) {
	if h.ids == nil || cast.Caster == nil || cast.Caster.Kind() != actor.KindPlayer {
		return
	}
	sweeper, ok := cast.Caster.(earner)
	if !ok {
		return
	}
	sharer, _ := cast.Caster.(partyLooter)
	for _, obj := range cast.Targets {
		target, ok := asNPC(obj)
		if !ok {
			continue
		}
		pool := target.SpoilPool()
		if pool == nil || !pool.Sweepable() {
			continue
		}

		origin, _ := target.(party.LootOrigin)
		for _, swept := range pool.Sweep() {
			if sharer != nil && origin != nil && sharer.LootForParty(swept.ItemID, int(swept.Count), true, origin) {
				continue
			}
			sweeper.AddEarnedItem(swept.ItemID, int(swept.Count), h.ids.NextID)
		}
	}

	applyCasterSelfEffects(cast, cast.Skill)
}
