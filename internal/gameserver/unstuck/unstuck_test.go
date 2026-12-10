package unstuck

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/admin"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/skill"
)

// /unstuck casts Escape: 5 minutes (2099) for a player, announced first, and
// Escape: 1 second (2100) for a game master, unannounced. A player at an
// Olympiad match, observing, in the festival, jailed or in a boss zone may use
// neither, game master or not (Escape.useUserCommand).
func TestDecide(t *testing.T) {
	user, gm := admin.AccessLevel{}, admin.AccessLevel{IsGM: true}

	for _, tc := range []struct {
		name   string
		rights admin.AccessLevel
		want   Escape
	}{
		{"player", user, Escape{Skill: skill.Ref{ID: 2099, Level: 1}, Timed: true}},
		{"game master", gm, Escape{Skill: skill.Ref{ID: 2100, Level: 1}}},
	} {
		got, ok := Decide(tc.rights, State{})
		if !ok || got != tc.want {
			t.Errorf("%s: Decide() = %+v, %v, want %+v, true", tc.name, got, ok, tc.want)
		}
	}

	for _, tc := range []struct {
		name  string
		state State
	}{
		{"olympiad match", State{OlympiadMode: true}},
		{"observing", State{Observing: true}},
		{"festival participant", State{FestivalParticipant: true}},
		{"jailed", State{Jailed: true}},
		{"boss zone", State{InBossZone: true}},
	} {
		for _, rights := range []admin.AccessLevel{user, gm} {
			if got, ok := Decide(rights, tc.state); ok {
				t.Errorf("%s (gm %v): Decide() = %+v, true, want refused", tc.name, rights.IsGM, got)
			}
		}
	}
}
