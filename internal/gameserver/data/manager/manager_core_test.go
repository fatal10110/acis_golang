package manager

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/data/xml"
	skilltarget "github.com/fatal10110/acis_golang/internal/gameserver/handler/target"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/grounditem"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/spawn"
	"github.com/fatal10110/acis_golang/internal/gameserver/task"
	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/rs/zerolog"
)

type sequentialIDs struct{ next int32 }

func (s *sequentialIDs) NextID() (int32, error) {
	s.next++
	return s.next, nil
}

type recordingGround struct {
	dropped []task.DropOptions
	items   []*grounditem.Item
}

func (r *recordingGround) Drop(ground *grounditem.Item, opts task.DropOptions) {
	r.items = append(r.items, ground)
	r.dropped = append(r.dropped, opts)
}

// fakeGeo is a move.Geo test double whose ValidLocation is the only method
// KillReward's scatter path relies on.
type fakeGeo struct {
	validAt func(ox, oy, oz, tx, ty, tz int) location.Location
}

func (f fakeGeo) CanMove(ox, oy, oz, tx, ty, tz int) bool { return true }
func (f fakeGeo) Height(x, y, z int) int16                { return int16(z) }
func (f fakeGeo) FindPath(origin, target location.Location) ([]location.Location, bool) {
	return nil, false
}

func (f fakeGeo) ValidLocation(ox, oy, oz, tx, ty, tz int) location.Location {
	if f.validAt != nil {
		return f.validAt(ox, oy, oz, tx, ty, tz)
	}
	return location.Location{X: tx, Y: ty, Z: tz}
}
func (f fakeGeo) Walkable(x, y, z int) bool { return true }

func (f fakeGeo) CanFly(ox, oy, oz int, _ float64, tx, ty, tz int) bool {
	return f.CanMove(ox, oy, oz, tx, ty, tz)
}

func (f fakeGeo) ValidFlyLocation(ox, oy, oz int, _ float64, tx, ty, tz int) location.Location {
	return f.ValidLocation(ox, oy, oz, tx, ty, tz)
}

// ---- from npcs_hostile_test.go ----
func TestCreatureActorRefSatisfiesTargetCreature(t *testing.T) {
	var _ skilltarget.Actor = (*creatureActorRef)(nil)
}

// ---- from npcs_territory_test.go ----
// constGeoZ.Height always returns the same z regardless of x, y, or the
// caller's average-z seed, so tests can isolate the Z-range-check logic
// from the geodata query itself.
type constGeoZ struct{ z int16 }

func (g constGeoZ) CanMove(int, int, int, int, int, int) bool { return true }
func (g constGeoZ) Height(int, int, int) int16                { return g.z }

func (g constGeoZ) CanFly(ox, oy, oz int, _ float64, tx, ty, tz int) bool {
	return g.CanMove(ox, oy, oz, tx, ty, tz)
}

func (g constGeoZ) ValidFlyLocation(ox, oy, oz int, _ float64, tx, ty, tz int) location.Location {
	return g.ValidLocation(ox, oy, oz, tx, ty, tz)
}

func (constGeoZ) FindPath(_, _ location.Location) ([]location.Location, bool) {
	return nil, false
}

func (constGeoZ) ValidLocation(ox, oy, oz, _, _, _ int) location.Location {
	return location.Location{X: ox, Y: oy, Z: oz}
}
func (constGeoZ) Walkable(int, int, int) bool { return true }

