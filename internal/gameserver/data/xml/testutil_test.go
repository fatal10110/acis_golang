package xml

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/fatal10110/acis_golang/internal/testsupport/datapack"
)

// datapackPath resolves rel under the shared aCis_datapack checkout (the
// same files the reference server loads), skipping the calling test when the
// checkout is absent.
func datapackPath(t *testing.T, rel string) string {
	t.Helper()
	return datapack.Path(t, rel)
}

// writeXMLFixture writes a small XML fixture for parser error-path tests.
func writeXMLFixture(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write test fixture %q: %v", path, err)
	}
}

// skillFixture wraps extra as the only non-required content of a one-level
// <skill> element that is otherwise valid, so an error case isolates the
// attribute or child under test.
func skillFixture(extra string) string {
	return `<list><skill id="1" name="x" levels="1"><set name="target" val="ONE"/><set name="skillType" val="PDAM"/><set name="operateType" val="ACTIVE"/>` + extra + `</skill></list>`
}

// writeItemFile creates name under dir with body wrapped in a <list> root,
// mirroring how a shipped item template file is shaped.
func writeItemFile(t *testing.T, dir, name, body string) {
	t.Helper()
	content := "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<list>\n" + body + "\n</list>\n"
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// abortSets are the <set> values every fixture skill needs to build.
const abortSets = `<set name="target" val="ONE"/><set name="skillType" val="PDAM"/><set name="operateType" val="ACTIVE"/>`

// abortFile is a skill file holding a valid skill 1, the skill element open
// (default: skill 2 with one level) with the standard sets plus body, and a
// valid skill 3.
func abortFile(open, body string) string {
	if open == "" {
		open = `<skill id="2" name="b" levels="1">`
	}
	return `<list>` +
		`<skill id="1" name="a" levels="1">` + abortSets + `</skill>` +
		open + abortSets + body + `</skill>` +
		`<skill id="3" name="c" levels="1">` + abortSets + `</skill>` +
		`</list>`
}
