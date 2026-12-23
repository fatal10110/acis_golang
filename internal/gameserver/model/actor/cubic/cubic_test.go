package cubic

import (
	"reflect"
	"testing"
	"time"

	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
)

func TestSkillIDs(t *testing.T) {
	tests := []struct {
		id   ID
		want []int
	}{
		{Storm, []int{4049}},
		{Poltergeist, []int{4053, 4054, 4055}},
		{Attract, []int{5115, 5116}},
		{ID(99), nil},
	}
	for _, tt := range tests {
		if got := SkillIDs(tt.id); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("SkillIDs(%v) = %v, want %v", tt.id, got, tt.want)
		}
	}
}

func TestGrantOfLevel(t *testing.T) {
	tests := []struct {
		name string
		def  modelskill.Definition
		want int
	}{
		{"regular skill passes level through", modelskill.Definition{ID: 10, Level: 5}, 5},
		{"Life Cubic for Beginners forces level 8", modelskill.Definition{ID: 4338, Level: 1}, 8},
		{"enchanted level above 100 collapses via the reference formula", modelskill.Definition{ID: 10, Level: 121}, 11},
		{"non-exact-multiple truncates toward zero like Java int division", modelskill.Definition{ID: 10, Level: 125}, 11},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GrantOf(tt.def).Level; got != tt.want {
				t.Fatalf("GrantOf(%+v).Level = %d, want %d", tt.def, got, tt.want)
			}
		})
	}
}

// CubicList.addOrRefreshCubic is handed (int) matk, the summoning skill's
// power; the activation time is in seconds, the lifetime in milliseconds.
func TestGrantOfReadsTheSummoningSkill(t *testing.T) {
	def := modelskill.Definition{ID: 10, Level: 3, Power: 919.9}.WithExtra(modelskill.Extra{
		NpcID: int(Storm), CubicActivationTime: 8, CubicActivationChance: 30, SummonTotalLifeTime: 900_000,
	})
	want := Grant{ID: Storm, Level: 3, ActivationChance: 30, MAtk: 919, Interval: 8 * time.Second, Lifetime: 15 * time.Minute}
	if got := GrantOf(def); got != want {
		t.Fatalf("GrantOf() = %+v, want %+v", got, want)
	}
}
