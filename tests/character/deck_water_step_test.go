package character

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/move"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/zone"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/internal/testsupport"
	"github.com/fatal10110/acis_golang/internal/testsupport/clientwire"
	"github.com/fatal10110/acis_golang/shared/geo/block"
	"github.com/fatal10110/acis_golang/shared/geo/engine"
	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/fatal10110/acis_golang/shared/network/clientpackets"
)

// The cell a bot was stranded on (#5637): a seabed under a deck, in water
// whose zone tops between them.
const (
	deckCellX, deckCellY = -79196, 248933
	deckSeabed           = -3904
	deckHeight           = -3568
	deckWaterTop         = -3779
	deckRisen            = -3751
)

// TestSwimmerRisenUnderADeckWalksOnTheFloor swims a player up to -3751,
// above the water's top, where it is on the ground. Its next step snaps to
// the deck, the layer nearest a little above its height, which the
// straight-line check cannot reach from the seabed it stands over. A walk
// from there still goes: the step lands on the seabed instead of ending
// blocked where it started.
func TestSwimmerRisenUnderADeckWalksOnTheFloor(t *testing.T) {
	t.Parallel()
	walk := riseUnderADeck(t, block.AllDirections)
	want := location.Location{X: deckCellX + 200, Y: deckCellY + 50, Z: deckSeabed}
	if dest, at := walk(want); dest != want || at != want {
		t.Fatalf("walk from %d heads for %+v and ends at %+v, want %+v", deckRisen, dest, at, want)
	}
}

// TestSwimmerRisenUnderADeckStaysBlockedByWalls is the same rise over a
// seabed walled off in every direction: the step onto the seabed is checked
// like any other, so the walk never leaves the cell it starts over.
func TestSwimmerRisenUnderADeckStaysBlockedByWalls(t *testing.T) {
	t.Parallel()
	walk := riseUnderADeck(t, 0)
	if _, at := walk(location.Location{X: deckCellX + 200, Y: deckCellY + 50, Z: deckSeabed}); engine.GeoX(at.X) != engine.GeoX(deckCellX) || engine.GeoY(at.Y) != engine.GeoY(deckCellY) {
		t.Fatalf("walk over a walled seabed ended at %+v, out of the cell it started over", at)
	}
}

// riseUnderADeck boots a player in the deck cell's geometry, every geodata
// cell of the region a seabed whose passability is seabedNSWE under an open
// deck, swims it up to deckRisen and checks it is on the ground there. It
// returns a walk that clicks a floor-level target, checks the MoveToLocation
// answer leaves from deckRisen, steps the walk to its end and answers where
// the answer heads and where the player stands.
func riseUnderADeck(t *testing.T, seabedNSWE block.NSWE) func(location.Location) (dest, at location.Location) {
	t.Helper()
	form, err := zone.NewCuboid(deckCellX-600, deckCellX+600, deckCellY-600, deckCellY+600, deckSeabed-200, deckWaterTop)
	if err != nil {
		t.Fatal(err)
	}
	zones := zone.NewIndex()
	zones.Add(zone.NewWater(1, form))

	var cells [block.CellCount][]block.Cell
	for i := range cells {
		cells[i] = []block.Cell{{Height: deckSeabed, NSWE: seabedNSWE}, {Height: deckHeight, NSWE: block.AllDirections}}
	}
	decked := block.NewRegionBuilder()
	for i := range block.RegionBlocksX * block.RegionBlocksY {
		if err := decked.SetMultilayer(i, cells); err != nil {
			t.Fatal(err)
		}
	}
	geo := engine.New()
	tileX := engine.TileXMin + (deckCellX-engine.WorldXMin)/engine.TileSize
	tileY := engine.TileYMin + (deckCellY-engine.WorldYMin)/engine.TileSize
	if err := geo.SetRegion(tileX, tileY, decked.Build()); err != nil {
		t.Fatalf("SetRegion: %v", err)
	}

	srv, character, objID := bootInZones(t, zones, gameservertest.WithGeo(move.NewGeo(geo, nil)))
	if !srv.DrivesClock() {
		t.Skip("stepping a walk needs the driven clock")
	}
	c := srv.Client
	mover := srv.PlayerMove(t, objID)
	teleportIntoWater(t, srv, character, deckCellX, deckCellY, -3850)
	head := int(character.CollisionHeight())

	// Clicks carry floor-level heights; the server adds the head height.
	risen := location.Location{X: deckCellX, Y: deckCellY, Z: deckRisen}
	at := mover.Position()
	c.Send(clientwire.MoveBackwardToLocation(location.Location{X: risen.X, Y: risen.Y, Z: risen.Z - head}, location.Location{X: at.X, Y: at.Y, Z: at.Z - head}, 1))
	expectGroundClickAck(t, c)
	waitForWorldPosition(t, srv, objID, risen)
	readUntilQuiet(c)
	if character.InWater() || mover.MoveType() != move.MoveGround {
		t.Fatalf("risen to %d: in water %v, move type %d; want on the ground above the water", deckRisen, character.InWater(), mover.MoveType())
	}

	return func(target location.Location) (dest, at location.Location) {
		t.Helper()
		c.Send(clientwire.MoveBackwardToLocation(target, location.Location{X: risen.X, Y: risen.Y, Z: risen.Z - head}, 1))
		frames := testsupport.SyncBarrierFrames(t, c, func() { c.Send(encodeSingleOpcode(clientpackets.OpcodeRequestItemList)) }, serverpackets.OpcodeItemList)
		i := firstOpcode(frames, serverpackets.OpcodeMoveToLocation)
		if i < 0 {
			t.Fatalf("walk from %d sent no MoveToLocation", deckRisen)
		}
		_, dest, origin := gameservertest.ReadMoveToLocationCoords(t, frames[i])
		if origin != risen {
			t.Fatalf("walk answers MoveToLocation from %+v, want from %+v", origin, risen)
		}
		for update := 0; mover.Moving(); update++ {
			if update == 1_000 {
				t.Fatalf("walk to %+v still under way after 1000 updates", dest)
			}
			srv.TickPositions()
		}
		testsupport.SyncBarrierFrames(t, c, func() { c.Send(encodeSingleOpcode(clientpackets.OpcodeRequestItemList)) }, serverpackets.OpcodeItemList)
		return dest, mover.Position()
	}
}
