package character

import (
	"path/filepath"
	"testing"

	gamexml "github.com/fatal10110/acis_golang/internal/gameserver/data/xml"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/move"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/internal/testsupport/clientwire"
	"github.com/fatal10110/acis_golang/internal/testsupport/datapack"
	"github.com/fatal10110/acis_golang/shared/geo/engine"
	"github.com/fatal10110/acis_golang/shared/geo/reader"
	"github.com/fatal10110/acis_golang/shared/model/location"
)

// TestSwimmerClimbsTheNecropolisRampFromUnderItsFloor replays #5650 on the
// shipped geodata of region 18_24 and the datapack's water zones: a player
// left 5 under the floor at the foot of the flooded ramp into the Necropolis
// of Sacrifice clicks a little under the ramp ahead, then on the corridor
// past the water. Both clicks are swum to, the first raised onto the ramp,
// and the player leaves the water on the corridor floor. It needs the
// datapack geodata, which the repository and CI do not have, so it runs
// locally (it skips otherwise).
func TestSwimmerClimbsTheNecropolisRampFromUnderItsFloor(t *testing.T) {
	t.Parallel()
	zones, err := gamexml.LoadZones(datapack.Path(t, "data", "xml", "zones"))
	if err != nil {
		t.Fatal(err)
	}
	region, _, err := reader.ReadL2OFF(filepath.Join(datapack.Geodata(t), "18_24_conv.dat"))
	if err != nil {
		t.Fatalf("ReadL2OFF: %v", err)
	}
	geo := engine.New()
	if err := geo.SetRegion(18, 24, region); err != nil {
		t.Fatalf("SetRegion: %v", err)
	}
	srv, character, objID := bootInZones(t, zones, gameservertest.WithGeo(move.NewGeo(geo, nil)))
	c := srv.Client

	// The live position: the ramp's floor here is at -5400.
	start := location.Location{X: -41551, Y: 207407, Z: -5405}
	character.TeleportTo(start.X, start.Y, start.Z, 0)
	if got := teleportDestination(t, readUntilQuiet(c), objID); got != start {
		t.Fatalf("teleport went to %+v, want %+v", got, start)
	}
	appear(t, c)
	readUntilQuiet(c)
	if !character.InWater() {
		t.Fatal("ramp foot: character not in the water")
	}

	mover := srv.PlayerMove(t, objID)
	swimTo := func(click location.Location) location.Location {
		t.Helper()
		c.Send(clientwire.MoveBackwardToLocation(click, click, 1))
		expectGroundClickAck(t, c)
		frame := c.Read()
		if frame[0] != serverpackets.OpcodeMoveToLocation {
			t.Fatalf("move opcode = %#x, want MoveToLocation (%#x)", frame[0], serverpackets.OpcodeMoveToLocation)
		}
		_, dest, _ := gameservertest.ReadMoveToLocationCoords(t, frame)
		for range 3_000 {
			if !mover.Moving() {
				break
			}
			srv.TickPositions()
		}
		if at := mover.Position(); at != dest {
			t.Fatalf("swim toward %+v stopped at %+v, short of %+v", click, at, dest)
		}
		return dest
	}

	// 40 under the ramp floor, which is at -5272 there.
	ramp := location.Location{X: -41551, Y: 207700, Z: -5312}
	if dest, want := swimTo(ramp), (location.Location{X: ramp.X, Y: ramp.Y, Z: -5272}); dest != want {
		t.Fatalf("click under the ramp at %+v swims to %+v, want the ramp floor %+v", ramp, dest, want)
	}
	corridor := location.Location{X: -41568, Y: 208600, Z: -5080}
	if dest := swimTo(corridor); dest != corridor {
		t.Fatalf("click on the corridor at %+v swims to %+v, want the corridor", corridor, dest)
	}
	if character.InWater() {
		t.Fatal("on the corridor: character still in the water")
	}
}
