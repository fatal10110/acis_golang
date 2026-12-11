package xml

import (
	"errors"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/fatal10110/acis_golang/shared/geo/engine"
)

func collectProblems(into *[]Problem) Option {
	return OnProblem(func(p Problem) { *into = append(*into, p) })
}

// A door with a corner outside the world is left out of the table and
// reported with its id.
func TestLoadDoorsReportsOutOfWorldDoor(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "doors.xml")
	writeXMLFixture(t, path, `<list>
<door id="1" type="DOOR" level="1" name="in"><position x="1" y="2" z="3"/><coordinates><loc x="1" y="2"/><loc x="1" y="3"/><loc x="2" y="3"/></coordinates><stats hp="1" pDef="1" mDef="1" height="1"/></door>
<door id="2" type="DOOR" level="1" name="out"><position x="1" y="2" z="3"/><coordinates><loc x="`+strconv.Itoa(engine.WorldXMin-1)+`" y="2"/><loc x="1" y="3"/><loc x="2" y="3"/></coordinates><stats hp="1" pDef="1" mDef="1" height="1"/></door>
</list>`)

	var got []Problem
	table, err := LoadDoors(path, collectProblems(&got))
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := table.Get(2); ok || table.Len() != 1 {
		t.Fatalf("table holds %d doors, door 2 present = %v; want only door 1", table.Len(), ok)
	}
	if len(got) != 1 || got[0].Kind != RejectedRow || got[0].File != path {
		t.Fatalf("problems = %v, want one rejected row in %s", got, path)
	}
	var out *OutOfWorldDoorError
	if !errors.As(got[0].Err, &out) || out.ID != 2 {
		t.Fatalf("problem error = %v, want an OutOfWorldDoorError for door 2", got[0].Err)
	}
}

// An item that does not build is left out and reported; the items around it
// load.
func TestLoadItemTemplatesReportsRejectedItem(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeItemFile(t, dir, "items.xml", `
		<item id="1" type="EtcItem" name="ok"/>
		<item id="2" type="EtcItem"/>
		<item id="3" type="EtcItem" name="ok too"/>`)

	var got []Problem
	table, err := LoadItemTemplates(dir, collectProblems(&got))
	if err != nil {
		t.Fatal(err)
	}
	if table.Len() != 2 {
		t.Fatalf("table holds %d items, want 2", table.Len())
	}
	file := filepath.Join(dir, "items.xml")
	if len(got) != 1 || got[0].Kind != RejectedRow || got[0].File != file || got[0].Err == nil {
		t.Fatalf("problems = %v, want one rejected row with an error in %s", got, file)
	}
	if !strings.Contains(got[0].Err.Error(), `"name"`) {
		t.Fatalf("problem error = %v, want it to name the missing attribute", got[0].Err)
	}
}

// A skill that fails stops its file: it and the skills after it are reported
// together with how many were left out.
func TestLoadSkillDefinitionsReportsFileStop(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	file := filepath.Join(dir, "a.xml")
	writeXMLFixture(t, file, abortFile("", `<cond><player level="oops"/></cond>`))

	var got []Problem
	if _, err := LoadSkillDefinitions(dir, collectProblems(&got)); err != nil {
		t.Fatal(err)
	}
	var stop *SkillsNotLoadedError
	if len(got) != 1 || got[0].Kind != RejectedRow || got[0].File != file || !errors.As(got[0].Err, &stop) {
		t.Fatalf("problems = %v, want one rejected row with a SkillsNotLoadedError in %s", got, file)
	}
	if stop.NotLoaded != 2 || stop.Err == nil {
		t.Fatalf("SkillsNotLoadedError = %+v, want 2 skills left out and a cause", stop)
	}
	if !errors.Is(got[0].Err, stop.Err) {
		t.Fatalf("problem error %v does not unwrap to its cause", got[0].Err)
	}
}

// A level whose values do not build is reported with its skill, its level and
// how many levels of its route were left out.
func TestLoadSkillDefinitionsReportsDroppedLevel(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	file := filepath.Join(dir, "a.xml")
	writeXMLFixture(t, file, `<list><skill id="1" name="x" levels="3">`+abortSets+
		`<table name="#a"> 1 x 3 </table><set name="mpConsume" val="#a"/></skill></list>`)

	var got []Problem
	table, err := LoadSkillDefinitions(dir, collectProblems(&got))
	if err != nil {
		t.Fatal(err)
	}
	if table.Len() != 1 {
		t.Fatalf("table holds %d levels, want only level 1", table.Len())
	}
	var level *SkillLevelNotLoadedError
	if len(got) != 1 || got[0].Kind != RejectedRow || !errors.As(got[0].Err, &level) {
		t.Fatalf("problems = %v, want one rejected row with a SkillLevelNotLoadedError", got)
	}
	if level.Skill != 1 || level.Level != 2 || level.NotLoaded != 2 || level.Err == nil {
		t.Fatalf("SkillLevelNotLoadedError = %+v, want skill 1 level 2, 2 levels left out and a cause", level)
	}
}

// A table reference that names nothing reads as empty, is reported, and does
// not drop the skill.
func TestLoadSkillDefinitionsReportsUnresolvedValue(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	file := filepath.Join(dir, "a.xml")
	writeXMLFixture(t, file, `<list><skill id="1" name="x" levels="1">`+abortSets+`<set name="attribute" val="#nope"/></skill></list>`)

	var got []Problem
	table, err := LoadSkillDefinitions(dir, collectProblems(&got))
	if err != nil {
		t.Fatal(err)
	}
	if table.Len() != 1 {
		t.Fatalf("table holds %d levels, want 1", table.Len())
	}
	var unresolved *UnresolvedSkillValueError
	if len(got) != 1 || got[0].Kind != UnresolvedValue || got[0].File != file || !errors.As(got[0].Err, &unresolved) {
		t.Fatalf("problems = %v, want one unresolved value with an UnresolvedSkillValueError in %s", got, file)
	}
	if unresolved.Skill != 1 || unresolved.Err == nil {
		t.Fatalf("UnresolvedSkillValueError = %+v, want skill 1 and a cause", unresolved)
	}
}

// Loading without OnProblem reads the same tables.
func TestTemplateLoadersWithoutOnProblem(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeXMLFixture(t, filepath.Join(dir, "a.xml"), abortFile("", `<cond><player level="oops"/></cond>`))
	table, err := LoadSkillDefinitions(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := table.Get(1, 1); !ok {
		t.Fatal("skill 1 not loaded")
	}
}

func TestProblemKindStrings(t *testing.T) {
	t.Parallel()
	for kind, want := range map[ProblemKind]string{
		UnknownElement: "unknown element", UnknownAttribute: "unknown attribute",
		RejectedRow: "rejected row", UnresolvedValue: "unresolved value",
	} {
		if got := kind.String(); got != want {
			t.Errorf("ProblemKind(%d).String() = %q, want %q", int(kind), got, want)
		}
	}
}