// TestRandomTerritoryPositionUsesMergedZRangeNotSubTerritoryOwnRange
// reproduces PR 552 review finding 1: a multi-territory maker's spawn-time
// Z check must validate against the merged min-of-mins/max-of-maxes Z range
// (SpawnManager.findTerritory, Territory.java's merged _minZ/_maxZ), not
// each sub-territory's own MinZ/MaxZ. Territory B's own range excludes the
// z the geo mock always returns, but the merged range (driven by A) includes
// it, so a fixed spawn-time Z check must still accept points landing in B.
func TestRandomTerritoryPositionUsesMergedZRangeNotSubTerritoryOwnRange(t *testing.T) {
	territoryA := mustTerritory(spawn.Territory{
		Name: "a", MinZ: 500, MaxZ: 500,
		Nodes: []spawn.Node{{X: 0, Y: 0}, {X: 100, Y: 0}, {X: 0, Y: 100}},
	})
	territoryB := mustTerritory(spawn.Territory{
		Name: "b", MinZ: -500, MaxZ: -500,
		Nodes: []spawn.Node{{X: 1000, Y: 0}, {X: 1100, Y: 0}, {X: 1000, Y: 100}},
	})
	maker := &spawn.Maker{Territories: []*spawn.Territory{territoryA, territoryB}}
	geo := constGeoZ{500}

	const trials = 2000
	inB := 0
	for i := 0; i < trials; i++ {
		pos, ok := randomTerritoryPosition(maker, geo)
		if !ok {
			t.Fatalf("randomTerritoryPosition() ok = false, want true")
		}
		if pos.Location.Z != 500 {
			t.Fatalf("randomTerritoryPosition() z = %d, want 500", pos.Location.Z)
		}
		if pos.Location.X >= 1000 {
			inB++
		}
	}

	// A and B have equal area, so an unbiased pick lands in B ~50% of the
	// time. Under the old per-territory Z check, B's own [-500,-500] never
	// accepts z=500, so B only survives via full-budget exhaustion
	// (probability ~0.5^10 ≈ 0.1%). The merged range accepts B immediately,
	// so a fixed implementation should land in B close to 50% of the time.
	if frac := float64(inB) / trials; frac < 0.20 {
		t.Fatalf("randomTerritoryPosition landed in territory B %.3f of the time, want >0.20 (old per-territory Z check would give ~0.001)", frac)
	}
}

// halfWalkableGeo models a territory whose geodata straddles walkable and
// unwalkable ground: every point with X < unwalkableMaxX is rejected, same
// as Territory.getRandomLocation's canMoveAround retry in the Java
// reference (aCis_gameserver Territory.java:138/193).
type halfWalkableGeo struct {
	unwalkableMaxX int
	walkableCalls  int
}

func (g *halfWalkableGeo) CanFly(ox, oy, oz int, _ float64, tx, ty, tz int) bool {
	return g.CanMove(ox, oy, oz, tx, ty, tz)
}

func (g *halfWalkableGeo) ValidFlyLocation(ox, oy, oz int, _ float64, tx, ty, tz int) location.Location {
	return g.ValidLocation(ox, oy, oz, tx, ty, tz)
}

func (halfWalkableGeo) CanMove(int, int, int, int, int, int) bool { return true }
func (halfWalkableGeo) Height(_, _, z int) int16                  { return int16(z) }
func (halfWalkableGeo) FindPath(_, _ location.Location) ([]location.Location, bool) {
	return nil, false
}

func (halfWalkableGeo) ValidLocation(ox, oy, oz, _, _, _ int) location.Location {
	return location.Location{X: ox, Y: oy, Z: oz}
}

func (g *halfWalkableGeo) Walkable(x, _, _ int) bool {
	g.walkableCalls++
	return x >= g.unwalkableMaxX
}

func squareTerritory(minX, minY, maxX, maxY int) *spawn.Territory {
	return mustTerritory(spawn.Territory{
		Name: "half-walkable",
		MinZ: -100,
		MaxZ: 100,
		Nodes: []spawn.Node{
			{X: minX, Y: minY},
			{X: maxX, Y: minY},
			{X: maxX, Y: maxY},
			{X: minX, Y: maxY},
		},
	})
}

// TestRandomTerritoryPosition_RetriesUnwalkablePoints regression-tests #1716:
// a candidate point that fails the walkability check must be retried within
// the sampler's 10-attempt budget (spawn.randomLocationAttempts, the
// reference's MAX_ITERATIONS) rather than accepted outright.
// The unwalkable band covers only a fifth of the territory's width, so the
// 10-attempt budget finds a walkable point with overwhelming probability;
// this asserts every returned placement over many runs lands on the
// walkable side.
func TestRandomTerritoryPosition_RetriesUnwalkablePoints(t *testing.T) {
	territory := squareTerritory(0, 0, 100, 100)
	maker := &spawn.Maker{Territories: []*spawn.Territory{territory}}
	geo := &halfWalkableGeo{unwalkableMaxX: 20}

	for i := 0; i < 300; i++ {
		pos, ok := randomTerritoryPosition(maker, geo)
		if !ok {
			t.Fatalf("run %d: randomTerritoryPosition returned ok=false", i)
		}
		if pos.Location.X < 20 {
			t.Fatalf("run %d: placed NPC at unwalkable X=%d, want >= 20", i, pos.Location.X)
		}
	}

	if geo.walkableCalls == 0 {
		t.Fatal("Walkable was never called; randomTerritoryPosition is not checking geodata")
	}
}

