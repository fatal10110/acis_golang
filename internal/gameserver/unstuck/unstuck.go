// Package unstuck decides what the /unstuck command grants a player.
package unstuck

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/model/admin"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/skill"
)

// State is what can bar a player from /unstuck.
type State struct {
	OlympiadMode        bool
	Observing           bool
	FestivalParticipant bool
	Jailed              bool
	InBossZone          bool
}

// Escape is the way back to town /unstuck grants.
type Escape struct {
	// Skill is the cast that takes the player back to town.
	Skill skill.Ref
	// Timed marks the five-minute escape, announced to the player before
	// its cast.
	Timed bool
}

// Decide is the escape of a player under rights in state s: five minutes for a
// player, one second for a game master. False refuses it, game master or not:
// at an Olympiad match, observing, in the festival, jailed or in a boss zone.
func Decide(rights admin.AccessLevel, s State) (Escape, bool) {
	if s.OlympiadMode || s.Observing || s.FestivalParticipant || s.Jailed || s.InBossZone {
		return Escape{}, false
	}
	if rights.IsGM {
		return Escape{Skill: skill.Ref{ID: 2100, Level: 1}}, true
	}
	return Escape{Skill: skill.Ref{ID: 2099, Level: 1}, Timed: true}, true
}
