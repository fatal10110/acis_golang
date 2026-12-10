package engine

import "github.com/fatal10110/acis_golang/shared/geo/block"

// Static returns an engine over the same static regions and options with no
// dynamic object: every door open. It shares the regions, which are only read
// after boot, so it costs one region table. A caller whose answers must not
// depend on the door state, a client's precomputed reachability, reads it.
// Call it after the regions are set.
func (e *Engine) Static() *Engine {
	e.regionsMu.Lock()
	defer e.regionsMu.Unlock()
	return &Engine{regions: e.regions, maxObstacleHeight: e.maxObstacleHeight, partOfCharacterHeight: e.partOfCharacterHeight}
}

// AppendLayers appends the layers of the cell at geodata coordinates to dst,
// lowest first, as the queries see them now, closed doors included. It does
// not allocate when dst has room for block.MaxLayers. A cell without geodata
// has one open layer at height 0.
func (e *Engine) AppendLayers(dst []block.Cell, geoX, geoY int) []block.Cell {
	return e.blockAtGeo(geoX, geoY).AppendCells(dst, localCell(geoX), localCell(geoY))
}
