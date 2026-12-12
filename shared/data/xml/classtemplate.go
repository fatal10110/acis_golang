package xml

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"sort"

	"github.com/fatal10110/acis_golang/shared/data/xmlread"
	"github.com/fatal10110/acis_golang/shared/model/actor/player"
	"github.com/fatal10110/acis_golang/shared/model/location"
)

// classFile is the root <list> element of one class template XML file.
type classFile struct {
	Classes []classElement `xml:"class"`
}

// classElement is one <class> element. A shipped file spreads a
// profession's attributes across several <set> children purely for
// readability; buildTemplate merges them before reading the template.
type classElement struct {
	Sets   []xmlread.Element  `xml:"set"`
	Items  []xmlread.Element  `xml:"items>item"`
	Skills []xmlread.Element  `xml:"skills>skill"`
	Spawns []xmlread.Location `xml:"spawns>spawn"`
}

// classShape is what LoadPlayerTemplates reads: the <set> attributes are the
// ones buildTemplate asks for by name.
var classShape = shape{children: map[string]shape{
	"class": {children: map[string]shape{
		"set": {attrs: []string{
			"id", "baseLvl", "fists", "str", "con", "dex", "int", "wit", "men",
			"pAtk", "pDef", "mAtk", "mDef", "runSpd", "walkSpd", "swimSpd",
			"radius", "height", "radiusFemale", "heightFemale",
			"hpTable", "mpTable", "cpTable", "hpRegenTable", "mpRegenTable", "cpRegenTable",
			"safeFallHeight",
		}},
		"items": {children: map[string]shape{"item": {attrs: []string{"id", "count", "isEquipped"}}}},
		// skillName only labels some shipped rows; no table takes it.
		"skills": {children: map[string]shape{"skill": {attrs: []string{"id", "lvl", "minLvl", "cost", "skillName"}}}},
		"spawns": {children: map[string]shape{"spawn": {attrs: []string{"x", "y", "z"}}}},
	}},
}}

// LoadPlayerTemplates parses class template files below dir and returns a
// lookup table keyed by class id, with each template's skills extended across
// its profession line's ancestors. Files that can't be read or parsed are
// skipped and reported as a RejectedRow; duplicate ids replace earlier
// templates. A class with a missing or mangled required attribute fails the
// whole load.
func LoadPlayerTemplates(dir string, opts ...Option) (*player.TemplateTable, error) {
	docs, err := loadClassDocuments(dir, newOptions(opts))
	if err != nil {
		return nil, err
	}

	templates := make(map[int]*player.Template)
	for _, doc := range docs {
		if err := loadClassFile(doc.Path, doc.Data, templates); err != nil {
			return nil, err
		}
	}

	table, err := player.NewTemplateTable(templates)
	if err != nil {
		return nil, fmt.Errorf("xml: class templates in %s: %w", dir, err)
	}
	return table, nil
}

// loadClassDocuments loads the class template directory recursively and
// tolerates bad files: malformed files are ignored while well-formed
// siblings still contribute.
func loadClassDocuments(dir string, o options) ([]xmlread.Document[classFile], error) {
	var docs []xmlread.Document[classFile]
	if err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		var doc classFile
		if err := o.read(path, &doc, classShape); err != nil {
			o.problem(Problem{Kind: RejectedRow, File: path, Element: "list", Err: err})
			return nil
		}
		docs = append(docs, xmlread.Document[classFile]{Path: path, Data: doc})
		return nil
	}); err != nil {
		return nil, fmt.Errorf("xml: walk class templates in %s: %w", dir, err)
	}
	sort.Slice(docs, func(i, j int) bool { return docs[i].Path < docs[j].Path })
	return docs, nil
}

// loadClassFile parses one class template file and adds its templates to
// templates, keyed by class id.
func loadClassFile(path string, doc classFile, templates map[int]*player.Template) error {
	for _, c := range doc.Classes {
		tmpl, err := buildTemplate(c)
		if err != nil {
			return fmt.Errorf("xml: %s: %w", path, err)
		}
		templates[tmpl.ID] = tmpl
	}
	return nil
}

