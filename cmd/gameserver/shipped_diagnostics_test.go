package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/rs/zerolog"

	"github.com/fatal10110/acis_golang/internal/gameserver/app"
	gamexml "github.com/fatal10110/acis_golang/internal/gameserver/data/xml"
	"github.com/fatal10110/acis_golang/internal/testsupport/datapack"
)

// TestShippedBootDataLoadsWithoutDiagnostics: the shipped manor areas and
// HTML pages load at boot with nothing logged at warn level or above: no
// manor area left out and no page that is not valid UTF-8. The datapack
// ships no crest directory (a missing one is logged at error level by
// design, see TestLoadCrestCacheReportsMissingDirectory); a crest directory
// of valid crests loads without diagnostics too.
func TestShippedBootDataLoadsWithoutDiagnostics(t *testing.T) {
	t.Parallel()
	root := datapack.Require(t)
	xmlRoot := filepath.Join(root, "data", "xml")
	var logs bytes.Buffer
	log := zerolog.New(&logs).Level(zerolog.WarnLevel)

	items, err := gamexml.LoadItemTemplates(filepath.Join(xmlRoot, "items"), zerolog.Nop())
	if err != nil {
		t.Fatalf("LoadItemTemplates: %v", err)
	}
	if _, _, err := loadManor(xmlRoot, items, log); err != nil {
		t.Fatalf("loadManor: %v", err)
	}
	paths := app.Paths{DataRoot: root}
	if _, err := app.NewHTMLCache(paths, log); err != nil {
		t.Fatalf("loadHTMLCache: %v", err)
	}
	crestRoot := t.TempDir()
	crestDir := filepath.Join(crestRoot, "data", "crests")
	if err := os.MkdirAll(crestDir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, size := range map[string]int{"Crest_101.dds": 256, "LargeCrest_102.dds": 2176, "AllyCrest_103.dds": 192} {
		if err := os.WriteFile(filepath.Join(crestDir, name), bytes.Repeat([]byte{0x5a}, size), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	crests, err := app.NewCrests(app.Paths{DataRoot: crestRoot}, log)
	if err != nil {
		t.Fatalf("loadCrestCache: %v", err)
	}
	if crests.Len() != 3 {
		t.Errorf("crests = %d, want 3", crests.Len())
	}
	if logs.Len() != 0 {
		t.Errorf("shipped boot data logged diagnostics:\n%s", logs.String())
	}
}
