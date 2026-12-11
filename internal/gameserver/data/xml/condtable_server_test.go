package xml

import (
	"bytes"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fatal10110/acis_golang/shared/model/item"
	"github.com/fatal10110/acis_golang/shared/model/skill"
	"github.com/rs/zerolog"
)

// TestShippedConditionTableRefsLoadAsBefore: every table reference the
// shipped skills and items put in a condition sits where the reference
// resolves it, so nothing shipped is rejected and every one still resolves,
// as it did when this loader resolved table references everywhere. Skill
// 2274 level 3 anchors the scan on a real resolved pair.
func TestShippedConditionTableRefsLoadAsBefore(t *testing.T) {
	t.Parallel()
	var skillLog bytes.Buffer
	skills, err := LoadSkillDefinitions(datapackPath(t, filepath.Join("data", "xml", "skills")), zerolog.New(&skillLog))
	if err != nil {
		t.Fatalf("LoadSkillDefinitions: %v", err)
	}
	var itemLog bytes.Buffer
	items, err := LoadItemTemplates(datapackPath(t, filepath.Join("data", "xml", "items")), zerolog.New(&itemLog))
	if err != nil {
		t.Fatalf("LoadItemTemplates: %v", err)
	}
	for name, log := range map[string]string{"skills": skillLog.String(), "items": itemLog.String()} {
		if strings.Contains(log, "table reference not allowed here") {
			t.Errorf("shipped %s: a table reference was rejected: %s", name, log)
		}
	}

	checked := 0
	var walk func(where string, c skill.Condition)
	walk = func(where string, c skill.Condition) {
		for k, v := range c.Attrs {
			checked++
			if strings.HasPrefix(v, "#") {
				t.Errorf("%s: <%s %s=%q> left unresolved", where, c.Kind, k, v)
			}
		}
		for _, ch := range c.Children {
			walk(where, ch)
		}
	}
	clause := func(where string, c *skill.ConditionClause) {
		if c == nil {
			return
		}
		if strings.HasPrefix(c.Message, "#") {
			t.Errorf("%s: cond msg %q", where, c.Message)
		}
		walk(where, c.Root)
	}
	funcs := func(where string, fs []skill.FuncTemplate) {
		for _, f := range fs {
			clause(where, f.AttachCondition)
			if f.Condition != nil {
				walk(where, *f.Condition)
			}
		}
	}
	for _, def := range skills.All() {
		where := fmt.Sprintf("skill %d level %d", def.ID, def.Level)
		for i := range def.Conditions {
			clause(where, &def.Conditions[i])
		}
		funcs(where, def.Funcs)
		for _, e := range append(append([]skill.EffectTemplate(nil), def.Effects...), def.Extra().SelfEffects...) {
			clause(where, e.AttachCondition)
			funcs(where, e.Funcs)
		}
	}
	if checked == 0 {
		t.Fatal("no shipped skill condition attribute checked")
	}

	def, ok := skills.Get(2274, 3)
	if !ok {
		t.Fatal("skill 2274 level 3 not loaded")
	}
	pair := def.Conditions[0].Root.Children[1].Attrs["active_skill_id_lvl"]
	if pair != "1315,10" {
		t.Errorf("skill 2274 level 3 active_skill_id_lvl = %q, want the table's third row 1315,10", pair)
	}

	var walkItem func(id int32, c item.Condition)
	walkItem = func(id int32, c item.Condition) {
		for k, v := range c.Attrs {
			if strings.HasPrefix(v, "#") {
				t.Errorf("item %d: <%s %s=%q>", id, c.Kind, k, v)
			}
		}
		for _, ch := range c.Children {
			walkItem(id, ch)
		}
	}
	for _, tpl := range items.All() {
		for _, uc := range tpl.UseConditions {
			walkItem(tpl.ID, uc.Root)
		}
	}
}
