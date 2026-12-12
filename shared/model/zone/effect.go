package zone

import (
	"fmt"
	"strconv"
	"strings"
)

// TargetScope narrows which occupant families an effect zone works on.
type TargetScope uint8

// Effect target scopes, from narrowest to widest.
const (
	// ScopePlayer targets player characters only.
	ScopePlayer TargetScope = iota
	// ScopeSummon targets player-owned summons and pets only.
	ScopeSummon
	// ScopePlayable targets players and their summons.
	ScopePlayable
	// ScopeNPC targets world NPCs and monsters only.
	ScopeNPC
	// ScopeCreature targets every occupant.
	ScopeCreature
)

// ParseTargetScope maps the data files' target type names onto TargetScope.
func ParseTargetScope(s string) (TargetScope, error) {
	switch s {
	case "Player":
		return ScopePlayer, nil
	case "Summon":
		return ScopeSummon, nil
	case "Playable":
		return ScopePlayable, nil
	case "Npc":
		return ScopeNPC, nil
	case "Creature":
		return ScopeCreature, nil
	default:
		return 0, fmt.Errorf("zone: unknown target scope %q", s)
	}
}

// Matches reports whether an occupant of class c falls under the scope.
func (s TargetScope) Matches(c Class) bool {
	switch s {
	case ScopePlayer:
		return c == ClassPlayer
	case ScopeSummon:
		return c == ClassSummon
	case ScopePlayable:
		return c.Playable()
	case ScopeNPC:
		return c == ClassNPC
	case ScopeCreature:
		return true
	default:
		return false
	}
}

// SkillRef names one skill at one level.
type SkillRef struct {
	ID    int
	Level int
}

// ParseSkillRefs parses the data files' skill list syntax: semicolon
// separated "id-level" pairs. An empty list is no skills.
func ParseSkillRefs(raw string) ([]SkillRef, error) {
	if raw == "" {
		return nil, nil
	}
	parts := strings.Split(raw, ";")
	refs := make([]SkillRef, 0, len(parts))
	for _, part := range parts {
		idLevel := strings.Split(part, "-")
		if len(idLevel) != 2 {
			return nil, fmt.Errorf("zone: malformed skill reference %q", part)
		}
		id, err := strconv.Atoi(idLevel[0])
		if err != nil {
			return nil, fmt.Errorf("zone: malformed skill reference %q: %w", part, err)
		}
		level, err := strconv.Atoi(idLevel[1])
		if err != nil {
			return nil, fmt.Errorf("zone: malformed skill reference %q: %w", part, err)
		}
		refs = append(refs, SkillRef{ID: id, Level: level})
	}
	return refs, nil
}
