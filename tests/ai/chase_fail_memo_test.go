package ai

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/move"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/geo/block"
	"github.com/fatal10110/acis_golang/shared/geo/dynamic"
	"github.com/fatal10110/acis_golang/shared/geo/engine"
	"github.com/fatal10110/acis_golang/shared/geo/pathfind"
	"github.com/fatal10110/acis_golang/shared/model/location"
)

// searchCounter is the production movement geo, counting the routed searches
// that reach the finder.
type searchCounter struct {
	move.EngineGeo
	searches *atomic.Int32
}

func (g searchCounter) FindPathInto(dst []location.Location, origin, target location.Location) ([]location.Location, bool) {
	g.searches.Add(1)
	return g.EngineGeo.FindPathInto(dst, origin, target)
}

// wallGeoObject blocks the cells of a square of side size, centered on the
// cell of at, that wall picks by their offset from that center.
func wallGeoObject(at location.Location, size int, wall func(dx, dy int) bool) dynamic.Object {
	inside := make([][]bool, size)
	for x := range inside {
		inside[x] = make([]bool, size)
		for y := range inside[x] {
			inside[x][y] = wall(x-size/2, y-size/2)
		}
	}
	return dynamic.NewObject(engine.GeoX(at.X)-size/2, engine.GeoY(at.Y)-size/2, at.Z, 32, dynamic.CalculateGeoObject(inside))
}

// TestStuckMonsterChasesOnceItsWayOpens pins the offensive follow of a
// monster whose target stands in a closed room: every follow interval sends
// it the same walk up to the wall without searching the same way again, and
// the first one after a door of the room opens searches and walks it in.
func TestStuckMonsterChasesOnceItsWayOpens(t *testing.T) {
	t.Parallel()
	const room = 6 // cells from the player to the walls
	srv, at := bootFolkDesires(t, nil)
	needsDrivenClock(t, srv)
	player := characterOf(t, srv)

	builder := block.NewRegionBuilder()
	for i := range block.RegionBlockCount {
		builder.SetFlat(i, int16(at.Z))
	}
	region := builder.Build()
	e := engine.New()
	// The player stands on a corner of geodata regions.
	for _, dx := range []int{-engine.TileSize / 2, engine.TileSize / 2} {
		for _, dy := range []int{-engine.TileSize / 2, engine.TileSize / 2} {
			if err := e.SetRegion(engine.TileXMin+(at.X+dx-engine.WorldXMin)/engine.TileSize,
				engine.TileYMin+(at.Y+dy-engine.WorldYMin)/engine.TileSize, region); err != nil {
				t.Fatalf("set region: %v", err)
			}
		}
	}
	ring := func(dx, dy int) bool { return max(dx, -dx, dy, -dy) == room }
	// The doorway faces north, off the monster's straight line, so only a
	// search finds the way in.
	doorway := func(dx, dy int) bool { return dx == 0 && dy == -room }
	e.AddObject(wallGeoObject(at, 2*room+3, func(dx, dy int) bool { return ring(dx, dy) && !doorway(dx, dy) }))
	door := wallGeoObject(at, 2*room+3, doorway)
	e.AddObject(door)

	var searches atomic.Int32
	geo := searchCounter{move.EngineGeo{Engine: e, Finder: pathfind.New(e, pathfind.DefaultOptions())}, &searches}
	home := location.Location{X: at.X - 400, Y: at.Y, Z: at.Z}
	monster := srv.SpawnMovingHostileNPCAtGeo(t, "Monster", home, home, geo)
	srv.Settle(t)
	srv.ReadQueued(t, srv.Client)

	walks := 0
	pass := func(d time.Duration) {
		t.Helper()
		for passed := time.Duration(0); passed < d; passed += 100 * time.Millisecond {
			srv.Advance(t, 100*time.Millisecond)
			// The position updates run the offensive follow task.
			srv.TickPositions()
			walks += len(framesOf(srv.ReadQueued(t, srv.Client), serverpackets.OpcodeMoveToLocation, monster.ObjectID()))
		}
	}
	outside := func() bool {
		x, y, _ := monster.Position()
		return max(x-at.X, at.X-x, y-at.Y, at.Y-y) > room*16
	}
	if !monster.Queue().Post(func() { monster.AddAttackDesire(player, 50) }) {
		t.Fatal("the monster's queue is closed")
	}
	srv.Settle(t)
	// The walk up to the wall takes about three seconds.
	pass(5 * time.Second)

	stuck, sent, failed := searches.Load(), walks, monster.GeoPathFailCount()
	if stuck == 0 || !outside() {
		t.Fatalf("searches = %d, outside = %v; want a monster stopped at the wall", stuck, outside())
	}
	pass(2 * time.Second)
	if got := searches.Load(); got != stuck {
		t.Fatalf("searches = %d after four more follow intervals, want still %d", got, stuck)
	}
	if walks-sent < 3 {
		t.Fatalf("walks sent over four follow intervals = %d, want one each", walks-sent)
	}
	if got := monster.GeoPathFailCount(); got <= failed {
		t.Fatalf("GeoPathFailCount() = %d, want it still counting up from %d", got, failed)
	}

	e.RemoveObject(door)
	pass(8 * time.Second)
	if searches.Load() == stuck {
		t.Fatal("no search after the door opened")
	}
	if outside() {
		x, y, z := monster.Position()
		t.Fatalf("monster at (%d, %d, %d) after the door opened, want in the room around %+v", x, y, z, at)
	}
}
