package xml

import (
	sharedxml "github.com/fatal10110/acis_golang/shared/data/xml"
	"github.com/fatal10110/acis_golang/shared/model/restart"
)

// LoadRestartPoints is sharedxml.LoadRestartPoints.
func LoadRestartPoints(path string) (*restart.Table, error) {
	return sharedxml.LoadRestartPoints(path)
}
