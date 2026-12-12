package xml

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	sharedxml "github.com/fatal10110/acis_golang/shared/data/xml"
)

// LoadPlayerLevels is sharedxml.LoadPlayerLevels.
func LoadPlayerLevels(path string) (*player.LevelTable, error) {
	return sharedxml.LoadPlayerLevels(path)
}
