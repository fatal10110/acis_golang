package xml

import (
	sharedxml "github.com/fatal10110/acis_golang/shared/data/xml"
	"github.com/fatal10110/acis_golang/shared/model/actor/player"
)

// LoadPlayerLevels is sharedxml.LoadPlayerLevels.
func LoadPlayerLevels(path string) (*player.LevelTable, error) {
	return sharedxml.LoadPlayerLevels(path)
}