// TestRandomTerritoryPosition_FallsBackWhenNeverWalkable matches
// Territory.getRandomLocation's exhaustion behavior: when every candidate
// fails the walkability check, the last rolled position is still returned
// rather than failing placement outright.
func TestRandomTerritoryPosition_FallsBackWhenNeverWalkable(t *testing.T) {
	territory := squareTerritory(0, 0, 100, 100)
	maker := &spawn.Maker{Territories: []*spawn.Territory{territory}}
	geo := &halfWalkableGeo{unwalkableMaxX: 1000} // rejects every point

	pos, ok := randomTerritoryPosition(maker, geo)
	if !ok {
		t.Fatal("randomTerritoryPosition returned ok=false, want fallback position")
	}
	if pos.Location.X < 0 || pos.Location.X > 100 {
		t.Fatalf("fallback position X=%d outside territory bounds", pos.Location.X)
	}
	// Territory.getRandomLocation's MAX_ITERATIONS: ten failed draws, then
	// the last one is kept.
	if geo.walkableCalls != 10 {
		t.Fatalf("walkableCalls = %d, want 10 (one per attempt, all exhausted)", geo.walkableCalls)
	}
}

func triangleTerritory(name string, minZ, maxZ int, nodes ...spawn.Node) *spawn.Territory {
	return mustTerritory(spawn.Territory{Name: name, MinZ: minZ, MaxZ: maxZ, Nodes: nodes})
}

// TestRandomTerritoryPositionBansByMergedBannedZ covers #2160: the banned
// territory is merged like the spawn territory (min-of-mins / max-of-maxes
// Z, union of footprints). Banned A spans z 0..100 and banned B z 500..600,
// so a draw in A's footprint at z 550 is banned even though 550 is outside
// A's own range.
func TestRandomTerritoryPositionBansByMergedBannedZ(t *testing.T) {
	bannedA := triangleTerritory("ban_a", 0, 100, spawn.Node{X: 0, Y: 0}, spawn.Node{X: 100, Y: 0}, spawn.Node{X: 0, Y: 100})
	bannedB := triangleTerritory("ban_b", 500, 600, spawn.Node{X: 5000, Y: 5000}, spawn.Node{X: 5100, Y: 5000}, spawn.Node{X: 5000, Y: 5100})
	maker := &spawn.Maker{
		Territories: []*spawn.Territory{
			// Same footprint as banned A, plus an equal-size open triangle.
			triangleTerritory("in_ban", 0, 1000, spawn.Node{X: 0, Y: 0}, spawn.Node{X: 100, Y: 0}, spawn.Node{X: 0, Y: 100}),
			triangleTerritory("open", 0, 1000, spawn.Node{X: 1000, Y: 0}, spawn.Node{X: 1100, Y: 0}, spawn.Node{X: 1000, Y: 100}),
		},
		BannedTerritories: []*spawn.Territory{bannedA, bannedB},
	}
	probe := location.Location{X: 10, Y: 10, Z: 550}
	if !maker.ContainsBanned(probe) {
		t.Fatalf("ContainsBanned(%+v) = false, want true under the merged banned Z range", probe)
	}
	if bannedA.Contains(probe.X, probe.Y, probe.Z) || bannedB.Contains(probe.X, probe.Y, probe.Z) {
		t.Fatalf("probe %+v is inside a single banned member; it must only be banned by the merge", probe)
	}

	geo := constGeoZ{550}
	for i := 0; i < 500; i++ {
		pos, ok := randomTerritoryPosition(maker, geo)
		if !ok {
			t.Fatalf("run %d: randomTerritoryPosition ok = false", i)
		}
		if pos.Location.X < 1000 {
			t.Fatalf("run %d: placed at %+v inside the merged banned territory", i, pos.Location)
		}
	}
}

