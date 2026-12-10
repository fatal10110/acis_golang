package engine

import (
	"fmt"

	"github.com/fatal10110/acis_golang/internal/gameserver/geo/dynamic"
	"github.com/fatal10110/acis_golang/shared/geo/block"
)

// OracleCell formats what the layer lookups answer for one geodata cell at
// worldZ, not seeing ignore's changes: the nearest layer, the layer at or
// below, and the layer above, each as height/NSWE. With nothing ignored it
// answers through the exported lookups.
func OracleCell(e *Engine, geoX, geoY, worldZ int, ignore dynamic.Object) string {
	b := e.blockAtGeo(geoX, geoY)
	x, y := localCell(geoX), localCell(geoY)
	layer := func(index int, cell block.Cell) string {
		if index == -1 {
			return "none"
		}
		return fmt.Sprintf("%d/%d", cell.Height, cell.NSWE)
	}
	height, nswe := e.HeightNearest(geoX, geoY, worldZ), e.NSWENearest(geoX, geoY, worldZ)
	if ignore != nil && b.dyn != nil {
		height, nswe = b.dyn.HeightNearestIgnore(x, y, int32(worldZ), ignore), b.dyn.NSWENearestIgnore(x, y, int32(worldZ), ignore)
	}
	belowIndex, below := b.belowCell(x, y, int32(worldZ), ignore)
	if ignore == nil {
		h, n, ok := e.NodeBelow(geoX, geoY, worldZ)
		belowIndex, below = -1, block.Cell{Height: h, NSWE: n}
		if ok {
			belowIndex = 0
		}
	}
	aboveIndex, above := b.aboveCell(x, y, int32(worldZ), ignore)
	return fmt.Sprintf("near=%d/%d below=%s above=%s", height, nswe, layer(belowIndex, below), layer(aboveIndex, above))
}
