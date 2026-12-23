package xml

import (
	"os/exec"
	"slices"
	"strings"
	"testing"
)

// TestNoLiveActorDependency keeps the live player, NPC and restart packages
// out of the loaders: the types they fill live in the shared module, and
// those packages bring much of the server's runtime with them.
func TestNoLiveActorDependency(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", ".").Output()
	if err != nil {
		t.Fatalf("go list -deps: %v", err)
	}
	const model = "github.com/fatal10110/acis_golang/internal/gameserver/model/"
	deps := strings.Fields(string(out))
	if len(deps) == 0 {
		t.Fatal("go list reported no packages")
	}
	for _, live := range []string{model + "actor/player", model + "actor/npc", model + "restart"} {
		if slices.Contains(deps, live) {
			t.Errorf("data/xml depends on %s", live)
		}
	}
}
