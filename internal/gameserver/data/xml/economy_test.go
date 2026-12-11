package xml

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/augmentation"
	sharedxml "github.com/fatal10110/acis_golang/shared/data/xml"
	"github.com/rs/zerolog"
)

func TestLoadEconomyData(t *testing.T) {
	t.Parallel()
	xmlDir := datapackPath(t, filepath.Join("data", "xml"))

	t.Run("buylists", func(t *testing.T) {
		// Every shipped product resolves to a loaded item template.
		items, err := LoadItemTemplates(filepath.Join(xmlDir, "items"), zerolog.Nop())
		if err != nil {
			t.Fatalf("LoadItemTemplates error: %v", err)
		}
		if _, err := sharedxml.LoadBuyLists(filepath.Join(xmlDir, "buyLists.xml"), items); err != nil {
			t.Fatalf("LoadBuyLists error: %v", err)
		}
	})

	t.Run("armor sets", func(t *testing.T) {
		table, err := LoadArmorSets(filepath.Join(xmlDir, "armorSets.xml"))
		if err != nil {
			t.Fatalf("LoadArmorSets error: %v", err)
		}
		if got, want := table.Len(), 51; got != want {
			t.Fatalf("Len() = %d, want %d", got, want)
		}
		set, ok := table.FindByChest(23)
		if !ok {
			t.Fatal("armor set chest 23 not loaded")
		}
		if set.Name != "Wooden Set" || set.Legs != 2386 || set.Head != 43 || set.SkillID != 3500 {
			t.Fatalf("armor set chest 23 = %+v", set)
		}
		if got := set.PieceIDs(); got != [5]int32{23, 2386, 43, 0, 0} {
			t.Fatalf("PieceIDs() = %+v", got)
		}
	})

	t.Run("fish", func(t *testing.T) {
		table, err := LoadFish(filepath.Join(xmlDir, "fish.xml"))
		if err != nil {
			t.Fatalf("LoadFish error: %v", err)
		}
		if got, want := table.Len(), 270; got != want {
			t.Fatalf("Len() = %d, want %d", got, want)
		}
		f, ok := table.Find(6411)
		if !ok {
			t.Fatal("fish 6411 not loaded")
		}
		if f.Level != 1 || f.HP != 100 || f.HPRegen != 4 || f.Type != 1 || f.Group != 1 || f.Guts != 500 || f.GutsCheckTime != 5000 || f.WaitTime != 20000 || f.CombatTime != 24000 {
			t.Fatalf("fish 6411 = %+v", f)
		}
	})

	t.Run("augmentations", func(t *testing.T) {
		table, err := LoadAugmentations(filepath.Join(xmlDir, "augmentation"))
		if err != nil {
			t.Fatalf("LoadAugmentations error: %v", err)
		}
		if got, want := table.SkillCount(), 1780; got != want {
			t.Fatalf("SkillCount() = %d, want %d", got, want)
		}
		if got, want := len(table.StatGroups), 4; got != want {
			t.Fatalf("len(StatGroups) = %d, want %d", got, want)
		}
		if got, want := table.StatCount(), 52; got != want {
			t.Fatalf("StatCount() = %d, want %d", got, want)
		}
		if got, want := bucketCount(table.Blue), 170; got != want {
			t.Fatalf("blue skill count = %d, want %d", got, want)
		}
		if got, want := bucketCount(table.Purple), 1070; got != want {
			t.Fatalf("purple skill count = %d, want %d", got, want)
		}
		if got, want := bucketCount(table.Red), 540; got != want {
			t.Fatalf("red skill count = %d, want %d", got, want)
		}
		skill, ok := table.FindSkill(14561)
		if !ok {
			t.Fatal("augmentation skill 14561 not loaded")
		}
		if skill.SkillID != 3203 || skill.SkillLevel != 1 || skill.Color != augmentation.Blue || skill.Level != 0 {
			t.Fatalf("augmentation skill 14561 = %+v", skill)
		}
		red, ok := table.FindSkill(16340)
		if !ok {
			t.Fatal("augmentation skill 16340 not loaded")
		}
		if red.SkillID != 3256 || red.SkillLevel != 3 || red.Color != augmentation.Red || red.Level != 9 {
			t.Fatalf("augmentation skill 16340 = %+v", red)
		}
		group := table.StatGroups[0]
		if group.Order != 0 || len(group.Stats) != 13 {
			t.Fatalf("first stat group = %+v", group)
		}
		stat := group.Stats[0]
		if stat.Name != "pDef" || len(stat.SoloValues) != 40 || len(stat.CombinedValues) != 40 || stat.SoloValues[0] != 15.4 || stat.CombinedValues[0] != 7.7 {
			t.Fatalf("first augmentation stat = %+v", stat)
		}
	})
}

