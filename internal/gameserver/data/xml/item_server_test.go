package xml

import (
	"bytes"
	"strings"
	"testing"

	"github.com/rs/zerolog"
)

// TestLoadItemTemplatesSkipsMalformedItems checks that a single <item>
// element with a data problem is logged and skipped rather than aborting
// the whole load, matching DocumentItem.java's per-item try/catch.
func TestLoadItemTemplatesSkipsMalformedItems(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		content string
	}{
		{
			name:    "non-numeric stat modifier value",
			content: `<item id="1" type="Weapon" name="x"><set name="bodypart" val="rhand"/><for><set stat="pAtk" val="notanumber"/></for></item>`,
		},
		{
			name:    "malformed item_skill reference",
			content: `<item id="1" type="Weapon" name="x"><set name="bodypart" val="rhand"/><set name="item_skill" val="notapair"/></item>`,
		},
		{
			name:    "malformed mp_consume_reduce pair",
			content: `<item id="1" type="Weapon" name="x"><set name="bodypart" val="rhand"/><set name="mp_consume_reduce" val="1,2,3"/></item>`,
		},
		{
			name:    "malformed enchant4_skill reference",
			content: `<item id="1" type="Weapon" name="x"><set name="bodypart" val="rhand"/><set name="enchant4_skill" val="notapair"/></item>`,
		},
		{
			name:    "unrecognized kind",
			content: `<item id="1" type="Potato" name="x"></item>`,
		},
		{
			name:    "unrecognized slot",
			content: `<item id="1" type="Weapon" name="x"><set name="bodypart" val="tail"/></item>`,
		},
		{
			name:    "empty numeric attribute",
			content: `<item id="1" type="Weapon" name="x"><set name="bodypart" val="rhand"/><set name="weight" val=""/></item>`,
		},
		{
			name:    "overflowing int32 attribute",
			content: `<item id="99999999999" type="Weapon" name="x"></item>`,
		},
		{
			name:    "effect missing required val attribute",
			content: `<item id="1" type="Weapon" name="x"><set name="bodypart" val="rhand"/><for><effect name="DamOverTime" count="2" time="10"/></for></item>`,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			writeItemFile(t, dir, "fixture.xml", c.content)

			var buf bytes.Buffer
			table, err := LoadItemTemplates(dir, zerolog.New(&buf))
			if err != nil {
				t.Fatalf("LoadItemTemplates: unexpected error: %v", err)
			}
			if _, ok := table.Get(1); ok {
				t.Fatal("LoadItemTemplates: malformed item 1 should have been skipped")
			}
			got := buf.String()
			if !strings.Contains(got, "fixture.xml") {
				t.Fatalf("log output = %q, want it to name the file", got)
			}
		})
	}
}
