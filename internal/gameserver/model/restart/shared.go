package restart

import (
	sharedrestart "github.com/fatal10110/acis_golang/shared/model/restart"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/shared/model/location"
)

// The restart data types live in shared/model/restart; these are them under
// the server's import path.
type (
	// Area is sharedrestart.Area.
	Area = sharedrestart.Area
	// Point is sharedrestart.Point.
	Point = sharedrestart.Point
	// Table is sharedrestart.Table.
	Table = sharedrestart.Table
)

// NewArea is sharedrestart.NewArea.
func NewArea(nodes []location.Point, minZ, maxZ int, restrictions map[player.Race]string) (Area, error) {
	return sharedrestart.NewArea(nodes, minZ, maxZ, restrictions)
}
