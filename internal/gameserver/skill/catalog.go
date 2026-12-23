package skill

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
)

// TopLevelDefinitions returns every loaded skill at its highest regular
// (non-enchant) level, ordered by id.
func (p *Persistence) TopLevelDefinitions() []modelskill.Definition {
	if p == nil {
		return nil
	}
	return p.skills.TopLevels()
}

// KeyedDefinition resolves id and level the way the skill table's combined
// key does: the two fold into one id*256+level key (32-bit, wrapping), so a
// level outside 0-255 lands on another id's level, and the definition at
// that key is returned.
func (p *Persistence) KeyedDefinition(id, level int32) (*modelskill.Definition, bool) {
	key := id*modelskill.KeyLevels + level
	if key < 0 {
		return nil, false
	}
	return p.definition(modelskill.Ref{ID: modelskill.ID(key / modelskill.KeyLevels), Level: int(key % modelskill.KeyLevels)})
}

// ForgetSkill takes skillID away from c with its passive stats. With store
// set, its character_skills row is deleted too.
func (p *Persistence) ForgetSkill(c *player.Character, skillID int, store bool) {
	// A removal attaches nothing, so it cannot fail.
	_ = p.setKnownSkill(c, skillID, 0, store)
}

// skillCaster is a cast controller that names the skill it is casting.
type skillCaster interface {
	CurrentSkill() (*modelskill.Definition, bool)
}

// DropSkill takes skillID away from c, on its queue; a skill c does not know is
// left alone. The skill its level brought along goes with it, a cast of it in
// flight stops, its passive stats and effects end, and with store set its
// character_skills row is deleted.
func (p *Persistence) DropSkill(c *player.Character, skillID int, store bool) {
	level := c.SkillLevel(skillID)
	if level <= 0 {
		return
	}
	def, known := p.Definition(modelskill.Ref{ID: modelskill.ID(skillID), Level: level})
	p.ForgetSkill(c, skillID, store)
	if known && def.Extra().TriggeredID > 1 {
		p.DropSkill(c, def.Extra().TriggeredID, false)
	}
	if cast, ok := c.CastControl().(skillCaster); ok {
		if cur, casting := cast.CurrentSkill(); casting && int(cur.ID) == skillID {
			c.StopCast()
		}
	}
	c.StopSkillEffectsByID(modelskill.ID(skillID))
}