// buildTemplate reads one parsed <class> element: the merged <set>
// attributes, later ones winning, plus the items/skills/spawns lists.
func buildTemplate(c classElement) (*player.Template, error) {
	vals := make(map[string]string, 32)
	for _, s := range c.Sets {
		for _, a := range s.Attrs {
			vals[a.Name.Local] = a.Value
		}
	}
	a := xmlread.NewValues(vals, "player template")
	id := a.Int("id")
	if err := a.Err(); err != nil {
		return nil, err
	}
	a.Prefix = fmt.Sprintf("player template %d", id)

	t := &player.Template{
		ID:          id,
		BaseLevel:   a.Int("baseLvl"),
		FistsItemID: a.Int("fists"),

		STR: a.IntDefault("str", 40),
		CON: a.IntDefault("con", 21),
		DEX: a.IntDefault("dex", 30),
		INT: a.IntDefault("int", 20),
		WIT: a.IntDefault("wit", 43),
		MEN: a.IntDefault("men", 20),

		PAtk:      a.Float64("pAtk"),
		PDef:      a.Float64("pDef"),
		MAtk:      a.Float64("mAtk"),
		MDef:      a.Float64("mDef"),
		RunSpeed:  a.Float64Default("runSpd", 1),
		WalkSpeed: a.Float64Default("walkSpd", 0),

		SwimSpeed: a.IntDefault("swimSpd", 1),

		CollisionRadius:       a.Float64("radius"),
		CollisionHeight:       a.Float64("height"),
		CollisionRadiusFemale: a.Float64("radiusFemale"),
		CollisionHeightFemale: a.Float64("heightFemale"),

		HPTable:      a.Float64Array("hpTable"),
		MPTable:      a.Float64Array("mpTable"),
		CPTable:      a.Float64Array("cpTable"),
		HPRegenTable: a.Float64Array("hpRegenTable"),
		MPRegenTable: a.Float64Array("mpRegenTable"),
		CPRegenTable: a.Float64Array("cpRegenTable"),
	}
	safeFall := a.IntArray("safeFallHeight")
	if len(safeFall) == 2 {
		t.SafeFallHeightFemale, t.SafeFallHeightMale = safeFall[0], safeFall[1]
	} else {
		a.Fail(fmt.Errorf("attribute %q: want 2 values, got %d", "safeFallHeight", len(safeFall)))
	}
	if err := a.Err(); err != nil {
		return nil, err
	}

	if len(c.Items) > 0 {
		t.Items = make([]player.StarterItem, 0, len(c.Items))
		for _, node := range c.Items {
			item, err := buildStarterItem(xmlread.NewValues(xmlread.Fold(node.Attrs), "player starter item"))
			if err != nil {
				return nil, fmt.Errorf("starter item: %w", err)
			}
			t.Items = append(t.Items, item)
		}
	}

	if len(c.Skills) > 0 {
		t.Skills = make([]player.SkillGrant, 0, len(c.Skills))
		for _, node := range c.Skills {
			skill, err := buildSkillGrant(xmlread.NewValues(xmlread.Fold(node.Attrs), "player skill grant"))
			if err != nil {
				return nil, fmt.Errorf("skill grant: %w", err)
			}
			t.Skills = append(t.Skills, skill)
		}
	}

	if len(c.Spawns) > 0 {
		t.Spawns = make([]location.Location, 0, len(c.Spawns))
		for _, node := range c.Spawns {
			spawn, err := node.Loc()
			if err != nil {
				return nil, fmt.Errorf("spawn point: %w", err)
			}
			t.Spawns = append(t.Spawns, spawn)
		}
	}
	return t, nil
}

// buildStarterItem reads a starter item: id and count are required, and
// isEquipped defaults to true.
func buildStarterItem(a *xmlread.Values) (player.StarterItem, error) {
	item := player.StarterItem{
		ItemID:   a.Int("id"),
		Count:    a.Int("count"),
		Equipped: a.BoolDefault("isEquipped", true),
	}
	if err := a.Err(); err != nil {
		return player.StarterItem{}, err
	}
	return item, nil
}

// buildSkillGrant reads a learnable skill grant; id, lvl, minLvl and cost
// are all required.
func buildSkillGrant(a *xmlread.Values) (player.SkillGrant, error) {
	grant := player.SkillGrant{
		SkillID:  a.Int("id"),
		Level:    a.Int("lvl"),
		MinLevel: a.Int("minLvl"),
		Cost:     a.Int("cost"),
	}
	if err := a.Err(); err != nil {
		return player.SkillGrant{}, err
	}
	return grant, nil
}
