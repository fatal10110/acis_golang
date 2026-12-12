package xml

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/fatal10110/acis_golang/shared/model/item"
	"github.com/fatal10110/acis_golang/shared/model/skill"
)

// problemLoaders is every loader of this package. each load reads the file or
// directory at path.
var problemLoaders = []struct {
	name    string
	shipped string // under data/xml of the datapack
	dir     bool   // the loader takes a directory of files
	load    func(path string, opts ...Option) error
	// file names the fixture of a directory loader that decides by the name
	// what a file holds; empty otherwise.
	file string
}{
	{name: "recipes", shipped: "recipes.xml", load: func(path string, opts ...Option) error {
		_, err := LoadRecipes(path, opts...)
		return err
	}},
	{name: "buy lists", shipped: "buyLists.xml", load: func(path string, opts ...Option) error {
		_, err := LoadBuyLists(path, nil, opts...)
		return err
	}},
	{name: "hennas", shipped: "hennas.xml", load: func(path string, opts ...Option) error {
		_, err := LoadHennas(path, opts...)
		return err
	}},
	{name: "multisell lists", shipped: "multisell", dir: true, load: func(path string, opts ...Option) error {
		_, err := LoadMultiSellLists(path, nil, opts...)
		return err
	}},
	{name: "teleports", shipped: "teleports.xml", load: func(path string, opts ...Option) error {
		_, err := LoadTeleports(path, opts...)
		return err
	}},
	{name: "instant teleports", shipped: "instantTeleports.xml", load: func(path string, opts ...Option) error {
		_, err := LoadInstantTeleports(path, opts...)
		return err
	}},
	{name: "armor sets", shipped: "armorSets.xml", load: func(path string, opts ...Option) error {
		_, err := LoadArmorSets(path, opts...)
		return err
	}},
	{name: "spawnlist", shipped: "spawnlist", dir: true, load: func(path string, opts ...Option) error {
		_, err := LoadSpawnlist(path, 1, opts...)
		return err
	}},
	{name: "doors", shipped: "doors.xml", load: func(path string, opts ...Option) error {
		_, err := LoadDoors(path, opts...)
		return err
	}},
	{name: "zones", shipped: "zones", dir: true, file: "PeaceZone.xml", load: func(path string, opts ...Option) error {
		_, err := LoadZones(path, opts...)
		return err
	}},
	{name: "npc templates", shipped: "npcs", dir: true, load: func(path string, opts ...Option) error {
		// Empty item and skill tables reject every drop and skill, which says
		// nothing about names: TestShippedNPCTemplatesLoseNoRow loads the
		// shipped tables.
		_, err := LoadNPCTemplates(path, item.NewTable(nil), skill.NewTable(nil), append(opts, ignoreRejectedRows)...)
		return err
	}},
}

// ignoreRejectedRows keeps RejectedRow problems from the report OnProblem was
// given before it.
func ignoreRejectedRows(o *options) {
	report := o.report
	if report == nil {
		return
	}
	o.report = func(p Problem) {
		if p.Kind != RejectedRow {
			report(p)
		}
	}
}

