package character

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/move"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/zone"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/internal/testsupport/clientwire"
	"github.com/fatal10110/acis_golang/shared/geo/block"
	"github.com/fatal10110/acis_golang/shared/geo/engine"
	"github.com/fatal10110/acis_golang/shared/model/location"
)

// TestSwimmerCannotTargetUnderTheFloor swims a player over a flat geodata
// floor at 0. A click under the floor is raised onto the floor: the swim
// heads for the floor point over the click. A click in the water over the
// floor is swum to as clicked. Keeping the swimmer off targets under the
// floor is an owner-approved divergence from the reference, which only caps
// a swim at the water surface (#4846).
func TestSwimmerCannotTargetUnderTheFloor(t *testing.T) {
	t.Parallel()
	form, err := zone.NewCuboid(-1_000, 1_000, -1_000, 1_000, -1_000, 150)
	if err != nil {
		t.Fatal(err)
	}
	zones := zone.NewIndex()
	zones.Add(zone.NewWater(1, form))

	floor := block.NewRegionBuilder()
	for i := range block.RegionBlocksX * block.RegionBlocksY {
		floor.SetFlat(i, 0)
	}
	swim := bootSwimmer(t, zones, floor.Build())

	under := location.Location{X: 300, Y: 200, Z: -500}
	if dest, want := swim(under), (location.Location{X: 300, Y: 200, Z: 0}); dest != want {
		t.Fatalf("swim toward %+v under the floor ends at %+v, want the floor point %+v", under, dest, want)
	}
	over := location.Location{X: 300, Y: 200, Z: 100}
	if dest := swim(over); dest != over {
		t.Fatalf("swim toward %+v in the water ends at %+v, want the target", over, dest)
	}
}

// TestSwimmerTargetsUnderADeck swims a player in water under a deck: every
// cell has a seabed at -800 and a deck at 120 over it. A click at 100, just
// under the deck, is over the seabed and is swum to straight: the deck over
// it, the layer nearest the target, is no floor under it, and the swimmer's
// fly-corridor fallback, which the deck would cut short, is not taken
// (#4846).
func TestSwimmerTargetsUnderADeck(t *testing.T) {
	t.Parallel()
	form, err := zone.NewCuboid(-1_000, 1_000, -1_000, 1_000, -1_000, 150)
	if err != nil {
		t.Fatal(err)
	}
	zones := zone.NewIndex()
	zones.Add(zone.NewWater(1, form))

	var cells [block.CellCount][]block.Cell
	for i := range cells {
		cells[i] = []block.Cell{{Height: -800, NSWE: block.AllDirections}, {Height: 120, NSWE: block.AllDirections}}
	}
	decked := block.NewRegionBuilder()
	for i := range block.RegionBlocksX * block.RegionBlocksY {
		if err := decked.SetMultilayer(i, cells); err != nil {
			t.Fatal(err)
		}
	}
	swim := bootSwimmer(t, zones, decked.Build())

	target := location.Location{X: 300, Y: 200, Z: 100}
	if dest := swim(target); dest != target {
		t.Fatalf("swim toward %+v under the deck ends at %+v, want the target", target, dest)
	}
}

// TestSwimmerUnderTheFloorStillSwims places a swimmer 5 under a flat floor
// at 0, as a straight swim line over uneven ground can leave one, and clicks
// under the floor ahead. The click is raised onto the floor and swum to: the
// swimmer is not stranded where it stands (#5650).
func TestSwimmerUnderTheFloorStillSwims(t *testing.T) {
	t.Parallel()
	swim, _, _ := bootSwimmerAt(t, waterOver(t, 150), flatRegion(0), &location.Location{X: 100, Y: 100, Z: -5})

	click := location.Location{X: 300, Y: 200, Z: -40}
	if dest, want := swim(click), (location.Location{X: 300, Y: 200, Z: 0}); dest != want {
		t.Fatalf("swim from under the floor toward %+v ends at %+v, want the floor point %+v", click, dest, want)
	}
}

