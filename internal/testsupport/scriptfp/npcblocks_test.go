package scriptfp

import (
	"encoding/xml"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/fatal10110/acis_golang/internal/testsupport/datapack"
)

// Every NPC template of the datapack lies in an id block whose literals are
// counted, but for the three no script names.
func TestNPCIDBlocksCoverTheDatapack(t *testing.T) {
	files, err := filepath.Glob(filepath.Join(datapack.Path(t, "data", "xml", "npcs"), "*.xml"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no npc templates: %v", err)
	}
	for _, file := range files {
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		var doc struct {
			NPCs []struct {
				ID int `xml:"id,attr"`
			} `xml:"npc"`
		}
		if err := xml.Unmarshal(raw, &doc); err != nil {
			t.Fatalf("parse %s: %v", file, err)
		}
		for _, npc := range doc.NPCs {
			if (npc.ID < 50000 || npc.ID > 50002) && !isNPCID(strconv.Itoa(npc.ID)) {
				t.Errorf("npc %d is in no counted block", npc.ID)
			}
		}
	}
}
