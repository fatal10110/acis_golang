package effect

import (
	"testing"

	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
)

// TestKnownEffectMatchesBuiltKinds checks that the names the data loaders
// accept (shared/model/skill) are exactly the effects New can build.
func TestKnownEffectMatchesBuiltKinds(t *testing.T) {
	t.Parallel()
	loaded := make(map[string]bool)
	for _, name := range modelskill.EffectNames() {
		loaded[name] = true
		if !Known(name) {
			t.Errorf("loaders accept effect %q, but New cannot build it", name)
		}
	}
	for name := range coreKinds {
		if !loaded[name] {
			t.Errorf("New builds effect %q, but the loaders reject it", name)
		}
	}
}
