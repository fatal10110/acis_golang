package engine

import (
	"math"

	"github.com/fatal10110/acis_golang/shared/geo/block"
	"github.com/fatal10110/acis_golang/shared/geo/dynamic"
)

// CanMove reports whether a walker standing at (ox,oy,oz) reaches
// (tx,ty,tz) on a straight line over the ground.
func (e *Engine) CanMove(ox, oy, oz, tx, ty, tz int) bool {
	return e.CanMoveTraced(ox, oy, oz, tx, ty, tz, nil)
}

// CanMoveTraced is CanMove recording into tr both endpoint cells in blue,
// each border crossed with the cell left in green, and the cell the walk
// stops on in red.
func (e *Engine) CanMoveTraced(ox, oy, oz, tx, ty, tz int, tr *Trace) bool {
	if OutOfWorld(tx, ty) {
		return false
	}

	gox := GeoX(ox)
	goy := GeoY(oy)
	goz := int(e.heightNearest(gox, goy, oz))
	gtx := GeoX(tx)
	gty := GeoY(ty)

	if gox == gtx && goy == gty {
		return goz == int(e.Height(tx, ty, tz))
	}

	nswe := e.nsweNearest(gox, goy, goz)
	m := float64(ty-oy) / float64(tx-ox)
	dir := moveDirectionFor(gtx-gox, gty-goy)
	gridX := alignCell(ox)
	gridY := alignCell(oy)
	tr.cellSquare(TraceBlue, gridX, gridY, goz+1)
	tr.cellSquare(TraceBlue, alignCell(tx), alignCell(ty), tz)

	nx := gox
	ny := goy
	for gox != gtx || goy != gty {
		checkX := gridX + dir.offsetX
		checkY := int(float64(oy) + float64(m*float64(checkX-ox)))

		step := dir.dirY
		if dir.stepX != 0 && GeoY(checkY) == goy {
			tr.border(dir, true, checkX, checkY, goz)
			tr.cellSquare(TraceGreen, gridX, gridY, goz)
			gridX += dir.stepX
			nx += dir.signumX
			step = dir.dirX
		} else {
			if tr != nil {
				checkY = gridY + dir.offsetY
				checkX = min(max(int(float64(ox)+float64(checkY-oy)/m), gridX), gridX+block.CellSize-1)
				tr.border(dir, false, checkX, checkY, goz)
				tr.cellSquare(TraceGreen, gridX, gridY, goz)
			}
			gridY += dir.stepY
			ny += dir.signumY
		}

		if !nswe.Allows(step) {
			tr.cellSquare(TraceRed, gridX, gridY, goz)
			return false
		}

		next := e.blockAtGeo(nx, ny)
		layer, cell := next.belowCell(localCell(nx), localCell(ny), int32(goz+block.CellIgnoreHeight), nil)
		if layer == -1 {
			tr.cellSquare(TraceRed, gridX, gridY, goz)
			return false
		}

		gox = nx
		goy = ny
		goz = int(cell.Height)
		nswe = cell.NSWE
	}

	return goz == int(e.Height(tx, ty, tz))
}

// CanMoveAround reports whether the 3x3 geodata cell block centered on the
// world position is fully open in every direction: a single point can sit on
// open ground yet still
// be enclosed by blocked edges on every side, so a walkability check must
// look at the surrounding cells rather than the cell alone.
func (e *Engine) CanMoveAround(worldX, worldY, worldZ int) bool {
	geoX := GeoX(worldX)
	geoY := GeoY(worldY)

	for ix := -1; ix <= 1; ix++ {
		for iy := -1; iy <= 1; iy++ {
			if e.nsweNearest(geoX+ix, geoY+iy, worldZ) != block.AllDirections {
				return false
			}
		}
	}

	return true
}

// CanSee reports whether the two world positions share mutual line of sight.
func (e *Engine) CanSee(ox, oy, oz, tx, ty, tz int) bool {
	return e.CanSeeWithHeights(ox, oy, oz, 0, tx, ty, tz, 0)
}

// CanSeeWithHeights reports whether the two world positions share mutual line of sight
// when each endpoint is elevated by the given collision height.
func (e *Engine) CanSeeWithHeights(ox, oy, oz int, oheight float64, tx, ty, tz int, theight float64) bool {
	return e.CanSeeWithHeightsIgnoring(ox, oy, oz, oheight, tx, ty, tz, theight, nil)
}

// CanSeeWithHeightsIgnoring reports mutual line of sight while ignoring one
// dynamic geodata object, such as the target door itself. A stand-in for
// a stored object ignores the object it stands for.
func (e *Engine) CanSeeWithHeightsIgnoring(ox, oy, oz int, oheight float64, tx, ty, tz int, theight float64, ignore dynamic.Object) bool {
	ignore = dynamic.Stored(ignore)
	return e.canSee(ox, oy, oz, oheight, tx, ty, tz, theight, ignore, nil) &&
		e.canSee(tx, ty, tz, theight, ox, oy, oz, oheight, ignore, nil)
}

// CanSeeOneWayTraced reports line of sight from (ox,oy,oz), oheight above
// it, to (tx,ty,tz), theight above it, one way only, ignoring ignore. It
// records into tr both endpoint cells in blue, each border crossed with the
// cell left in green, and where sight is lost in red.
func (e *Engine) CanSeeOneWayTraced(ox, oy, oz int, oheight float64, tx, ty, tz int, theight float64, ignore dynamic.Object, tr *Trace) bool {
	return e.canSee(ox, oy, oz, oheight, tx, ty, tz, theight, dynamic.Stored(ignore), tr)
}

