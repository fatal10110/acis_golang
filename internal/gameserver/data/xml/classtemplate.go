package xml

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	sharedxml "github.com/fatal10110/acis_golang/shared/data/xml"
)

// LoadPlayerTemplates is sharedxml.LoadPlayerTemplates: an unreadable class
// file is skipped without a log line.
func LoadPlayerTemplates(dir string) (*player.TemplateTable, error) {
	return sharedxml.LoadPlayerTemplates(dir)
}
