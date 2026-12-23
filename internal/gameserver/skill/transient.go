package skill

import (
	"fmt"

	"github.com/fatal10110/acis_golang/internal/gameserver/clan"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
)

// GrantTransientSkills adds each of refs to c's known-skill set without
// persisting it, for skills c holds only while something outside its own
// learning lasts (its clan's skills). A passive one's stat functions are
// attached; a skill c already knows at that level changes nothing, and at
// another level the known level's functions are dropped first. A ref
// naming no loaded skill is skipped.
func (p *Persistence) GrantTransientSkills(c *player.Character, refs []modelskill.Ref) error {
	if p == nil || c == nil {
		return nil
	}
	grants := make([]itemSkillGrant, 0, len(refs))
	for _, ref := range refs {
		g, ok, err := p.listenerSkillGrant(ref)
		if err != nil {
			return fmt.Errorf("grant skill %d level %d: %w", ref.ID, ref.Level, err)
		}
		if ok {
			grants = append(grants, g)
		}
	}
	p.grantItemSkills(c, grants)
	return nil
}

// RevokeSkills drops each of ids from c's known-skill set with the stat
// functions of the level c knows it at; an id c does not know is skipped.
func (p *Persistence) RevokeSkills(c *player.Character, ids []modelskill.ID) {
	if c == nil {
		return
	}
	for _, id := range ids {
		removeItemSkill(c, int(id))
	}
}

// SetHero gives c hero status, or takes it: the hero skills come with the
// status only on the base class and go otherwise.
func (p *Persistence) SetHero(c *player.Character, isHero bool) error {
	var err error
	if p != nil {
		if isHero && !c.SubclassActive() {
			err = p.GrantTransientSkills(c, modelskill.HeroSkills())
		} else {
			for _, ref := range modelskill.HeroSkills() {
				p.DropSkill(c, int(ref.ID), false)
			}
		}
	}
	c.SetHero(isHero)
	return err
}

// GiveNobleSkills gives a noble c the noble skills, without storing them.
func (p *Persistence) GiveNobleSkills(c *player.Character) error {
	if !c.IsNoble() {
		return nil
	}
	return p.GrantTransientSkills(c, modelskill.NobleSkills())
}

// GiveClanSkills gives c the skills of cl a member of clan rank pledgeClass
// holds: none while the clan's reputation is 0 or less or c fights in the
// Olympiad. Nothing is stored.
func (p *Persistence) GiveClanSkills(c *player.Character, cl *clan.Clan, pledgeClass int) error {
	skills, ok := cl.SkillsFor(pledgeClass, c.OlympiadMode(), p.ClanSkillMinClass)
	if !ok {
		return nil
	}
	return p.GrantTransientSkills(c, clan.SkillRefs(skills))
}

// ClanSkillMinClass reads a clan skill's minimum clan rank off its definition;
// a skill whose definition is not loaded has none.
func (p *Persistence) ClanSkillMinClass(sk clan.Skill) (int, bool) {
	if p == nil {
		return 0, false
	}
	def, ok := p.Definition(sk.Ref())
	if !ok {
		return 0, false
	}
	return def.Extra().MinPledgeClass, true
}

// GiveSiegeSkills gives c the siege skills of a clan leader; nothing is
// stored.
func (p *Persistence) GiveSiegeSkills(c *player.Character) error {
	return p.GrantTransientSkills(c, modelskill.SiegeSkills(c.IsNoble()))
}
