package spawn

import (
	"os/exec"
	"slices"
	"strings"
	"testing"
)

// TestNoRuntimeDependency keeps the simulation runtime out of the spawn data
// package: what a maker does with a running group is script/npcmaker's.
func TestNoRuntimeDependency(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", ".").Output()
	if err != nil {
		t.Fatalf("go list -deps: %v", err)
	}
	deps := strings.Fields(string(out))
	if len(deps) == 0 {
		t.Fatal("go list reported no packages")
	}
	const sim = "github.com/fatal10110/acis_golang/internal/gameserver/sim"
	if slices.Contains(deps, sim) {
		t.Errorf("model/spawn depends on %s", sim)
	}
}
