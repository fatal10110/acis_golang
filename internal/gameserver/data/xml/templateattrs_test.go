package xml

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/door"
	"github.com/rs/zerolog"
)

// TestDoorTemplateAttrs pins the door reader: the position is an integer
// literal while the outline and stats stay plain decimal, type and openType
// must name a known kind, openType defaults to NPC, and a blank name fails.
func TestDoorTemplateAttrs(t *testing.T) {
	t.Parallel()
	const doc = `<list><door id="1" type="TYPE" level="1" name="NAME"><position x="0x10" y="#20" z="-010"/>` +
		`<coordinates><loc x="1" y="2"/><loc x="1" y="3"/><loc x="2" y="3"/></coordinates>` +
		`<stats hp="5" pDef="6" mDef="7" height="8"/><function OPEN/></door></list>`
	load := func(kind, name, open string) (*door.Template, error) {
		path := filepath.Join(t.TempDir(), "doors.xml")
		writeXMLFixture(t, path, strings.NewReplacer("TYPE", kind, "NAME", name, "OPEN", open).Replace(doc))
		table, err := LoadDoors(path, zerolog.Nop())
		if err != nil {
			return nil, err
		}
		tmpl, _ := table.Get(1)
		return tmpl, nil
	}

	tmpl, err := load("WALL", "gate", `castle="3" opened="TRUE" openTime="60"`)
	if err != nil {
		t.Fatalf("LoadDoors: %v", err)
	}
	if tmpl.Kind != door.KindWall || tmpl.Position.X != 16 || tmpl.Position.Y != 32 || tmpl.Position.Z != -8 ||
		tmpl.HP != 5 || tmpl.PDef != 6 || tmpl.MDef != 7 || tmpl.Height != 8 ||
		tmpl.CastleID != 3 || !tmpl.Opened || tmpl.OpenKind != door.OpenNPC || tmpl.OpenTime != 60 {
		t.Errorf("door template = %+v", *tmpl)
	}
	if tmpl, err := load("DOOR", "gate", `openType="CLICK"`); err != nil || tmpl.OpenKind != door.OpenClick {
		t.Errorf("openType=CLICK: %+v, %v", tmpl, err)
	}
	for _, tc := range []struct{ kind, name, open string }{
		{"door", "gate", ""},
		{"DOOR", "", ""},
		{"DOOR", "gate", `openType="click"`},
		{"DOOR", "gate", `castle="x"`},
	} {
		if _, err := load(tc.kind, tc.name, tc.open); err == nil {
			t.Errorf("type=%q name=%q %s loaded, want an error", tc.kind, tc.name, tc.open)
		}
	}
}
