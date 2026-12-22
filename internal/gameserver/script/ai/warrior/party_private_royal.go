package warrior

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/script"
	"github.com/fatal10110/acis_golang/shared/model/skill"
)

// QueenAntPrivateRoyalGuardAnt is QueenAntPrivateRoyalGuardAnt: Queen Ant's
// royal guard, a PartyPrivateWarrior that curses an attacker more than 8
// levels above it and drops its hate, and mutes such a caster. Any other
// hit leaves it unmoved.
func QueenAntPrivateRoyalGuardAnt() script.Script {
	base := PartyPrivateHooks()
	return script.Script{Dir: partyPrivateDir, Behavior: true, NPCs: []int32{29005}, Hooks: base.With(script.Hooks{
		OnAttacked: func(_ *script.Script, e script.Attacked) {
			n, attacker := e.NPC, e.Attacker
			if attacker.Level() > n.Level()+8 {
				n.AddCastDesire(attacker, skill.Ref{ID: 4515, Level: 1}, 1000000)
				n.StopHate(attacker)
			}
		},
		OnSeeSpell: func(s *script.Script, e script.SeeSpell) {
			if raidMute(e.NPC, e.Caster) {
				return
			}
			base.SeeSpell(s, e)
		},
	})}
}

// healMasterAndBomb makes n, under 40% of its HP with a live master, want
// to heal that master and blow itself up, on a draw under 33.
func healMasterAndBomb(s *script.Script, n *script.NPC) {
	if s.Rnd(100) < 33 && n.HPRatio() < 0.4 {
		if master := n.Master(); master != nil && !master.Dead() {
			n.CastByType(master, npc.SkillTypeMagicHeal, 1000000)
			n.CastByType(n, npc.SkillTypeBomb, 1000000)
		}
	}
}

// RoyalRushPartyPrivateBomb is RoyalRushPartyPrivateBomb: a
// PartyPrivateWarrior that may strike the player it most wants to attack
// with its physical special skill and, low on HP, heal its master and blow
// itself up.
func RoyalRushPartyPrivateBomb() script.Script {
	base := PartyPrivateHooks()
	return script.Script{Dir: partyPrivateDir, Behavior: true, NPCs: []int32{21437}, Hooks: base.With(script.Hooks{
		OnAttacked: func(s *script.Script, e script.Attacked) {
			n, attacker := e.NPC, e.Attacker
			if attacker.Playable() {
				if topDesireTarget := n.TopDesireTarget(); topDesireTarget != nil && script.Same(topDesireTarget, attacker) {
					if s.Rnd(100) < 33 {
						n.CastByType(attacker, npc.SkillTypePhysicalSpecial1, 1000000)
					}
					healMasterAndBomb(s, n)
				}
			}
			base.Attacked(s, e)
		},
		OnPartyAttacked: func(s *script.Script, e script.PartyAttacked) {
			healMasterAndBomb(s, e.Called)
			base.PartyAttacked(s, e)
		},
	})}
}

// RoyalRushPartyPrivateHate is RoyalRushPartyPrivateHate: a
// PartyPrivateWarrior that buffs itself as it appears and may draw the
// hate of the player it most wants to attack, or of a party member's
// attacker.
func RoyalRushPartyPrivateHate() script.Script {
	base := PartyPrivateHooks()
	return script.Script{Dir: partyPrivateDir, Behavior: true, NPCs: []int32{21435}, Hooks: base.With(script.Hooks{
		OnCreated: func(s *script.Script, e script.Created) {
			e.NPC.CastByType(e.NPC, npc.SkillTypeSelfBuff, 1000000)
			base.Created(s, e)
		},
		OnAttacked: func(s *script.Script, e script.Attacked) {
			n, attacker := e.NPC, e.Attacker
			if attacker.Playable() {
				if topDesireTarget := n.TopDesireTarget(); topDesireTarget != nil && s.Rnd(100) < 33 && script.Same(topDesireTarget, attacker) {
					n.CastByType(attacker, npc.SkillTypeMobHate, 1000000)
				}
			}
			base.Attacked(s, e)
		},
		OnPartyAttacked: func(s *script.Script, e script.PartyAttacked) {
			if s.Rnd(100) < 10 {
				e.Called.CastByType(e.Target, npc.SkillTypeMobHate, 1000000)
			}
			base.PartyAttacked(s, e)
		},
	})}
}
