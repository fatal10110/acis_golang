package manager

import (
	"bytes"
	"os"
	"testing"

	"github.com/rs/zerolog"

	"github.com/fatal10110/acis_golang/internal/gameserver/data/xml"
	"github.com/fatal10110/acis_golang/internal/gameserver/geo/engine"
	"github.com/fatal10110/acis_golang/internal/gameserver/geo/geodata"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/staticobject"
	"github.com/fatal10110/acis_golang/internal/gameserver/task"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
	"github.com/fatal10110/acis_golang/internal/testsupport/datapack"
)

// TestShippedDoorsSpawnWithoutDiagnostics: every shipped door builds a
// geodata footprint against the shipped geodata of its region, so none is
// skipped with a degenerate-footprint warning and nothing else is logged at
// warn level or above.
func TestShippedDoorsSpawnWithoutDiagnostics(t *testing.T) {
	t.Parallel()
	doors, err := xml.LoadDoors(datapack.Path(t, "data", "xml", "doors.xml"), zerolog.Nop())
	if err != nil {
		t.Fatalf("LoadDoors: %v", err)
	}

	// Load the geodata regions the doors stand in, as boot loads them.
	geoDir := datapack.Geodata(t)
	seen := make(map[geodata.Region]bool)
	var regions []geodata.Region
	for _, tmpl := range doors.All() {
		r := geodata.Region{
			X: engine.TileXMin + engine.GeoX(tmpl.Position.X)*16/engine.TileSize,
			Y: engine.TileYMin + engine.GeoY(tmpl.Position.Y)*16/engine.TileSize,
		}
		if seen[r] {
			continue
		}
		seen[r] = true
		// The shipped geoengine.properties lists exactly the regions that
		// ship a file; a door elsewhere stands on null-block geodata.
		if _, err := os.Stat(geodata.RegionPath(geoDir, geodata.L2OFF, r.X, r.Y)); err != nil {
			continue
		}
		regions = append(regions, r)
	}
	if len(regions) == 0 {
		t.Fatalf("no geodata region under %s holds a shipped door", geoDir)
	}
	t.Logf("%d doors, %d geodata regions", len(doors.All()), len(regions))
	geo, err := geodata.LoadRegions(geoDir, geodata.L2OFF, regions, zerolog.Nop())
	if err != nil {
		t.Fatalf("LoadRegions: %v", err)
	}

	statics, err := staticobject.NewTable(nil)
	if err != nil {
		t.Fatal(err)
	}
	doorTimers, err := task.NewDoor(doorTimerRecorder{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	var logs bytes.Buffer
	objs, err := NewWorldObjects(doors, statics, &worldObjectIDs{next: 1}, geo, world.New(), doorTimers, task.NewDoorRegen(nil), discardDoorSinks, zerolog.New(&logs).Level(zerolog.WarnLevel))
	if err != nil {
		t.Fatalf("NewWorldObjects: %v", err)
	}
	if logs.Len() != 0 {
		t.Errorf("shipped doors logged diagnostics:\n%s", logs.String())
	}
	if got, want := len(objs.Doors()), len(doors.All()); got != want {
		t.Errorf("spawned doors = %d, want %d", got, want)
	}
}