// Every name the shipped files use is one the loaders know, so a consumer may
// refuse to start on any problem.
func TestShippedFilesHaveNoUnknownNames(t *testing.T) {
	t.Parallel()
	for _, l := range problemLoaders {
		t.Run(l.name, func(t *testing.T) {
			t.Parallel()
			path := datapackPath(t, filepath.Join("data", "xml", l.shipped))
			err := l.load(path, OnProblem(func(p Problem) { t.Error(p) }))
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}

// Each loader reports, with its line, every element and attribute it does not
// read, looks no further into an unknown element, and loads the same file
// without a word when nobody asks.
func TestOnProblemReportsUnknownNames(t *testing.T) {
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
		"recipes": {
			doc: `<list version="2">
<recipe id="1" material="1-1" product="2-1" itemId="3" level="1" mpConsume="1" successRate="100" isDwarven="true" alias="a" xpReward="5"><bonus kind="x"/></recipe>
<set/>
</list>`,
			want: []Problem{
				attr(1, "list", "version"),
				attr(2, "list/recipe", "xpReward"),
				element(2, "list/recipe/bonus"),
				element(3, "list/set"),
			},
		},
		"buy lists": {
			doc: `<list>
<buyList id="1" npcId="2" currency="57">
<product id="3" tax="1"/>
<produce id="4"/>
</buyList>
</list>`,
			want: []Problem{
				attr(2, "list/buyList", "currency"),
				attr(3, "list/buyList/product", "tax"),
				element(4, "list/buyList/produce"),
			},
		},
		"armor sets": {
			doc: `<list>
<armorset name="x" chest="1" legs="0" head="0" gloves="0" feet="0" skillId="1" shield="0" shieldSkillId="0" enchant6Skill="0" mwork="1"/>
<set/>
</list>`,
			want: []Problem{attr(2, "list/armorset", "mwork"), element(3, "list/set")},
		},
		"spawnlist": {
			doc: `<list>
<territory name="a" minZ="0" maxZ="1" shape="x"><node x="0" y="0" z="0"/><node x="1" y="0"/><node x="1" y="1"/></territory>
<npcmaker name="maker" territory="a" maximumNpcs="1" flags="x">
<npc id="1" total="1" chase="2"><privates><private id="2" weight="1" respawn="1sec" count="1"/></privates><ai type="x"/></npc>
<zone/>
</npcmaker>
</list>`,
			want: []Problem{
				attr(2, "list/territory", "shape"),
				attr(2, "list/territory/node", "z"),
				attr(3, "list/npcmaker", "flags"),
				attr(4, "list/npcmaker/npc", "chase"),
				attr(4, "list/npcmaker/npc/privates/private", "count"),
				attr(4, "list/npcmaker/npc/ai", "type"),
				element(5, "list/npcmaker/zone"),
			},
		},
		"hennas": {
			doc: `<list>
<henna symbolId="1" dyeId="2" classes="3" LUC="1"/>
</list>`,
			want: []Problem{attr(2, "list/henna", "LUC")},
		},
		"multisell lists": {
			doc: `<list applyTaxes="true" keepAll="true">
<npcs><npc race="1">5</npc><group/></npcs>
<item id="1">
<ingredient id="57" count="1" enchantLevel="4"/>
<production id="57" count="1" chance="2"/>
</item>
</list>`,
			want: []Problem{
				attr(1, "list", "keepAll"),
				attr(2, "list/npcs/npc", "race"),
				element(2, "list/npcs/group"),
				attr(3, "list/item", "id"),
				attr(4, "list/item/ingredient", "enchantLevel"),
				attr(5, "list/item/production", "chance"),
			},
		},
		"teleports": {
			doc: `<list>
<telPosList npcId="1" name="x">
<loc desc="a" priceId="57" priceCount="1" x="1" y="2" z="3" level="40"/>
</telPosList>
</list>`,
			want: []Problem{
				attr(2, "list/telPosList", "name"),
				attr(3, "list/telPosList/loc", "level"),
			},
		},
		"instant teleports": {
			doc: `<list xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xsi:noNamespaceSchemaLocation="a.xsd">
<telPosList npcId="1">
<loc x="1" y="2" z="3" desc="a"/>
</telPosList>
</list>`,
			want: []Problem{attr(3, "list/telPosList/loc", "desc")},
		},
		// A zone's name, and a spawn under a type without spawns, are known
		// and left alone.
		"zones": {
			doc: `<list>
<zone name="square" shape="Cuboid" minZ="0" maxZ="10" colour="red">
<node x="0" y="0" z="1"/><node x="5" y="5"/><spawn type="NORMAL" x="1" y="1" z="1"/><stat name="a" val="b" unit="c"/>
<bounds/>
</zone>
</list>`,
			want: []Problem{
				attr(2, "list/zone", "colour"),
				attr(3, "list/zone/node", "z"),
				attr(3, "list/zone/stat", "unit"),
				element(4, "list/zone/bounds"),
			},
		},
		"npc templates": {
			doc: `<list>
<npc id="1" name="x" flags="1">
<set name="type" val="Monster" note="a"/><set name="radius" val="1"/><set name="height" val="1"/><set name="pAtk" val="1"/><set name="mAtk" val="1"/><set name="pDef" val="1"/><set name="mDef" val="1"/><set name="baseDamageRange" val="0;0;1;1"/>
<drops><category type="DROP" rate="2"><drop itemid="57" min="1" max="1" chance="1" enchant="3"/></category></drops>
<skills><skill id="1" level="1" type="BUFF" chance="5"/><passive/></skills>
<spoils/>
</npc>
</list>`,
			want: []Problem{
				attr(2, "list/npc", "flags"),
				attr(3, "list/npc/set", "note"),
				attr(4, "list/npc/drops/category", "rate"),
				attr(4, "list/npc/drops/category/drop", "enchant"),
				attr(5, "list/npc/skills/skill", "chance"),
				element(5, "list/npc/skills/passive"),
				element(6, "list/npc/spoils"),
			},
		},
		"doors": {
			doc: `<list>
<door id="1" type="DOOR" level="1" name="d" fence="1">
<position x="1" y="2" z="3" w="4"/>
<coordinates><loc x="1" y="2" t="1"/><loc x="1" y="3"/><loc x="2" y="3"/></coordinates>
<stats hp="1" pDef="1" mDef="1" height="1" armor="2"/>
<gate/>
</door>
</list>`,
			want: []Problem{
				attr(2, "list/door", "fence"),
				attr(3, "list/door/position", "w"),
				attr(4, "list/door/coordinates/loc", "t"),
				attr(5, "list/door/stats", "armor"),
				element(6, "list/door/gate"),
			},
		},
	}
	for _, l := range problemLoaders {
		tc, ok := cases[l.name]
		if !ok {
			t.Fatalf("%s: no case", l.name)
		}
		t.Run(l.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			name := l.file
			if name == "" {
				name = "1.xml"
			}
			file := filepath.Join(dir, name)
			writeXMLFixture(t, file, tc.doc)
			path := file
			if l.dir {
				path = dir
			}

			var got []Problem
			if err := l.load(path, OnProblem(func(p Problem) { got = append(got, p) })); err != nil {
				t.Fatal(err)
			}
			want := slices.Clone(tc.want)
			for i := range want {
				want[i].File = file
			}
			if !slices.Equal(got, want) {
				t.Fatalf("problems = %v, want %v", got, want)
			}
			if err := l.load(path); err != nil {
				t.Fatalf("load without OnProblem: %v", err)
			}
		})
	}
}

func TestProblemString(t *testing.T) {
	t.Parallel()
	p := Problem{Kind: UnknownAttribute, File: "a.xml", Line: 3, Element: "list/henna", Attr: "LUC"}
	if got, want := p.String(), "a.xml:3: unknown attribute: list/henna LUC"; got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
}
