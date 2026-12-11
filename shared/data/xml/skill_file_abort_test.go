package xml

import (
	"path/filepath"
	"testing"

	"github.com/fatal10110/acis_golang/shared/model/skill"
)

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

// TestSkillFileStopDoesNotReachOtherFiles checks that a file stopped at a
// malformed skill leaves the other files loading.
func TestSkillFileStopDoesNotReachOtherFiles(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeXMLFixture(t, filepath.Join(dir, "a.xml"), abortFile("", `<cond><player level="oops"/></cond>`))
	writeXMLFixture(t, filepath.Join(dir, "b.xml"), `<list><skill id="4" name="d" levels="1">`+abortSets+`</skill></list>`)

	table, err := LoadSkillDefinitions(dir)
	if err != nil {
		t.Fatalf("LoadSkillDefinitions: %v", err)
	}
	for id, want := range map[skill.ID]bool{1: true, 2: false, 3: false, 4: true} {
		if _, ok := table.Get(id, 1); ok != want {
			t.Fatalf("skill %d loaded = %v, want %v", id, ok, want)
		}
	}
}

// TestDroppedLevelShiftsLaterTemplates checks that templates attach by
// position among the built levels, as DocumentSkill.parseSkill indexes
// currentSkills (DocumentSkill.java:205-320). Level 2's unknown skillType
// drops it, so the built levels are 1, 101, 141, 142, and the enchant1 route's
// template, read for position 2, lands on level 141.
func TestDroppedLevelShiftsLaterTemplates(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeXMLFixture(t, filepath.Join(dir, "fixture.xml"), `<list>
		<skill id="7" name="x" levels="2" enchantLevels1="1" enchantLevels2="2">
		<table name="#type"> PDAM BOGUS </table>
		<set name="target" val="ONE"/><set name="skillType" val="#type"/><set name="operateType" val="ACTIVE"/>
		<enchant1 name="skillType" val="PDAM"/>
		<enchant2 name="skillType" val="PDAM"/>
		<enchant1for><add stat="pAtk" val="7"/></enchant1for>
	</skill></list>`)

	table, err := LoadSkillDefinitions(dir)
	if err != nil {
		t.Fatalf("LoadSkillDefinitions: %v", err)
	}
	if _, ok := table.Get(7, 2); ok {
		t.Fatal("level 2 loaded; its skillType is unknown")
	}
	for _, level := range []int{1, 101, 141, 142} {
		def, ok := table.Get(7, level)
		if !ok {
			t.Fatalf("level %d not loaded", level)
		}
		wantFuncs := 0
		if level == 141 {
			wantFuncs = 1
		}
		if len(def.Funcs) != wantFuncs {
			t.Fatalf("level %d funcs = %+v, want %d", level, def.Funcs, wantFuncs)
		}
	}
}

// TestUnknownSkillTypeDropsItsRoute covers #3270: a level's skillType must
// name a SkillType exactly (StatSet.getEnum -> Enum.valueOf in
// DocumentSkill.makeSkills), on every route. The failing level drops with the
// later levels of its route; other routes load.
func TestUnknownSkillTypeDropsItsRoute(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		body    string
		dropped []int
		loaded  []int
	}{
		{name: "regular", body: `<table name="#type"> PDAM pdam PDAM </table><set name="skillType" val="#type"/>`, dropped: []int{2, 3}, loaded: []int{1, 101, 102, 141}},
		{name: "enchant1", body: `<enchant1 name="skillType" val="BOGUS"/>`, dropped: []int{101, 102}, loaded: []int{1, 2, 3, 141}},
		{name: "enchant2", body: `<enchant2 name="skillType" val="Pdam"/>`, dropped: []int{141}, loaded: []int{1, 2, 3, 101, 102}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			writeXMLFixture(t, filepath.Join(dir, "fixture.xml"), `<list><skill id="8" name="x" levels="3" enchantLevels1="2" enchantLevels2="1">`+
				abortSets+c.body+`</skill></list>`)
			table, err := LoadSkillDefinitions(dir)
			if err != nil {
				t.Fatalf("LoadSkillDefinitions: %v", err)
			}
			for _, level := range c.dropped {
				if _, ok := table.Get(8, level); ok {
					t.Fatalf("level %d loaded, want dropped", level)
				}
			}
			for _, level := range c.loaded {
				if def, ok := table.Get(8, level); !ok || def.SkillType != "PDAM" {
					t.Fatalf("level %d = %v (skillType %q), want loaded as PDAM", level, ok, def.SkillType)
				}
			}
		})
	}
}

// TestSkillFuncTagsMatchIgnoringCase covers #3271: DocumentBase.parseTemplate
// (DocumentBase.java:145-174) matches every func tag with equalsIgnoreCase,
// under a skill's <for> and inside its <effect>.
func TestSkillFuncTagsMatchIgnoringCase(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeXMLFixture(t, filepath.Join(dir, "fixture.xml"), skillFixture(`<for>`+
		`<Add stat="pAtk" val="1"/><SubDiv stat="pDef" val="2"/><BaseMUL stat="mAtk" val="3"/>`+
		`<effect name="Buff" val="0"><aDD stat="runSpd" val="4"/><EnChAnT stat="mDef" val="5"/></effect>`+
		`</for>`))

	table, err := LoadSkillDefinitions(dir)
	if err != nil {
		t.Fatalf("LoadSkillDefinitions: %v", err)
	}
	def, ok := table.Get(1, 1)
	if !ok {
		t.Fatal("skill 1 not loaded")
	}
	want := []skill.FuncTemplate{
		{Op: skill.FuncAdd, Stat: "pAtk", Value: 1},
		{Op: skill.FuncSubDiv, Stat: "pDef", Value: 2},
		{Op: skill.FuncBaseMul, Stat: "mAtk", Value: 3},
	}
	if len(def.Funcs) != len(want) {
		t.Fatalf("funcs = %+v, want %+v", def.Funcs, want)
	}
	for i, fn := range def.Funcs {
		if fn.Op != want[i].Op || fn.Stat != want[i].Stat || fn.Value != want[i].Value {
			t.Fatalf("func %d = %+v, want %+v", i, fn, want[i])
		}
	}
	if len(def.Effects) != 1 {
		t.Fatalf("effects = %+v, want one", def.Effects)
	}
	effFuncs := def.Effects[0].Funcs
	if len(effFuncs) != 2 || effFuncs[0].Op != skill.FuncAdd || effFuncs[0].Stat != "runSpd" ||
		effFuncs[1].Op != skill.FuncEnchant || effFuncs[1].Stat != "mDef" {
		t.Fatalf("effect funcs = %+v, want add runSpd then enchant mDef", effFuncs)
	}
}
