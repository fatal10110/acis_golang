package move

import (
	"fmt"
	"slices"
	"testing"

	"github.com/fatal10110/acis_golang/shared/geo/block"
	"github.com/fatal10110/acis_golang/shared/geo/dynamic"
	"github.com/fatal10110/acis_golang/shared/geo/engine"
	"github.com/fatal10110/acis_golang/shared/geo/pathfind"
	"github.com/fatal10110/acis_golang/shared/model/location"
)

// countingGeo is EngineGeo counting the routed searches that reach the
// finder.
type countingGeo struct {
	EngineGeo
	searches *int
}

func (g countingGeo) FindPathInto(dst []location.Location, origin, target location.Location) ([]location.Location, bool) {
	*g.searches++
	return g.EngineGeo.FindPathInto(dst, origin, target)
}

func (g countingGeo) FindPathTraced(origin, target location.Location, tr *engine.Trace) ([]location.Location, bool) {
	*g.searches++
	return g.EngineGeo.FindPathTraced(origin, target, tr)
}

// unmemoizedGeo hides the engine's change counter, so every routed search
// runs.
type unmemoizedGeo struct{ Geo }

var (
	roomTarget  = cellAt(5, 5)
	roomChaseAt = cellAt(1, 1)
)

// roomEngine is one flat block with a walled room around roomTarget, whose
// only opening is the cell west of it, and the door that closes the opening.
func roomEngine(t testing.TB) (*engine.Engine, dynamic.Object) {
	t.Helper()

	inside := make([][]bool, block.CellsX)
	for x := range inside {
		inside[x] = make([]bool, block.CellsY)
		for y := range inside[x] {
			wall := max(x-5, 5-x) <= 1 && max(y-5, 5-y) <= 1
			inside[x][y] = wall && !(x == 5 && y == 5) && !(x == 4 && y == 5)
		}
	}
	nswe := dynamic.CalculateGeoObject(inside)
	var cells [block.CellCount]block.Cell
	for x := range block.CellsX {
		for y := range block.CellsY {
			cells[x*block.CellsY+y] = block.Cell{NSWE: nswe[x][y]}
		}
	}
	region, err := block.NewRegionFromBlocks([]block.Block{block.NewComplex(cells)})
	if err != nil {
		t.Fatal(err)
	}
	e := engine.New()
	if err := e.SetRegion(engine.TileXMin, engine.TileYMin, region); err != nil {
		t.Fatal(err)
	}
	door := dynamic.NewObject(3, 4, 0, 32, dynamic.CalculateGeoObject([][]bool{
		{false, false, false},
		{false, true, false},
		{false, false, false},
	}))
	return e, door
}

// stuckChaser returns a mover already standing where its refused chase of
// roomTarget ends, so every further request repeats the same one.
func stuckChaser(t testing.TB, e *engine.Engine, geo Geo) *CreatureMove {
	t.Helper()
	at := e.ValidLocation(roomChaseAt.X, roomChaseAt.Y, 0, roomTarget.X, roomTarget.Y, 0)
	if again := e.ValidLocation(at.X, at.Y, at.Z, roomTarget.X, roomTarget.Y, 0); again != at {
		t.Fatalf("fixture: fallback from %+v = %+v, want it to stay", at, again)
	}
	mover, err := NewCreatureMove(at, 160, geo, WithQueue(newMoveClock().q))
	if err != nil {
		t.Fatal(err)
	}
	return mover
}

func chase(t testing.TB, mover *CreatureMove, at location.Location) pathFindResult {
	t.Helper()
	_, outcome, err := mover.ChasePawnWithPathOutcome(&followTarget{x: at.X, y: at.Y, z: at.Z}, 40)
	if err != nil {
		t.Fatal(err)
	}
	return outcome
}

func newCountedChaser(t testing.TB) (*CreatureMove, *engine.Engine, dynamic.Object, *int) {
	t.Helper()
	e, door := roomEngine(t)
	e.AddObject(door)
	searches := new(int)
	geo := countingGeo{EngineGeo{Engine: e, Finder: pathfind.New(e, pathfind.DefaultOptions())}, searches}
	return stuckChaser(t, e, geo), e, door, searches
}

func TestStuckChaserSearchesOnceForIdenticalRetries(t *testing.T) {
	mover, _, _, searches := newCountedChaser(t)
	for i := range 5 {
		if outcome := chase(t, mover, roomTarget); outcome != pathFailed {
			t.Fatalf("retry %d outcome = %v, want failed", i, outcome)
		}
	}
	if *searches != 1 {
		t.Fatalf("searches = %d for 5 identical requests, want 1", *searches)
	}
	// Another point of the target's cell resolves to the same search.
	chase(t, mover, location.Location{X: roomTarget.X + 3, Y: roomTarget.Y - 3})
	if *searches != 1 {
		t.Fatalf("searches = %d after the target moved within its cell, want 1", *searches)
	}
}

func TestStuckChaserSearchesAgain(t *testing.T) {
	tests := []struct {
		name   string
		change func(*CreatureMove) location.Location
	}{
		{"target on another cell", func(*CreatureMove) location.Location { return cellAt(6, 5) }},
		{"target at another height", func(*CreatureMove) location.Location {
			return location.Location{X: roomTarget.X, Y: roomTarget.Y, Z: 8}
		}},
		{"mover on another cell", func(m *CreatureMove) location.Location {
			m.SetPosition(cellAt(1, 2))
			return roomTarget
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mover, _, _, searches := newCountedChaser(t)
			chase(t, mover, roomTarget)
			target := tt.change(mover)
			chase(t, mover, target)
			chase(t, mover, target)
			if *searches != 2 {
				t.Fatalf("searches = %d, want 2", *searches)
			}
		})
	}
}

