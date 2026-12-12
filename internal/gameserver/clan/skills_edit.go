package clan

import "context"

// SetSkill has cl know sk at its level, stored, replacing the level it
// knew before. It reports false, changing nothing, when cl already knows
// that very level.
func (s *Service) SetSkill(cl *Clan, sk Skill) bool {
	cl.mu.Lock()
	defer cl.mu.Unlock()
	if level, ok := cl.skills[sk.ID]; ok && level == sk.Level {
		return false
	}
	cl.putSkillLocked(sk.ID, sk.Level)
	clanID := cl.id
	s.write(clanID, "store clan skill", func(ctx context.Context, st Store) error { return st.SaveSkill(ctx, clanID, sk) })
	return true
}

// RaiseSkills has cl know each of skills it does not know, or knows at a
// lower level, at that skill's level, each stored by a write of its own: a
// row that is slow to land costs the others none of their time. It reports
// false, changing nothing, when cl already knows every one of them at its
// level or above.
func (s *Service) RaiseSkills(cl *Clan, skills []Skill) bool {
	cl.mu.Lock()
	defer cl.mu.Unlock()
	clanID := cl.id
	raised := false
	for _, sk := range skills {
		if level, ok := cl.skills[sk.ID]; ok && level >= sk.Level {
			continue
		}
		cl.putSkillLocked(sk.ID, sk.Level)
		s.write(clanID, "store clan skill", func(ctx context.Context, st Store) error { return st.SaveSkill(ctx, clanID, sk) })
		raised = true
	}
	return raised
}

// RemoveSkill has cl forget skill id, its row deleted. It reports false
// when cl does not know it.
func (s *Service) RemoveSkill(cl *Clan, id int) bool {
	cl.mu.Lock()
	defer cl.mu.Unlock()
	if _, ok := cl.skills[id]; !ok {
		return false
	}
	delete(cl.skills, id)
	cl.skillOrder.Remove(int32(id))
	clanID := cl.id
	s.write(clanID, "remove clan skill", func(ctx context.Context, st Store) error { return st.RemoveSkill(ctx, clanID, id) })
	return true
}

// RemoveAllSkills has cl forget every skill it knows, its rows deleted,
// and returns them in ascending id order. It reports false when cl knows
// none.
func (s *Service) RemoveAllSkills(cl *Clan) ([]Skill, bool) {
	cl.mu.Lock()
	defer cl.mu.Unlock()
	if len(cl.skills) == 0 {
		return nil, false
	}
	removed := cl.skillsLocked()
	for _, sk := range removed {
		cl.skillOrder.Remove(int32(sk.ID))
	}
	clear(cl.skills)
	clanID := cl.id
	s.write(clanID, "remove clan skills", func(ctx context.Context, st Store) error { return st.RemoveAllSkills(ctx, clanID) })
	return removed, true
}
