// Package move models a creature's requested movement state.
package move

import (
	"github.com/fatal10110/acis_golang/shared/geo/dynamic"
	"github.com/fatal10110/acis_golang/shared/geo/engine"
	"github.com/fatal10110/acis_golang/shared/geo/pathfind"
	"github.com/fatal10110/acis_golang/shared/model/location"
)

// Geo supplies the terrain and pathfinding queries movement resolution needs.
//
// Each method returns a single tier of the 3-tier route resolution a move
// request applies: a straight-line reachability gate (CanMove), a routed
// search to step around obstacles (FindPath), and a partial-progress last
// reachable point when neither succeeds (ValidLocation). A swimming or
// flying player resolves through the fly queries instead: a straight 3D
// corridor oheight tall (CanFly) and the last point of it a flier reaches
// (ValidFlyLocation), with no routed search.
type Geo interface {
	CanMove(ox, oy, oz, tx, ty, tz int) bool
	Height(x, y, z int) int16
	FindPath(origin, target location.Location) (waypoints []location.Location, ok bool)
	ValidLocation(ox, oy, oz, tx, ty, tz int) location.Location
	CanFly(ox, oy, oz int, oheight float64, tx, ty, tz int) bool
	ValidFlyLocation(ox, oy, oz int, oheight float64, tx, ty, tz int) location.Location
	// Walkable reports whether the exact point is open geodata in every
	// direction (a 3x3 cell block, not just the point itself), the check
	// Territory-random spawn placement retries against.
	Walkable(x, y, z int) bool
}

// pathIntoFinder is a Geo whose routed search writes into caller-owned
// storage instead of allocating its result. CreatureMove uses it when its
// Geo offers it, and copies a plain FindPath result otherwise.
type pathIntoFinder interface {
	FindPathInto(dst []location.Location, origin, target location.Location) ([]location.Location, bool)
}

var _ pathIntoFinder = EngineGeo{}

// floorFinder is a Geo that tells whether a cell has a layer at or below a
// height: a swimming player's targets and steps stay over one. A Geo without
// it puts no floor under a swimmer.
type floorFinder interface {
	HasLayerAtOrBelow(x, y, z int) bool
}

var _ floorFinder = EngineGeo{}

// tracedPathFinder is a Geo whose routed search can record the shapes it
// draws, the search a mover whose paths are debugged runs.
type tracedPathFinder interface {
	FindPathTraced(origin, target location.Location, tr *engine.Trace) ([]location.Location, bool)
}

var _ tracedPathFinder = EngineGeo{}

// versionedGeo is a Geo whose routed search answers from its endpoints and
// its geodata alone, and which numbers the states of that geodata (see
// engine.Engine.Generation). A mover remembers a search that found no route
// only on such a Geo.
type versionedGeo interface {
	Generation() uint64
}

var _ versionedGeo = EngineGeo{}

// EngineGeo wires a geodata engine and a pathfinder to the Geo interface used
// by CreatureMove. The pathfinder may be nil, in which case FindPath always
// reports no route, leaving the engine's straight-line CanMove and the
// ValidLocation fallback to resolve moves alone.
type EngineGeo struct {
	Engine *engine.Engine
	Finder *pathfind.Finder
}

// NewGeo builds the Geo view over engine e and finder f. f may be nil.
func NewGeo(e *engine.Engine, f *pathfind.Finder) EngineGeo {
	return EngineGeo{Engine: e, Finder: f}
}

func (g EngineGeo) CanMove(ox, oy, oz, tx, ty, tz int) bool {
	return g.Engine.CanMove(ox, oy, oz, tx, ty, tz)
}

func (g EngineGeo) Height(x, y, z int) int16 {
	return g.Engine.Height(x, y, z)
}

func (g EngineGeo) FindPath(origin, target location.Location) ([]location.Location, bool) {
	return g.FindPathInto(nil, origin, target)
}

// FindPathInto is FindPath writing the route into dst's storage, which the
// caller owns; EngineGeo is shared by every mover and keeps no buffer.
func (g EngineGeo) FindPathInto(dst []location.Location, origin, target location.Location) ([]location.Location, bool) {
	if g.Finder == nil {
		return dst[:0], false
	}
	path, _, ok := g.Finder.FindInto(dst, origin, target)
	return path, ok
}

// FindPathTraced is FindPath recording the shapes the search draws into tr.
func (g EngineGeo) FindPathTraced(origin, target location.Location, tr *engine.Trace) ([]location.Location, bool) {
	if g.Finder == nil {
		return nil, false
	}
	return g.Finder.FindTraced(origin, target, tr)
}

// Generation is the engine's geodata state number. The finder's options are
// fixed, so nothing else changes what a search of the same endpoints answers.
func (g EngineGeo) Generation() uint64 {
	return g.Engine.Generation()
}

func (g EngineGeo) ValidLocation(ox, oy, oz, tx, ty, tz int) location.Location {
	return g.Engine.ValidLocation(ox, oy, oz, tx, ty, tz)
}

func (g EngineGeo) CanFly(ox, oy, oz int, oheight float64, tx, ty, tz int) bool {
	return g.Engine.CanFly(ox, oy, oz, oheight, tx, ty, tz)
}

func (g EngineGeo) ValidFlyLocation(ox, oy, oz int, oheight float64, tx, ty, tz int) location.Location {
	return g.Engine.ValidFlyLocation(ox, oy, oz, oheight, tx, ty, tz)
}

func (g EngineGeo) HasLayerAtOrBelow(x, y, z int) bool {
	return g.Engine.HasLayerAtOrBelow(x, y, z)
}

func (g EngineGeo) Walkable(x, y, z int) bool {
	return g.Engine.CanMoveAround(x, y, z)
}

// CanSeeActor reports actor-to-actor line of sight, the query a player's or
// summon's sight checks take from the movement geo they are handed.
func (g EngineGeo) CanSeeActor(ox, oy, oz int, oCollisionHeight float64, tx, ty, tz int, tCollisionHeight float64) bool {
	return g.Engine.CanSeeActor(ox, oy, oz, oCollisionHeight, tx, ty, tz, tCollisionHeight)
}

// CanSeeActorIgnoring is CanSeeActor leaving ignore, the target's own
// geodata object, out of the query.
func (g EngineGeo) CanSeeActorIgnoring(ox, oy, oz int, oCollisionHeight float64, tx, ty, tz int, tCollisionHeight float64, ignore dynamic.Object) bool {
	return g.Engine.CanSeeActorIgnoring(ox, oy, oz, oCollisionHeight, tx, ty, tz, tCollisionHeight, ignore)
}
