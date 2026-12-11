package xml

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/fatal10110/acis_golang/shared/geo/engine"
	"github.com/rs/zerolog"
)

// logLines decodes the JSON lines a zerolog logger wrote to buf.
func logLines(t *testing.T, buf *bytes.Buffer) []map[string]any {
	t.Helper()
	var lines []map[string]any
	dec := json.NewDecoder(buf)
	for dec.More() {
		var line map[string]any
		if err := dec.Decode(&line); err != nil {
			t.Fatalf("log line: %v", err)
		}
		lines = append(lines, line)
	}
	return lines
}

// wantLine checks one log line's message, every field named in want (a
// number as float64, as JSON decodes it), and whether it carries an error.
func wantLine(t *testing.T, line map[string]any, message string, want map[string]any, hasError bool) {
	t.Helper()
	// The skill level line has a field named "level", which, written after
	// the severity, is the one a decoder keeps.
	if _, named := want["level"]; (!named && line["level"] != "error") || line["message"] != message {
		t.Errorf("line = %v, want an error line %q", line, message)
	}
	for k, v := range want {
		if line[k] != v {
			t.Errorf("line field %q = %v, want %v (line %v)", k, line[k], v, line)
		}
	}
	if _, ok := line["error"]; ok != hasError {
		t.Errorf("line %v: error field present = %v, want %v", line, ok, hasError)
	}
}

// The data loaders report what they leave out to the server's log as one
// line each, with these messages and fields. Operators grep for them.
func TestLoadersLogWhatTheyLeaveOut(t *testing.T) {
	t.Parallel()

	t.Run("out-of-world door", func(t *testing.T) {
		t.Parallel()
		path := filepath.Join(t.TempDir(), "doors.xml")
		writeXMLFixture(t, path, `<list>
<door id="7" type="DOOR" level="1" name="out"><position x="1" y="2" z="3"/><coordinates><loc x="`+strconv.Itoa(engine.WorldXMin-1)+`" y="2"/><loc x="1" y="3"/><loc x="2" y="3"/></coordinates><stats hp="1" pDef="1" mDef="1" height="1"/></door>
</list>`)
		var buf bytes.Buffer
		if _, err := LoadDoors(path, zerolog.New(&buf)); err != nil {
			t.Fatal(err)
		}
		lines := logLines(t, &buf)
		if len(lines) != 1 {
			t.Fatalf("log lines = %v, want one", lines)
		}
		wantLine(t, lines[0], "data/xml: skipping out-of-world door", map[string]any{"door_id": float64(7), "file": path}, false)
	})

	t.Run("malformed item", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		writeItemFile(t, dir, "items.xml", `<item id="2" type="EtcItem"/>`)
		var buf bytes.Buffer
		if _, err := LoadItemTemplates(dir, zerolog.New(&buf)); err != nil {
			t.Fatal(err)
		}
		lines := logLines(t, &buf)
		if len(lines) != 1 {
			t.Fatalf("log lines = %v, want one", lines)
		}
		wantLine(t, lines[0], "data/xml: skipping malformed item template", map[string]any{"file": filepath.Join(dir, "items.xml")}, true)
	})

	t.Run("skill file stops", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		writeXMLFixture(t, filepath.Join(dir, "a.xml"), abortFile("", `<cond><player level="oops"/></cond>`))
		var buf bytes.Buffer
		if _, err := LoadSkillDefinitions(dir, zerolog.New(&buf)); err != nil {
			t.Fatal(err)
		}
		lines := logLines(t, &buf)
		if len(lines) != 1 {
			t.Fatalf("log lines = %v, want one", lines)
		}
		wantLine(t, lines[0], "data/xml: malformed skill definition stops its file; it and every later skill in the file are not loaded",
			map[string]any{"file": filepath.Join(dir, "a.xml"), "skills_not_loaded": float64(2)}, true)
	})

	t.Run("skill level dropped", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		writeXMLFixture(t, filepath.Join(dir, "a.xml"), `<list><skill id="1" name="x" levels="3">`+abortSets+
			`<table name="#a"> 1 x 3 </table><set name="mpConsume" val="#a"/></skill></list>`)
		var buf bytes.Buffer
		if _, err := LoadSkillDefinitions(dir, zerolog.New(&buf)); err != nil {
			t.Fatal(err)
		}
		lines := logLines(t, &buf)
		if len(lines) != 1 {
			t.Fatalf("log lines = %v, want one", lines)
		}
		wantLine(t, lines[0], "data/xml: malformed skill level; it and every later level of its route are not loaded",
			map[string]any{"file": filepath.Join(dir, "a.xml"), "skill": float64(1), "level": float64(2), "levels_not_loaded": float64(2)}, true)
	})

	t.Run("skill table value unresolved", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		writeXMLFixture(t, filepath.Join(dir, "a.xml"), `<list><skill id="1" name="x" levels="1">`+abortSets+`<set name="attribute" val="#nope"/></skill></list>`)
		var buf bytes.Buffer
		if _, err := LoadSkillDefinitions(dir, zerolog.New(&buf)); err != nil {
			t.Fatal(err)
		}
		lines := logLines(t, &buf)
		if len(lines) != 1 {
			t.Fatalf("log lines = %v, want one", lines)
		}
		wantLine(t, lines[0], "data/xml: skill table value unresolved, using empty string",
			map[string]any{"file": filepath.Join(dir, "a.xml"), "skill": float64(1)}, true)
	})
}