func TestBuildAugmentationStatGroupTableRouting(t *testing.T) {
	t.Parallel()
	order := literal32(0)
	group, err := buildAugmentationStatGroup(augmentationSetElement{
		Order: &order,
		Stats: []augmentationStatElement{{
			Name: "pDef",
			Tables: []augmentationTableElement{
				{Name: "#SOLOVALUES", Text: "1.5"},
				{Name: "#otherValues", Text: "2.5"},
			},
		}},
	})
	if err != nil {
		t.Fatalf("buildAugmentationStatGroup() error: %v", err)
	}
	stat := group.Stats[0]
	if got, want := stat.SoloValues, []float32{1.5}; !slices.Equal(got, want) {
		t.Fatalf("solo values = %v, want %v", got, want)
	}
	if got, want := stat.CombinedValues, []float32{2.5}; !slices.Equal(got, want) {
		t.Fatalf("combined values = %v, want %v", got, want)
	}
}

func TestLoadEconomyDataErrors(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()

	cases := []struct {
		name    string
		file    string
		content string
		load    func(string) error
	}{
		{
			name:    "armor set missing chest",
			file:    "armorSets.xml",
			content: `<list><armorset name="x" legs="0" head="0" gloves="0" feet="0" skillId="1" shield="0" shieldSkillId="0" enchant6Skill="0"/></list>`,
			load: func(path string) error {
				_, err := LoadArmorSets(path)
				return err
			},
		},
		{
			name:    "fish missing hp",
			file:    "fish.xml",
			content: `<list><fish id="1" level="1" hpRegen="1" type="1" group="1" guts="1" gutsCheckTime="1" waitTime="1" combatTime="1"/></list>`,
			load: func(path string) error {
				_, err := LoadFish(path)
				return err
			},
		},
		{
			name:    "fish empty id",
			file:    "fish.xml",
			content: `<list><fish id="" level="1" hp="1" hpRegen="1" type="1" group="1" guts="1" gutsCheckTime="1" waitTime="1" combatTime="1"/></list>`,
			load: func(path string) error {
				_, err := LoadFish(path)
				return err
			},
		},
		{
			name:    "fish padded level",
			file:    "fish.xml",
			content: `<list><fish id="1" level=" 2 " hp="1" hpRegen="1" type="1" group="1" guts="1" gutsCheckTime="1" waitTime="1" combatTime="1"/></list>`,
			load: func(path string) error {
				_, err := LoadFish(path)
				return err
			},
		},
		{
			name:    "fish non-numeric guts",
			file:    "fish.xml",
			content: `<list><fish id="1" level="1" hp="1" hpRegen="1" type="1" group="1" guts="many" gutsCheckTime="1" waitTime="1" combatTime="1"/></list>`,
			load: func(path string) error {
				_, err := LoadFish(path)
				return err
			},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			path := filepath.Join(dir, c.file)
			writeXMLFixture(t, path, c.content)
			if err := c.load(path); err == nil {
				t.Fatal("expected an error, got nil")
			}
		})
	}

	t.Run("augmentation missing skillLevel", func(t *testing.T) {
		augDir := filepath.Join(dir, "augmentation")
		if err := os.MkdirAll(augDir, 0o755); err != nil {
			t.Fatal(err)
		}
		writeXMLFixture(t, filepath.Join(augDir, "skills.xml"), `<list><augmentation id="14561" skillId="3203" type="blue"/></list>`)
		if _, err := LoadAugmentations(augDir); err == nil {
			t.Fatal("expected an error, got nil")
		}
	})

	t.Run("augmentation skillId overflows int32", func(t *testing.T) {
		augDir := filepath.Join(dir, "augmentation-overflow")
		if err := os.MkdirAll(augDir, 0o755); err != nil {
			t.Fatal(err)
		}
		writeXMLFixture(t, filepath.Join(augDir, "skills.xml"), `<list><augmentation id="14561" skillId="5000000000" skillLevel="1" type="blue"/></list>`)
		if _, err := LoadAugmentations(augDir); err == nil {
			t.Fatal("expected an error for an out-of-int32-range skillId, got nil")
		}
	})

	// A stat option names one of its color block's 13 stat tables by
	// position, so a block short of them would leave ids that resolve to
	// nothing: the load refuses it.
	t.Run("augmentation stat block short of stats", func(t *testing.T) {
		augDir := filepath.Join(dir, "augmentation-short")
		if err := os.MkdirAll(augDir, 0o755); err != nil {
			t.Fatal(err)
		}
		writeXMLFixture(t, filepath.Join(augDir, "skills.xml"), `<list><augmentation id="14561" skillId="3203" skillLevel="1" type="blue"/></list>`)
		writeXMLFixture(t, filepath.Join(augDir, "stats.xml"), `<list><set order="0"><stat name="pDef"><table name="#soloValues">1</table><table name="#combinedValues">1</table></stat></set></list>`)
		_, err := LoadAugmentations(augDir)
		if err == nil || !strings.Contains(err.Error(), "order 0: 1 stats, want 13") {
			t.Fatalf("LoadAugmentations error = %v, want the short stat block named", err)
		}
	})
}

func bucketCount(buckets [10][]int) int {
	n := 0
	for _, bucket := range buckets {
		n += len(bucket)
	}
	return n
}
