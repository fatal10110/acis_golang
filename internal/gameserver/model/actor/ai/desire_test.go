package ai

import (
	"testing"

	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/fatal10110/acis_golang/shared/model/skill"
)

// TestActionRequests pins which actions ask for the same thing, whichever of
// the two is queued first.
func TestActionRequests(t *testing.T) {
	target := actor(2)
	otherTarget := actor(3)

	tests := []struct {
		name string
		a, b Action
		want bool
	}{
		{
			name: "wander always equal",
			a:    WanderAction{},
			b:    WanderAction{},
			want: true,
		},
		{
			name: "attack same final target",
			a:    AttackAction{Target: target},
			b:    AttackAction{Target: target},
			want: true,
		},
		{
			name: "attack different final target",
			a:    AttackAction{Target: target},
			b:    AttackAction{Target: otherTarget},
			want: false,
		},
		{
			name: "different kind",
			a:    AttackAction{Target: target},
			b:    FleeAction{Target: target},
			want: false,
		},
		{
			name: "cast requires same target and skill",
			a:    CastAction{Target: target, Skill: skill.Ref{ID: 1, Level: 2}},
			b:    CastAction{Target: target, Skill: skill.Ref{ID: 1, Level: 2}},
			want: true,
		},
		{
			name: "cast rejects different skill level",
			a:    CastAction{Target: target, Skill: skill.Ref{ID: 1, Level: 2}},
			b:    CastAction{Target: target, Skill: skill.Ref{ID: 1, Level: 3}},
			want: false,
		},
		{
			name: "pick up requires same item",
			a:    PickUpAction{ItemObjectID: 7},
			b:    PickUpAction{ItemObjectID: 7},
			want: true,
		},
		{
			name: "social requires same id",
			a:    SocialAction{ID: 7},
			b:    SocialAction{ID: 8},
			want: false,
		},
		{
			name: "move route requires same route name",
			a:    MoveRouteAction{Route: "patrol"},
			b:    MoveRouteAction{Route: "patrol"},
			want: true,
		},
		{
			name: "move route rejects different route name",
			a:    MoveRouteAction{Route: "patrol"},
			b:    MoveRouteAction{Route: "guard"},
			want: false,
		},
		{
			name: "move to within tolerance",
			a:    MoveToAction{Location: location.Location{X: 0, Y: 0, Z: 0}},
			b:    MoveToAction{Location: location.Location{X: 10, Y: 10, Z: 20}},
			want: true,
		},
		{
			name: "move to beyond ground tolerance",
			a:    MoveToAction{Location: location.Location{X: 0, Y: 0, Z: 0}},
			b:    MoveToAction{Location: location.Location{X: 30, Y: 0, Z: 0}},
			want: false,
		},
		{
			name: "move to beyond height tolerance",
			a:    MoveToAction{Location: location.Location{X: 0, Y: 0, Z: 0}},
			b:    MoveToAction{Location: location.Location{X: 0, Y: 0, Z: 31}},
			want: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.a.requests(tc.b); got != tc.want {
				t.Errorf("requests() = %v, want %v", got, tc.want)
			}
			// The match must be symmetric.
			if got := tc.b.requests(tc.a); got != tc.want {
				t.Errorf("reverse requests() = %v, want %v", got, tc.want)
			}
		})
	}
}