// CanSeeActor reports whether two actors, each supplying its own collision
// height, share mutual line of sight. Collision heights are converted to
// eye height via SightHeight before the query.
func (e *Engine) CanSeeActor(ox, oy, oz int, oCollisionHeight float64, tx, ty, tz int, tCollisionHeight float64) bool {
	return e.CanSeeActorIgnoring(ox, oy, oz, oCollisionHeight, tx, ty, tz, tCollisionHeight, nil)
}

// CanSeeActorIgnoring is CanSeeActor with one dynamic geodata object left
// out of the query: a target that is itself such an object (a closed door)
// never blocks the sight line to itself.
func (e *Engine) CanSeeActorIgnoring(ox, oy, oz int, oCollisionHeight float64, tx, ty, tz int, tCollisionHeight float64, ignore dynamic.Object) bool {
	return e.CanSeeWithHeightsIgnoring(ox, oy, oz, e.SightHeight(oCollisionHeight), tx, ty, tz, e.SightHeight(tCollisionHeight), ignore)
}

// GeoX converts a world X coordinate to geodata X.
func GeoX(worldX int) int {
	return (worldX - WorldXMin) >> 4
}

// GeoY converts a world Y coordinate to geodata Y.
func GeoY(worldY int) int {
	return (worldY - WorldYMin) >> 4
}

// WorldX converts a geodata X coordinate to the world-space cell center.
func WorldX(geoX int) int {
	return (geoX << 4) + WorldXMin + 8
}

// WorldY converts a geodata Y coordinate to the world-space cell center.
func WorldY(geoY int) int {
	return (geoY << 4) + WorldYMin + 8
}

// OutOfWorld reports whether the world position lies outside the supported map.
func OutOfWorld(worldX, worldY int) bool {
	return worldX < WorldXMin || worldX > WorldXMax || worldY < WorldYMin || worldY > WorldYMax
}

func (e *Engine) canSee(ox, oy, oz int, oheight float64, tx, ty, tz int, theight float64, ignore dynamic.Object, tr *Trace) bool {
	if OutOfWorld(ox, oy) || OutOfWorld(tx, ty) {
		return false
	}

	gox := GeoX(ox)
	goy := GeoY(oy)
	gtx := GeoX(tx)
	gty := GeoY(ty)

	current := e.blockAtGeo(gox, goy)
	layer, cell := current.belowCell(localCell(gox), localCell(goy), int32(oz+block.CellHeight), ignore)
	if layer == -1 {
		return false
	}
	if gox == gtx && goy == gty {
		return layer == current.BelowIgnoring(localCell(gtx), localCell(gty), int32(tz+block.CellHeight), ignore)
	}

	groundZ := int(cell.Height)
	nswe := cell.NSWE
	dx := tx - ox
	dy := ty - oy
	m := float64(dy) / float64(dx)
	dz := float64(tz) + theight - (float64(oz) + oheight)
	// dx*dx+dy*dy is computed in 32-bit int before widening to float64, so a
	// segment longer than ~46340 units in one axis overflows and can hand
	// math.Sqrt a negative value (NaN) or a wrapped-around one. That silently
	// disables (or corrupts) the vertical obstacle check for the rest of the
	// cast, which is observable behavior — keep the 32-bit overflow here
	// instead of computing the true distance.
	mz := dz / math.Sqrt(float64(int32(dx)*int32(dx)+int32(dy)*int32(dy)))
	dir := moveDirectionFor(gtx-gox, gty-goy)
	gridX := alignCell(ox)
	gridY := alignCell(oy)
	tr.cellSquare(TraceBlue, gridX, gridY, groundZ+1)
	tr.cellSquare(TraceBlue, alignCell(tx), alignCell(ty), tz)

	for gox != gtx || goy != gty {
		checkX := gridX + dir.offsetX
		checkY := int(float64(oy) + float64(m*float64(checkX-ox)))

		step := dir.dirY
		if dir.stepX != 0 && GeoY(checkY) == goy {
			tr.border(dir, true, checkX, checkY, groundZ)
			tr.cellSquare(TraceGreen, gridX, gridY, groundZ)
			gridX += dir.stepX
			gox += dir.signumX
			step = dir.dirX
		} else {
			checkY = gridY + dir.offsetY
			checkX = min(max(int(float64(ox)+float64(checkY-oy)/m), gridX), gridX+block.CellSize-1)
			tr.border(dir, false, checkX, checkY, groundZ)
			tr.cellSquare(TraceGreen, gridX, gridY, groundZ)
			gridY += dir.stepY
			goy += dir.signumY
		}

		current = e.blockAtGeo(gox, goy)
		losZ := float64(oz) + oheight + float64(e.maxObstacleHeight)
		// Same 32-bit overflow as the dz/mz slope above: these deltas are
		// squared as int32 before math.Sqrt.
		stepDX := int32(checkX - ox)
		stepDY := int32(checkY - oy)
		losZ += float64(mz * math.Sqrt(float64(stepDX*stepDX+stepDY*stepDY)))

		if nswe.Allows(step) {
			layer, cell = current.belowCell(localCell(gox), localCell(goy), int32(groundZ+block.CellIgnoreHeight), ignore)
		} else {
			layer, cell = current.aboveCell(localCell(gox), localCell(goy), int32(groundZ-2*block.CellHeight), ignore)
		}
		if layer == -1 {
			tr.cellSquare(TraceRed, gridX, gridY, groundZ)
			return false
		}

		nextZ := int(cell.Height)
		if float64(nextZ) > losZ {
			tr.Point("", TraceRed, false, checkX, checkY, int(losZ))
			tr.cellSquare(TraceRed, gridX, gridY, nextZ)
			return false
		}

		groundZ = nextZ
		nswe = cell.NSWE
	}

	return true
}
