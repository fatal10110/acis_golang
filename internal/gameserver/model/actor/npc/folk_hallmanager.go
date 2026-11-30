package npc

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/ai"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/event"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/skill"
)

// hallBuffCheckMs is how long, in milliseconds, a clan hall manager waits
// between two checks of its own support buff.
const hallBuffCheckMs = 300_000

// The skill a clan hall manager buffs itself with: 4367 without a support
// magic function, 4366 plus the function's level with one.
const (
	hallBuffBase    = 4366
	hallBuffDefault = 4367
)

// HallBuffs is what a clan hall manager finds and lands its own support
// buff with. A manager missing any of them lands nothing.
type HallBuffs struct {
	// SupportMagic reports the level of the support magic function of the
	// clan hall the NPC npcID manages, whether the hall rents one, and false
	// for an NPC managing no hall.
	SupportMagic func(npcID int) (level int, rented, ok bool)
	// Skills resolves the buff's definition.
	Skills skillDefinitions
	// Land lands def's effects on f from f itself, outside any cast.
	Land func(f *Folk, def skill.Definition)
}

// ClanHallManager reports whether f manages a clan hall: its dialog runs
// the hall's functions, and its AI buffs itself and answers the players it
// casts support magic on.
func (f *Folk) ClanHallManager() bool { return hostileKind(f.Instance) == KindClanHallManagerNpc }

// ResetSupportBuffCheck has a clan hall manager check its own support buff
// the next time its AI idles, as a change to its hall's support magic
// function does.
func (f *Folk) ResetSupportBuffCheck() { f.cast.buffCheckAt.Store(0) }

// hallManagerIdle is what a clan hall manager's AI does in place of
// idling: once every five minutes, it lands its own support buff. It neither
// stops nor changes stance.
func (f *Folk) hallManagerIdle() {
	now := f.now().UnixMilli()
	if now-f.cast.buffCheckAt.Load() <= hallBuffCheckMs {
		return
	}
	f.cast.buffCheckAt.Store(now)
	f.landHallBuff()
}

// landHallBuff lands on f the support buff its hall's support magic
// function level picks: 4366 plus that level, 4367 without the function. A
// manager of no hall, or a buff with no skill data, lands nothing.
func (f *Folk) landHallBuff() {
	b := f.cast.hallBuffs
	if b.SupportMagic == nil || b.Skills == nil || b.Land == nil {
		return
	}
	level, rented, ok := b.SupportMagic(f.NpcID())
	if !ok {
		return
	}
	id := hallBuffDefault
	if rented {
		id = hallBuffBase + level
	}
	def, ok := b.Skills.Definition(skill.Ref{ID: skill.ID(id), Level: 1})
	if !ok {
		return
	}
	b.Land(f, *def)
}

// supportCast acts on a clan hall manager's cast desire aimed at a player:
// a skill still in reuse does nothing; short of the skill's MP the manager
// only tells the player so; otherwise it acts on the desire as any NPC
// does and tells the player the magic was cast. Either answer carries the
// manager's MP.
func (f *Folk) supportCast(d *ai.Desire) {
	castAI := f.cast.castAI
	if !castAI.CanAttempt(d.FinalTarget, d.Skill) {
		return
	}
	noMana := f.MPValue() < float64(castAI.SkillMP(d.Skill))
	if !noMana {
		f.castOn(d)
	}
	f.emit(event.HallSupportCast{PlayerID: d.FinalTarget.ObjectID(), NoMana: noMana, MP: int(f.MPValue())})
}

// castsSupport reports whether f's desire d is a clan hall manager's
// support magic on a player.
func (f *Folk) castsSupport(d *ai.Desire) bool {
	return d.FinalTarget != nil && d.FinalTarget.Kind() == actor.KindPlayer && f.ClanHallManager()
}
