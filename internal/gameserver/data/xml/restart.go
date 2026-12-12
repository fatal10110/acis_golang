package xml

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/model/restart"
	sharedxml "github.com/fatal10110/acis_golang/shared/data/xml"
)

// LoadRestartPoints is sharedxml.LoadRestartPoints.
func LoadRestartPoints(path string) (*restart.Table, error) {
	return sharedxml.LoadRestartPoints(path)
}
