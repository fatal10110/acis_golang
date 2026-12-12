package xml

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// The loaders of the player, skill tree, restart and heal SPS tables.
var playerProblemLoaders = []struct {
	name    string
	shipped string // under data/xml of the datapack
	// file names the fixture of a directory loader; empty for a file loader.
	file string
	load func(path string, opts ...Option) error
}{
	{name: "class templates", shipped: "classes", file: "fixture.xml", load: func(path string, opts ...Option) error {
		_, err := LoadPlayerTemplates(path, opts...)
		return err
	}},
	{name: "player levels", shipped: "playerLevels.xml", load: func(path string, opts ...Option) error {
		_, err := LoadPlayerLevels(path, opts...)
		return err
	}},
	{name: "skill trees", shipped: "skillstrees", file: "fixture.xml", load: func(path string, opts ...Option) error {
		_, err := LoadSkillTrees(path, opts...)
		return err
	}},
	{name: "restart points", shipped: "restartPointAreas.xml", load: func(path string, opts ...Option) error {
		_, err := LoadRestartPoints(path, opts...)
		return err
	}},
	{name: "heal SPS", shipped: "healSps.xml", load: func(path string, opts ...Option) error {
		_, err := LoadHealSps(path, opts...)
		return err
	}},
}

func TestShippedPlayerFilesHaveNoUnknownNames(t *testing.T) {
	t.Parallel()
	for _, l := range playerProblemLoaders {
		t.Run(l.name, func(t *testing.T) {
			t.Parallel()
			path := datapackPath(t, filepath.Join("data", "xml", l.shipped))
			if err := l.load(path, OnProblem(func(p Problem) { t.Error(p) })); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestPlayerLoadersReportUnknownNames(t *testing.T) {
	t.Parallel()
	attr := func(line int, element, name string) Problem {
		return Problem{Kind: UnknownAttribute, Line: line, Element: element, Attr: name}
	}
	element := func(line int, path string) Problem {
		return Problem{Kind: UnknownElement, Line: line, Element: path}
	}
	cases := map[string]struct {
		doc  string
		want []Problem
	}{
		"class templates": {
			doc: `<list><class>
<set id="0" baseLvl="1" fists="1" pAtk="1" pDef="1" mAtk="1" mDef="1" radius="1" radiusFemale="1" height="1" heightFemale="1" safeFallHeight="1;2" hpTable="1" mpTable="1" cpTable="1" hpRegenTable="1" mpRegenTable="1" cpRegenTable="1" weight="1"/>
<items><item id="1" count="1" enchant="1"/></items>
<skills><skill id="1" lvl="1" minLvl="1" cost="0" sp="1"/><autoSkill/></skills>
<npcs/>
</class></list>`,
			want: []Problem{
				attr(2, "list/class/set", "weight"),
				attr(3, "list/class/items/item", "enchant"),
				attr(4, "list/class/skills/skill", "sp"),
				element(4, "list/class/skills/autoSkill"),
				element(5, "list/class/npcs"),
			},
		},
		"player levels": {
			doc: `<list>
<playerLevel level="1" requiredExpToLevelUp="0" bonus="1"/>
<level/>
</list>`,
			want: []Problem{attr(2, "list/playerLevel", "bonus"), element(3, "list/level")},
		},
		"skill trees": {
			doc: `<list>
<clanSkill id="1" lvl="1" minLvl="1" cost="1" itemId="1" name="a"/>
<pledgeSkill/>
</list>`,
			want: []Problem{attr(2, "list/clanSkill", "name"), element(3, "list/pledgeSkill")},
		},
		"restart points": {
			doc: `<list>
<area minZ="0" maxZ="1" name="a"><node x="1" y="2" z="3"/><node x="5" y="2"/><node x="5" y="5"/></area>
<point><set name="name" val="p"/><set name="bbs" val="1"/><set name="locName" val="1"/><loc/></point>
</list>`,
			want: []Problem{
				attr(2, "list/area", "name"),
				attr(2, "list/area/node", "z"),
				element(3, "list/point/loc"),
			},
		},
		"heal SPS": {
			doc: `<list>
<healSps magicLevel="1" correction="1" neededMatk="1" bonus="1"/>
<heal/>
</list>`,
			want: []Problem{attr(2, "list/healSps", "bonus"), element(3, "list/heal")},
		},
	}
	for _, l := range playerProblemLoaders {
		tc, ok := cases[l.name]
		if !ok {
			t.Fatalf("%s: no case", l.name)
		}
		t.Run(l.name, func(t *testing.T) {
			t.Parallel()
			path := filepath.Join(t.TempDir(), "fixture.xml")
			writeXMLFixture(t, path, tc.doc)
			target := path
			if l.file != "" {
				target = filepath.Dir(path)
			}
			var got []Problem
			if err := l.load(target, OnProblem(func(p Problem) {
				if p.File != path {
					t.Errorf("problem names %q, want %q", p.File, path)
				}
				p.File = ""
				got = append(got, p)
			})); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("problems = %v, want %v", got, tc.want)
			}
		})
	}
}

// A class file that cannot be parsed is left out of the table, and a caller
// that asks hears which.
func TestLoadPlayerTemplatesReportsSkippedFile(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	broken := filepath.Join(dir, "broken.xml")
	writeXMLFixture(t, broken, "<list>")
	if err := os.Mkdir(filepath.Join(dir, "nested"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeXMLFixture(t, filepath.Join(dir, "nested", "good.xml"), playerTemplateFixture(0, completePlayerTemplateFields))

	var got []Problem
	table, err := LoadPlayerTemplates(dir, OnProblem(func(p Problem) { got = append(got, p) }), WithoutUnknownNames())
	if err != nil {
		t.Fatal(err)
	}
	if table.Count() != 1 {
		t.Errorf("Count() = %d, want 1", table.Count())
	}
	if len(got) != 1 || got[0].Kind != RejectedRow || got[0].File != broken || got[0].Err == nil {
		t.Errorf("problems = %v, want the broken file rejected", got)
	}
}