func TestOpeningADoorMakesAStuckChaserSearchAgain(t *testing.T) {
	mover, e, door, searches := newCountedChaser(t)
	at := mover.Position()
	chase(t, mover, roomTarget)
	chase(t, mover, roomTarget)

	e.RemoveObject(door)
	if outcome := chase(t, mover, roomTarget); outcome != pathRouted {
		t.Fatalf("outcome with the door open = %v, want routed", outcome)
	}

	e.AddObject(door)
	mover.SetPosition(at)
	for range 3 {
		if outcome := chase(t, mover, roomTarget); outcome != pathFailed {
			t.Fatalf("outcome with the door closed again = %v, want failed", outcome)
		}
	}
	if *searches != 3 {
		t.Fatalf("searches = %d, want 3: closed, open, closed again", *searches)
	}
}

func TestTracedSearchAlwaysRuns(t *testing.T) {
	mover, _, _, searches := newCountedChaser(t)
	chase(t, mover, roomTarget)
	mover.ToggleDebug(true)
	chase(t, mover, roomTarget)
	chase(t, mover, roomTarget)
	if *searches != 3 {
		t.Fatalf("searches = %d, want every traced one to run", *searches)
	}
}

// recoveryChaser is a chaser that records its geopath fail streak.
type recoveryChaser struct {
	chaseSelf
	fails int
	log   []string
}

func (s *recoveryChaser) GeoPathFailCount() int { return s.fails }
func (s *recoveryChaser) ResetGeoPathFailCount() {
	s.fails = 0
	s.log = append(s.log, "reset")
}

func (s *recoveryChaser) AddGeoPathFailCount() {
	s.fails++
	s.log = append(s.log, fmt.Sprintf("fail %d", s.fails))
}
func (s *recoveryChaser) TeleportTo(location.Location) { s.log = append(s.log, "teleport") }

// A chaser that skips repeated searches does everything one that runs them
// all does: the same moves, routes and geopath fail streak.
func TestSkippedSearchMatchesARunOne(t *testing.T) {
	run := func(wrap func(EngineGeo) Geo) []string {
		e, door := roomEngine(t)
		e.AddObject(door)
		geo := wrap(EngineGeo{Engine: e, Finder: pathfind.New(e, pathfind.DefaultOptions())})
		self := &recoveryChaser{}
		mover := stuckChaser(t, e, geo)
		at := mover.Position()
		controller, err := NewController(mover, self, &eventLog{}, nil)
		if err != nil {
			t.Fatal(err)
		}
		var trace []string
		step := func(target location.Location) {
			mover.SetPosition(at)
			before := len(self.moves)
			following, err := controller.MaybeStartOffensiveFollow(&followTarget{x: target.X, y: target.Y}, 0)
			var route []location.Location
			if mover.rs != nil {
				route = slices.Clone(mover.rs.waypoints)
			}
			trace = append(trace, fmt.Sprintf("%v %v moves=%+v route=%+v %v", following, err, self.moves[before:], route, self.log))
		}
		for _, open := range []bool{false, true, false} {
			if open {
				e.RemoveObject(door)
			} else {
				e.AddObject(door)
			}
			for _, target := range []location.Location{roomTarget, roomTarget, cellAt(6, 5), cellAt(6, 5), roomTarget} {
				step(target)
			}
		}
		return trace
	}

	want := run(func(g EngineGeo) Geo { return unmemoizedGeo{g} })
	got := run(func(g EngineGeo) Geo { return g })
	if len(want) != 15 {
		t.Fatalf("fixture: %d steps, want 15", len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("step %d\n got %s\nwant %s", i, got[i], want[i])
		}
	}
}

// BenchmarkStuckChase is one follow interval of a chaser cut off from its
// target by a wall too long to search around: each search runs to the
// finder's iteration limit.
func BenchmarkStuckChase(b *testing.B) {
	var wall [block.CellCount]block.Cell
	for x := range block.CellsX {
		for y := range block.CellsY {
			nswe := block.AllDirections
			switch x {
			case 2:
				nswe &^= block.East
			case 3:
				nswe = block.NoDirections
			case 4:
				nswe &^= block.West
			}
			wall[x*block.CellsY+y] = block.Cell{NSWE: nswe}
		}
	}
	builder := block.NewRegionBuilder()
	for i := range block.RegionBlockCount {
		builder.SetFlat(i, 0)
		if i/block.RegionBlocksY == 1 {
			builder.SetComplex(i, wall)
		}
	}
	e := engine.New()
	if err := e.SetRegion(engine.TileXMin, engine.TileYMin, builder.Build()); err != nil {
		b.Fatal(err)
	}
	// The wall is the fourth cell column of the region's second block
	// column, geodata x 11; the chaser stands against it.
	at, target := cellAt(10, 1000), cellAt(20, 1000)

	for _, bm := range []struct {
		name string
		wrap func(EngineGeo) Geo
	}{
		{"searched", func(g EngineGeo) Geo { return unmemoizedGeo{g} }},
		{"remembered", func(g EngineGeo) Geo { return g }},
	} {
		b.Run(bm.name, func(b *testing.B) {
			geo := bm.wrap(EngineGeo{Engine: e, Finder: pathfind.New(e, pathfind.DefaultOptions())})
			mover, err := NewCreatureMove(at, 160, geo, WithQueue(newMoveClock().q))
			if err != nil {
				b.Fatal(err)
			}
			pawn := &followTarget{x: target.X, y: target.Y}
			b.ReportAllocs()
			for b.Loop() {
				if _, outcome, err := mover.ChasePawnWithPathOutcome(pawn, 40); err != nil || outcome != pathFailed {
					b.Fatalf("chase = %v, %v", outcome, err)
				}
			}
		})
	}
}
