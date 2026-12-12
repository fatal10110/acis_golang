package xml

import (
	"path/filepath"
	"testing"
)

func TestLoadArmorSetsAgainstDatapack(t *testing.T) {
	t.Parallel()
	table, err := LoadArmorSets(datapackPath(t, filepath.Join("data", "xml", "armorSets.xml")))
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
}

func TestLoadArmorSetsRejectsMissingChest(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "armorSets.xml")
	writeXMLFixture(t, path, `<list><armorset name="x" legs="0" head="0" gloves="0" feet="0" skillId="1" shield="0" shieldSkillId="0" enchant6Skill="0"/></list>`)
	if _, err := LoadArmorSets(path); err == nil {
		t.Fatal("LoadArmorSets: expected error")
	}
}