// TestRandomTerritoryPositionBannedDrawsSpendNoAttempts matches
// Territory.getRandomLocation(banned): a banned draw is redrawn without
// counting against the ten Z/geodata failures, so an all-unwalkable
// territory still reaches exactly ten Walkable checks before falling back.
func TestRandomTerritoryPositionBannedDrawsSpendNoAttempts(t *testing.T) {
	maker := &spawn.Maker{
		Territories: []*spawn.Territory{
			triangleTerritory("in_ban", -100, 100, spawn.Node{X: 0, Y: 0}, spawn.Node{X: 100, Y: 0}, spawn.Node{X: 0, Y: 100}),
			triangleTerritory("open", -100, 100, spawn.Node{X: 1000, Y: 0}, spawn.Node{X: 1100, Y: 0}, spawn.Node{X: 1000, Y: 100}),
		},
		BannedTerritories: []*spawn.Territory{
			triangleTerritory("ban", -100, 100, spawn.Node{X: 0, Y: 0}, spawn.Node{X: 100, Y: 0}, spawn.Node{X: 0, Y: 100}),
		},
	}
	for i := 0; i < 50; i++ {
		geo := &halfWalkableGeo{unwalkableMaxX: 1 << 20}
		if _, ok := randomTerritoryPosition(maker, geo); !ok {
			t.Fatalf("run %d: randomTerritoryPosition ok = false, want fallback position", i)
		}
		if geo.walkableCalls != 10 {
			t.Fatalf("run %d: walkableCalls = %d, want 10 (banned draws must not spend attempts)", i, geo.walkableCalls)
		}
	}
}

// ---- from spawns_test.go ----
func TestNewSpawnsCreatesMissingStateRows(t *testing.T) {
	dir := t.TempDir()
	writeSpawnFixture(t, filepath.Join(dir, "20_20.xml"), `
<list>
	<territory name="field" minZ="-10" maxZ="10">
		<node x="0" y="0"/>
		<node x="100" y="0"/>
		<node x="100" y="100"/>
		<node x="0" y="100"/>
	</territory>
	<npcmaker name="maker" territory="field" maximumNpcs="2">
		<npc id="1" total="1" dbName="existing"/>
		<npc id="2" total="1" dbName="missing"/>
		<npc id="3" total="1"/>
	</npcmaker>
</list>`)

	table, err := xml.LoadSpawnlist(dir, zerolog.Nop(), 1)
	if err != nil {
		t.Fatalf("LoadSpawnlist() unexpected error: %v", err)
	}

	existing := &spawn.State{Name: "existing", Status: spawn.StatusAlive, CurrentHP: 10}
	spawns := NewSpawns(table, map[string]*spawn.State{"existing": existing})

	if got, ok := spawns.State("existing"); !ok || got != *existing {
		t.Fatalf("State(existing) = %+v, %v; want the loaded row", got, ok)
	}
	missing, ok := spawns.State("missing")
	if !ok {
		t.Fatal("State(missing) = missing")
	}
	if missing.Status != spawn.StatusUninitialized {
		t.Fatalf("missing status = %d, want %d", missing.Status, spawn.StatusUninitialized)
	}
	if got, ok := spawns.State(""); ok || got != (spawn.State{}) {
		t.Fatalf("State(empty) = %+v, %v; want none", got, ok)
	}
	if got, want := spawns.StateCount(), 2; got != want {
		t.Fatalf("StateCount() = %d, want %d", got, want)
	}
}

func writeSpawnFixture(t *testing.T, path, body string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(`<?xml version="1.0" encoding="utf-8"?>`+body), 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
}

// mustTerritory builds tr's shape the way the spawnlist loader does.
func mustTerritory(tr spawn.Territory) *spawn.Territory {
	built, err := spawn.NewTerritory(tr.Name, tr.MinZ, tr.MaxZ, tr.Nodes)
	if err != nil {
		panic(err)
	}
	return built
}
