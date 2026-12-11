package npc

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/creature"
	"github.com/fatal10110/acis_golang/shared/skill/conditions"
	"github.com/fatal10110/acis_golang/shared/skill/creaturestat"
	"github.com/fatal10110/acis_golang/shared/skill/stat"
)

// Against is h's stats read for a calculation against target run for
// skill (either nil for none).
func (h *Hostile) Against(target conditions.Actor, skill conditions.Skill) creature.SkillStats {
	return hostileSkillStats{h: h, target: target, skill: skill}
}

type hostileSkillStats struct {
	h      *Hostile
	target conditions.Actor
	skill  conditions.Skill
}

func (s hostileSkillStats) CalcStat(st stat.Stat, base float64) float64 {
	return creaturestat.Calc(hostileChain{s.h}, st, hostileStatActor{s.h}, base, s.target, s.skill)
}

func (s hostileSkillStats) PAtk() float64 {
	return creaturestat.NPCPAtk(hostileChain{s.h}, hostileStatActor{s.h}, s.target)
}

func (s hostileSkillStats) PDef() float64 {
	return creaturestat.NPCPDef(hostileChain{s.h}, hostileStatActor{s.h}, s.h.raidBaseMultipliers().Defence, s.target)
}

func (s hostileSkillStats) MAtk() float64 {
	return creaturestat.NPCMAtk(hostileChain{s.h}, hostileStatActor{s.h}, s.target, s.skill)
}

func (s hostileSkillStats) MDef() float64 {
	return creaturestat.NPCMDef(hostileChain{s.h}, hostileStatActor{s.h}, s.h.raidBaseMultipliers().Defence, s.target, s.skill)
}

// Evasion is the physical evasion rating (per-mille), finalized through the
// stat calculator (base DEX/level plus any active buff/debuff).
func (s hostileSkillStats) Evasion() int {
	return creaturestat.NPCEvasion(hostileChain{s.h}, hostileStatActor{s.h}, s.target)
}

// CriticalRate is the physical critical rate, capped at 500.
func (s hostileSkillStats) CriticalRate() float64 {
	return creaturestat.NPCCriticalRate(hostileChain{s.h}, hostileStatActor{s.h}, s.target)
}

func (s hostileSkillStats) MagicCriticalRate() float64 {
	return creaturestat.NPCMagicCriticalRate(hostileChain{s.h}, hostileStatActor{s.h}, s.target, s.skill)
}
