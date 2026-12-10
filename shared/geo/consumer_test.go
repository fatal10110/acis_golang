package geo_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/fatal10110/acis_golang/shared/geo"
	"github.com/fatal10110/acis_golang/shared/geo/block"
	"github.com/fatal10110/acis_golang/shared/geo/dynamic"
	"github.com/fatal10110/acis_golang/shared/geo/engine"
	"github.com/fatal10110/acis_golang/shared/geo/geodata"
	"github.com/fatal10110/acis_golang/shared/geo/pathfind"
	"github.com/fatal10110/acis_golang/shared/model/door"
	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/rs/zerolog"
)

// A consumer of this module needs only a directory of region files and door
// templates: it maps the regions from a packed cache, closes a door on them,
// and asks the five terrain questions.
func TestConsumerLoadsRegionsAndQueriesAroundADoor(t *testing.T) {
	dir := t.TempDir()
	region := geodata.Region{X: geo.TileXMin, Y: geo.TileYMin}

	// One L2J region of flat blocks at height 0: each block is a flat type
	// byte and a two-byte height, all zero.
	data := make([]byte, block.RegionBlockCount*3)
	if err := os.WriteFile(geodata.RegionPath(dir, geodata.L2J, region.X, region.Y), data, 0o600); err != nil {
		t.Fatal(err)
	}
	terrain, err := geodata.LoadRegionsCached(dir, geodata.L2J, []geodata.Region{region},
		filepath.Join(dir, "geodata.cache"), zerolog.Nop(), engine.DefaultOptions())
	if err != nil {
		t.Fatalf("LoadRegionsCached(): %v", err)
	}
	finder := pathfind.New(terrain, pathfind.DefaultOptions())

	at := func(gx, gy int) location.Location {
		return location.Location{X: engine.WorldX(gx), Y: engine.WorldY(gy)}
	}
	from, to, doorway := at(100, 100), at(130, 100), at(115, 100)
	canMove := func() bool { return terrain.CanMove(from.X, from.Y, from.Z, to.X, to.Y, to.Z) }
	canSee := func() bool { return terrain.CanSee(from.X, from.Y, from.Z, to.X, to.Y, to.Z) }
	reached := func() location.Location {
		return terrain.ValidLocation(from.X, from.Y, from.Z, to.X, to.Y, to.Z)
	}

	if !canMove() || !canSee() || reached() != to || terrain.Height(doorway.X, doorway.Y, 0) != 0 {
		t.Fatalf("open ground: move %t, see %t, reached %v, height %d",
			canMove(), canSee(), reached(), terrain.Height(doorway.X, doorway.Y, 0))
	}

	low, high := at(114, 90), at(116, 110)
	closed, err := dynamic.NewDoorObject(&door.Template{
		ID:       1,
		Position: doorway,
		Height:   320,
		Coordinates: []location.Point{
			{X: low.X, Y: low.Y}, {X: high.X, Y: low.Y}, {X: high.X, Y: high.Y}, {X: low.X, Y: high.Y},
		},
	}, terrain)
	if err != nil {
		t.Fatalf("NewDoorObject(): %v", err)
	}
	terrain.AddObject(closed)

	if canMove() {
		t.Error("CanMove() through a closed door")
	}
	if canSee() {
		t.Error("CanSee() through a closed door")
	}
	if got := reached(); got.X >= doorway.X {
		t.Errorf("ValidLocation() = %v, want a stop before the door at x %d", got, doorway.X)
	}
	if got := terrain.Height(doorway.X, doorway.Y, 0); got <= 0 {
		t.Errorf("Height() in the doorway = %d, want the door's top above the floor", got)
	}
	route, _, found := finder.Find(from, to)
	if !found || len(route) < 2 {
		t.Errorf("Find() = %v, %t, want a route around the door", route, found)
	}

	terrain.RemoveObject(closed)
	if !canMove() || !canSee() {
		t.Errorf("after the door opens: move %t, see %t", canMove(), canSee())
	}
}
