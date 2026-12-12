package xml

import (
	"bytes"
	"path/filepath"
	"testing"

	"github.com/rs/zerolog"

	itemmodel "github.com/fatal10110/acis_golang/shared/model/item"
	"github.com/fatal10110/acis_golang/shared/model/skill"
)

const npcRequiredSets = `<set name="type" val="Monster"/><set name="radius" val="1"/><set name="height" val="1"/><set name="pAtk" val="1"/><set name="mAtk" val="1"/><set name="pDef" val="1"/><set name="mDef" val="1"/><set name="baseDamageRange" val="0;0;1;1"/>`

func itemTableWithIDs(ids []int32) *itemmodel.Table {
	templates := make([]*itemmodel.Template, len(ids))
	for i, id := range ids {
		templates[i] = &itemmodel.Template{ID: id}
	}
	return itemmodel.NewTable(templates)
}

func skillTableWith(refs ...skill.Ref) *skill.Table {
	defs := make([]skill.Definition, len(refs))
	for i, ref := range refs {
		defs[i] = skill.Definition{ID: ref.ID, Level: ref.Level}
	}
	return skill.NewTable(defs)
}

// The two rows an NPC file can lose without failing the load are logged in
// section order, drops before skills, and the zero logger drops them.
func TestLoadNPCTemplatesLogsSkippedRows(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeXMLFixture(t, filepath.Join(dir, "fixture.xml"), `<list><npc id="7" name="x">`+npcRequiredSets+`
<skills><skill id="4067" level="5" type="BUFF"/></skills>
<drops><category type="DROP"><drop itemid="57" min="1" max="1" chance="100"/></category></drops>
</npc></list>`)

	var logs bytes.Buffer
	table, err := LoadNPCTemplates(dir, itemTableWithIDs(nil), skill.NewTable(nil), zerolog.New(&logs))
	if err != nil {
		t.Fatalf("LoadNPCTemplates: %v", err)
	}
	want := `{"level":"warn","npc_id":7,"item_id":57,"message":"data/xml: skipping drop with undefined item"}
{"level":"warn","npc_id":7,"skill_id":4067,"level":5,"message":"data/xml: skipping skill with undefined id/level"}
`
	if got := logs.String(); got != want {
		t.Errorf("log =\n%swant\n%s", got, want)
	}
	tpl, ok := table.Get(7)
	if !ok || len(tpl.Drops) != 1 || len(tpl.Drops[0].Drops) != 0 || len(tpl.SkillsByType) != 0 {
		t.Errorf("template = %+v, %v; want it loaded without the drop and the skill", tpl, ok)
	}

	if _, err := LoadNPCTemplates(dir, itemTableWithIDs(nil), skill.NewTable(nil), zerolog.Logger{}); err != nil {
		t.Fatalf("LoadNPCTemplates with the zero logger: %v", err)
	}
}
