package xml

import (
	"path/filepath"
	"testing"

	"github.com/fatal10110/acis_golang/shared/model/skill"
)

// TestLaterSkillDefinitionWins requires a (skill, level) defined more than
// once to read as the definition loaded last: by a later element of the same
// file, or by a later file.
func TestLaterSkillDefinitionWins(t *testing.T) {
	dir := t.TempDir()
	writeXMLFixture(t, filepath.Join(dir, "a.xml"), `<list>
		<skill id="1" levels="2" name="first">`+abortSets+`</skill>
		<skill id="2" levels="1" name="first">`+abortSets+`</skill>
		<skill id="2" levels="1" name="same file">`+abortSets+`</skill>
	</list>`)
	writeXMLFixture(t, filepath.Join(dir, "b.xml"), `<list><skill id="1" levels="1" name="later file">`+abortSets+`</skill></list>`)

	table, err := LoadSkillDefinitions(dir, OnProblem(func(p Problem) { t.Errorf("unexpected problem: %v", p.Err) }))
	if err != nil {
		t.Fatal(err)
	}
	if got := table.Len(); got != 3 {
		t.Fatalf("Len = %d, want 3", got)
	}
	for _, want := range []struct {
		id    skill.ID
		level int
		name  string
	}{{1, 1, "later file"}, {1, 2, "first"}, {2, 1, "same file"}} {
		def, ok := table.Get(want.id, want.level)
		if !ok || def.Name != want.name {
			t.Errorf("Get(%d, %d) = %+v, %v; want name %q", want.id, want.level, def, ok, want.name)
		}
	}
}
