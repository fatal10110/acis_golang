package scriptfp

import (
	"maps"
	"slices"
	"testing"
)

var countClasses = []string{"quest.Q901_Counts", "script.ai.Walker"}

func countFixture(t *testing.T) map[string]Fingerprint {
	t.Helper()
	fps, err := Build("testdata/javacounts")
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	return byClass(fps)
}

// An NPC id is counted only outside event registrations: registration
// arguments, a loop of registrations, a constant or list that only they use,
// and a behavior's id list are all left out.
func TestBuildCountsNPCIDsOutsideRegistrations(t *testing.T) {
	ref := countFixture(t)
	if got, want := ref["quest.Q901_Counts"].IDs, map[string]int{"20005": 2, "20006": 2}; !maps.Equal(got, want) {
		t.Errorf("IDs = %v, want %v", got, want)
	}
	if got := ref["script.ai.Walker"].IDs; got != nil {
		t.Errorf("a behavior's own id list was counted: %v", got)
	}
}

func TestCheckCountsNPCIDs(t *testing.T) {
	ref := countFixture(t)
	amap := map[string]string{}
	for _, fp := range ref {
		for row := range fp.Calls {
			amap[row] = Inline
		}
	}
	const message = " is the number of times the reference and the Go package write the id outside event registrations"
	const scope = "quest.Q901_Counts+script.ai.Walker: "
	tests := []struct {
		name   string
		dir    string
		exempt []string
		want   []string
	}{
		{name: "faithful port", dir: "testdata/go/q901"},
		{
			name: "entry dropped while its id stays elsewhere",
			dir:  "testdata/go/q901dropped",
			want: []string{scope + "count 20006 2:1" + message},
		},
		{name: "exempt for these counts", dir: "testdata/go/q901dropped", exempt: []string{"count 20006 2:1"}},
		{
			name:   "exemption for other counts",
			dir:    "testdata/go/q901dropped",
			exempt: []string{"count 20006 3:1"},
			want: []string{
				scope + "count 20006 2:1" + message,
				scope + `exemption "count 20006 3:1" matches no difference`,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := check(ref, amap, tt.dir, countClasses, tt.exempt)
			if err != nil {
				t.Fatalf("check: %v", err)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("problems = %q, want %q", got, tt.want)
			}
		})
	}
}