// TestSwimStepsStayOverTheFloor swims a player along the floor at 0 across a
// block raised to 40. The straight swim line runs at 0, under the raised
// block; every step over it is raised onto its floor, and the swim still
// arrives at the click (#5650).
func TestSwimStepsStayOverTheFloor(t *testing.T) {
	t.Parallel()
	const bumpX0, bumpX1, bumpZ = 256, 384, 40
	region := block.NewRegionBuilder()
	for i := range block.RegionBlocksX * block.RegionBlocksY {
		region.SetFlat(i, 0)
	}
	region.SetFlat(2*block.RegionBlocksY, bumpZ) // block (2, 0): x 256..383, y 0..127
	_, srv, objID := bootSwimmerAt(t, waterOver(t, 150), region.Build(), &location.Location{X: 100, Y: 64, Z: 0})

	mover := srv.PlayerMove(t, objID)
	target := location.Location{X: 600, Y: 64, Z: 0}
	srv.Client.Send(clientwire.MoveBackwardToLocation(target, mover.Position(), 1))
	expectGroundClickAck(t, srv.Client)
	if frame := srv.Client.Read(); frame[0] != serverpackets.OpcodeMoveToLocation {
		t.Fatalf("swim opcode = %#x, want MoveToLocation (%#x)", frame[0], serverpackets.OpcodeMoveToLocation)
	}
	steps := 0
	var under []location.Location
	for ; mover.Moving() && steps < 1_000; steps++ {
		srv.TickPositions()
		if at := mover.Position(); at.X >= bumpX0 && at.X < bumpX1 && at.Z < bumpZ {
			under = append(under, at)
		}
	}
	dest := mover.Position()
	if dest != target {
		t.Fatalf("swim toward %+v ends at %+v, want the target", target, dest)
	}
	if steps == 0 {
		t.Fatal("no swim step observed")
	}
	if len(under) > 0 {
		t.Fatalf("%d swim steps under the raised block's floor at %d, first %+v", len(under), bumpZ, under[0])
	}
}

// waterOver is one water zone around the world origin, its surface at top.
func waterOver(t *testing.T, top int) *zone.Index {
	t.Helper()
	form, err := zone.NewCuboid(-1_000, 1_000, -1_000, 1_000, -1_000, top)
	if err != nil {
		t.Fatal(err)
	}
	zones := zone.NewIndex()
	zones.Add(zone.NewWater(1, form))
	return zones
}

// flatRegion is a region of flat blocks at height.
func flatRegion(height int16) *block.Region {
	b := block.NewRegionBuilder()
	for i := range block.RegionBlocksX * block.RegionBlocksY {
		b.SetFlat(i, height)
	}
	return b.Build()
}

// bootSwimmer boots a player in zones over region as the geodata of the
// region holding the world origin, and returns a swim that clicks a target
// and answers where the move goes once the player stands there.
func bootSwimmer(t *testing.T, zones *zone.Index, region *block.Region) func(location.Location) location.Location {
	t.Helper()
	swim, _, _ := bootSwimmerAt(t, zones, region, nil)
	return swim
}

// bootSwimmerAt is bootSwimmer placing the player at start first, when
// given, and also returning the server and the player's object ID.
func bootSwimmerAt(t *testing.T, zones *zone.Index, region *block.Region, start *location.Location) (func(location.Location) location.Location, *gameservertest.Server, int32) {
	t.Helper()
	geo := engine.New()
	tileX := engine.TileXMin + (0-engine.WorldXMin)/engine.TileSize
	tileY := engine.TileYMin + (0-engine.WorldYMin)/engine.TileSize
	if err := geo.SetRegion(tileX, tileY, region); err != nil {
		t.Fatalf("SetRegion: %v", err)
	}

	srv, character, objID := bootInZones(t, zones, gameservertest.WithGeo(move.NewGeo(geo, nil)))
	c := srv.Client
	if start != nil {
		at := *start
		character.TeleportTo(at.X, at.Y, at.Z, 0)
		if got := teleportDestination(t, readUntilQuiet(c), objID); got != at {
			t.Fatalf("teleport went to %+v, want %+v", got, at)
		}
		appear(t, c)
		readUntilQuiet(c)
	}
	return func(target location.Location) location.Location {
		t.Helper()
		c.Send(clientwire.MoveBackwardToLocation(target, target, 1))
		expectGroundClickAck(t, c)
		frame := c.Read()
		if frame[0] != serverpackets.OpcodeMoveToLocation {
			t.Fatalf("swim opcode = %#x, want MoveToLocation (%#x)", frame[0], serverpackets.OpcodeMoveToLocation)
		}
		_, dest, _ := gameservertest.ReadMoveToLocationCoords(t, frame)
		waitForWorldPosition(t, srv, objID, dest)
		return dest
	}, srv, objID
}
