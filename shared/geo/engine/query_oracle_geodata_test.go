package engine_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rs/zerolog"

	"github.com/fatal10110/acis_golang/internal/gameserver/data/xml"
	"github.com/fatal10110/acis_golang/internal/gameserver/geo/engine"
	"github.com/fatal10110/acis_golang/internal/testsupport/datapack"
	"github.com/fatal10110/acis_golang/shared/geo/reader"
)

// TestQueriesMatchReferenceOnShippedGeodata replays the reference's answers
// on the shipped geodata: the shape of every shipped door; layers, walks,
// sight and routes at several doors open and closed; and sight at eye heights.
// It needs the datapack geodata, which CI does not have.
func TestQueriesMatchReferenceOnShippedGeodata(t *testing.T) {
	lines := readQueryGolden(t, "testdata/query_shipped.golden")
	doors, err := xml.LoadDoors(datapack.Path(t, "data", "xml", "doors.xml"), zerolog.Nop())
	if err != nil {
		t.Fatalf("LoadDoors: %v", err)
	}
	dir := datapack.Geodata(t)

	// Load the regions around every door and every queried point: a route
	// search may leave the region it starts in.
	tiles := map[[2]int]bool{}
	near := func(x, y int) {
		for _, dx := range []int{-2000, 2000} {
			for _, dy := range []int{-2000, 2000} {
				tiles[[2]int{
					engine.TileXMin + (x+dx-engine.WorldXMin)/engine.TileSize,
					engine.TileYMin + (y+dy-engine.WorldYMin)/engine.TileSize,
				}] = true
			}
		}
	}
	shapes := 0
	for _, line := range lines {
		fields := strings.Fields(line.query)
		switch fields[0] {
		case "door":
			shapes++
			tmpl, ok := doors.Get(atoi(t, fields[1]))
			if !ok {
				t.Fatalf("door %s missing from the datapack", fields[1])
			}
			near(tmpl.Position.X, tmpl.Position.Y)
		case "move", "valid", "path":
			near(atoi(t, fields[1]), atoi(t, fields[2]))
			near(atoi(t, fields[4]), atoi(t, fields[5]))
		case "see":
			near(atoi(t, fields[1]), atoi(t, fields[2]))
			near(atoi(t, fields[5]), atoi(t, fields[6]))
		}
	}
	if shapes != doors.Len() {
		t.Errorf("golden shapes %d doors, the datapack has %d", shapes, doors.Len())
	}
	geo := engine.New()
	for tile := range tiles {
		path := filepath.Join(dir, fmt.Sprintf("%d_%d_conv.dat", tile[0], tile[1]))
		if !fileExists(path) {
			continue
		}
		region, _, err := reader.ReadL2OFF(path)
		if err != nil {
			t.Fatalf("ReadL2OFF(%s): %v", path, err)
		}
		if err := geo.SetRegion(tile[0], tile[1], region); err != nil {
			t.Fatalf("SetRegion: %v", err)
		}
	}
	t.Logf("loaded regions around %d tiles", len(tiles))

	replay := newQueryReplay(geo)
	replay.doors = doors
	replay.run(t, lines)
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
