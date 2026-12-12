package xml

import (
	"path/filepath"
	"slices"
	"testing"
)

// The shipped item and skill files use only names the loaders know.
func TestShippedTemplateFilesHaveNoUnknownNames(t *testing.T) {
	t.Parallel()
	loaders := map[string]func(dir string, opts ...Option) error{
		"items": func(dir string, opts ...Option) error {
			_, err := LoadItemTemplates(dir, opts...)
			return err
		},
		"skills": func(dir string, opts ...Option) error {
			_, err := LoadSkillDefinitions(dir, opts...)
			return err
		},
	}
	for name, load := range loaders {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := datapackPath(t, filepath.Join("data", "xml", name))
			if err := load(dir, OnProblem(func(p Problem) { t.Error(p) })); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// Item and skill files match tags ignoring case and attribute names exactly,
// keep a condition tree whole, and report every other name they do not read,
// with its line.
func TestOnProblemReportsUnknownTemplateNames(t *testing.T) {
	t.Parallel()
	attr := func(line int, element, name string) Problem {
		return Problem{Kind: UnknownAttribute, Line: line, Element: element, Attr: name}
	}
	element := func(line int, path string) Problem {
		return Problem{Kind: UnknownElement, Line: line, Element: path}
	}
	items := func(dir string, opts ...Option) error {
		_, err := LoadItemTemplates(dir, opts...)
		return err
	}
	skills := func(dir string, opts ...Option) error {
		_, err := LoadSkillDefinitions(dir, opts...)
		return err
	}
	cases := map[string]struct {
		load func(dir string, opts ...Option) error
		doc  string
		want []Problem
	}{
		"item": {
			load: items,
			doc: `<LIST>
<Item id="1" type="EtcItem" name="a" icon="x">
<TABLE name="#v" kind="x">1</TABLE>
<SET name="weight" Val="1" val="1"/>
<enchant1 name="power" val="1"/>
<FOR when="x">
<ADD stat="pAtk" val="1" order="8"><Player level="1" whatever="x"><junk/></Player></ADD>
<multiply stat="pAtk" val="2"/>
<Effect name="Buff" val="0" self="1" special="1" power="3"><cond msg="m"><bogus/></cond><Mul stat="pAtk" val="1"/><what/></Effect>
</FOR>
<Cond msgId="1" addName="1" MsgId="2"><and><junk x="1"/></and></Cond>
</Item>
<items/>
</LIST>`,
			want: []Problem{
				attr(2, "LIST/Item", "icon"),
				attr(3, "LIST/Item/TABLE", "kind"),
				attr(4, "LIST/Item/SET", "Val"),
				element(5, "LIST/Item/enchant1"),
				attr(6, "LIST/Item/FOR", "when"),
				attr(7, "LIST/Item/FOR/ADD", "order"),
				element(8, "LIST/Item/FOR/multiply"),
				attr(9, "LIST/Item/FOR/Effect", "power"),
				element(9, "LIST/Item/FOR/Effect/what"),
				attr(11, "LIST/Item/Cond", "MsgId"),
				element(13, "LIST/items"),
			},
		},
		"skills": {
			load: skills,
			doc: `<list>
<skill id="1" name="a" levels="1" Levels="1" enchantGroup1="x">
<Table name="#v">1</Table>
<set name="power" val="#v"/>
<Enchant1 name="power" val="1" ench="1"/>
<enchant2 name="power" val="1"/>
<Cond msg="m" msgId="1"><not><junk/></not></Cond>
<Enchant1Cond msg="m" msgId="1" addName="1"><and/></Enchant1Cond>
<ENCHANT2COND msg="m"><and/></ENCHANT2COND>
<Enchant1For><SubDiv stat="pDef" val="1"/></Enchant1For>
<enchant2for><basemul stat="pDef" val="1"/><effect name="Buff" val="0" abnormalLvl="1" abnormalTime="1" abnormalType="x" activationMinDamage="1" Count="1"/></enchant2for>
<enchant3/>
</skill>
<item/>
</list>`,
			want: []Problem{
				attr(2, "list/skill", "Levels"),
				attr(2, "list/skill", "enchantGroup1"),
				attr(5, "list/skill/Enchant1", "ench"),
				attr(8, "list/skill/Enchant1Cond", "msgId"),
				attr(8, "list/skill/Enchant1Cond", "addName"),
				attr(11, "list/skill/enchant2for/effect", "Count"),
				element(12, "list/skill/enchant3"),
				element(14, "list/item"),
			},
		},
		"single skill root": {
			load: skills,
			doc: `<Skill id="1" name="a" levels="1" extra="1">
<sets/>
</Skill>`,
			want: []Problem{
				attr(1, "Skill", "extra"),
				element(2, "Skill/sets"),
			},
		},
		"skill root of another name": {
			load: skills,
			doc:  `<skills><skill id="1" name="a" levels="1"/></skills>`,
			want: []Problem{element(1, "skills")},
		},
		"item root of another name": {
			load: items,
			doc:  `<item id="1" type="EtcItem" name="a"/>`,
			want: []Problem{element(1, "item")},
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			path := filepath.Join(t.TempDir(), "names.xml")
			writeXMLFixture(t, path, c.doc)
			var got []Problem
			err := c.load(filepath.Dir(path), OnProblem(func(p Problem) {
				if p.Kind == UnknownElement || p.Kind == UnknownAttribute {
					got = append(got, p)
				}
			}))
			if err != nil {
				t.Fatal(err)
			}
			for i := range c.want {
				c.want[i].File = path
			}
			if !slices.Equal(got, c.want) {
				t.Errorf("problems:\n got %v\nwant %v", got, c.want)
			}
		})
	}
}
