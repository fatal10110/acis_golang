package xml

import (
	sharedxml "github.com/fatal10110/acis_golang/shared/data/xml"
	"github.com/fatal10110/acis_golang/shared/model/actor/player"
)

// LoadPlayerTemplates is sharedxml.LoadPlayerTemplates: an unreadable class
// file is skipped without a log line.
func LoadPlayerTemplates(dir string) (*player.TemplateTable, error) {
	return sharedxml.LoadPlayerTemplates(dir)
}
