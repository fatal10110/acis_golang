package xml

import (
	"fmt"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/zone"
	sharedxml "github.com/fatal10110/acis_golang/shared/data/xml"
)

// LoadZones is sharedxml.LoadZones with each zone given the rules of its
// kind.
func LoadZones(dir string) (*zone.Index, error) {
	definitions, err := sharedxml.LoadZones(dir)
	if err != nil {
		return nil, err
	}
	index, err := zone.NewIndexOf(definitions)
	if err != nil {
		return nil, fmt.Errorf("xml: %w", err)
	}
	return index, nil
}
