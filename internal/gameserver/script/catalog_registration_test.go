package script_test

import (
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/rs/zerolog"

	gamexml "github.com/fatal10110/acis_golang/internal/gameserver/data/xml"
	"github.com/fatal10110/acis_golang/internal/gameserver/script"
	"github.com/fatal10110/acis_golang/internal/gameserver/script/catalog"
	"github.com/fatal10110/acis_golang/internal/testsupport/datapack"
	"github.com/fatal10110/acis_golang/shared/model/item"
)

// soulCrystalQuest is the one script whose registrations come from datapack
// data.
const soulCrystalQuest = "quest.Q350_EnhanceYourWeapon"

// registrationDifferences are the (script, event, NPC id) registrations the
// Go scripts make and the reference's manifest does not record.
var registrationDifferences = []string{
	// Ids with no NPC template: the reference drops these registrations.
	"quest.Q125_TheNameOfEvil_1 MY_DYING 16067",
	"quest.Q125_TheNameOfEvil_1 MY_DYING 22742",
	"quest.Q125_TheNameOfEvil_1 MY_DYING 22743",
	"quest.Q125_TheNameOfEvil_1 MY_DYING 22744",
	"quest.Q125_TheNameOfEvil_1 MY_DYING 22745",
	// A village master whose page links the exchange, which runs only from a
	// bound NPC (#5160).
	"script.feature.ShadowWeapon TALKED 30175",
	// Decay hooks that let go of a spawned NPC the script holds on to.
	"quest.Q022_TragedyInVonHellmannForest DECAYED 27217",
	"quest.Q242_PossessorOfAPreciousSoul DECAYED 31747",
	"quest.Q620_FourGoblets DECAYED 31452",
}

// Every script of the catalog registers exactly the NPC ids, event for event,
// the reference registers. The fingerprint check counts ids only outside
// registrations and relies on this for the registrations themselves.
func TestCatalogRegistrationsMatchReferenceManifest(t *testing.T) {
	compareRegistrations(t, nil, func(path string) bool { return path != soulCrystalQuest }, registrationDifferences)
}

func TestSoulCrystalRegistrationsMatchReferenceManifest(t *testing.T) {
	crystals, err := gamexml.LoadSoulCrystalData(filepath.Join(datapack.Path(t, "data", "xml"), "soulCrystals.xml"))
	if err != nil {
		t.Fatal(err)
	}
	compareRegistrations(t, crystals, func(path string) bool { return path == soulCrystalQuest }, nil)
}

// compareRegistrations builds the catalog's scripts that compared selects and
// reports each (event, NPC id) registration that differs from the manifest's,
// but for differences, and each difference that did not show.
func compareRegistrations(t *testing.T, crystals *item.SoulCrystalTable, compared func(path string) bool, differences []string) {
	t.Helper()
	blocks, _ := readManifestRaw(t)
	var list []script.Listing
	want := map[string]bool{}
	for _, b := range blocks {
		if compared(b.path) {
			list = append(list, script.Listing{Path: b.path})
			addRegistrations(t, want, b.path, b.binds)
		}
	}
	if len(list) == 0 || len(want) == 0 {
		t.Fatal("the manifest records no registration to compare")
	}
	cat, err := catalog.ScriptCatalog(crystals, nil)
	if err != nil {
		t.Fatal(err)
	}
	anyNPC := func(int32) (script.NPCKind, bool) { return script.KindHostile, true }
	var dump strings.Builder
	if err := script.Build(list, cat, script.RaiseAll(script.Config{KindOf: anyNPC, Log: zerolog.Nop()})).Dump(&dump); err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	var path string
	for line := range strings.Lines(dump.String()) {
		line = strings.TrimSuffix(line, "\n")
		switch {
		case strings.HasPrefix(line, "script "):
			path = strings.Fields(line)[1]
			if strings.HasSuffix(line, " missing") || strings.HasSuffix(line, " refused") {
				t.Errorf("dump: %s", line)
			}
		case strings.HasPrefix(line, "  bind "):
			addRegistrations(t, got, path, []string{strings.TrimSpace(line)})
		}
	}

	var report []string
	for key := range got {
		if !want[key] && !slices.Contains(differences, key) {
			report = append(report, key+" is registered here and not by the reference")
		}
	}
	for key := range want {
		if !got[key] {
			report = append(report, key+" is registered by the reference and not here")
		}
	}
	for _, key := range differences {
		if !got[key] || want[key] {
			report = append(report, key+" is listed as a difference and is none")
		}
	}
	slices.Sort(report)
	for _, line := range report {
		t.Error(line)
	}
}

// addRegistrations adds to set one "path EVENT id" key per registration of a
// script's manifest bind lines, "bind EVENT[,EVENT] id[-id][,...]".
func addRegistrations(t *testing.T, set map[string]bool, path string, binds []string) {
	t.Helper()
	for _, line := range binds {
		fields := strings.Fields(line)
		for _, event := range strings.Split(fields[1], ",") {
			for _, id := range expandIDs(t, fields[2]) {
				set[path+" "+event+" "+strconv.Itoa(id)] = true
			}
		}
	}
}
