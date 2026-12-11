package xml

import (
	sharedxml "github.com/fatal10110/acis_golang/shared/data/xml"
	"github.com/fatal10110/acis_golang/shared/model/item"
	"github.com/rs/zerolog"
)

// setElem is one <set name="..." val="..."/> attribute-style element.
type setElem struct {
	Name string `xml:"name,attr"`
	Val  string `xml:"val,attr"`
}

// LoadItemTemplates is sharedxml.LoadItemTemplates reporting to log: an
// item left out of the table is logged and skipped, and an item use
// condition that does not compile is logged and kept.
func LoadItemTemplates(dir string, log zerolog.Logger) (*item.Table, error) {
	table, err := sharedxml.LoadItemTemplates(dir, sharedxml.OnProblem(func(p sharedxml.Problem) {
		if p.Kind == sharedxml.RejectedRow {
			log.Error().Err(p.Err).Str("file", p.File).Msg("data/xml: skipping malformed item template")
		}
	}))
	if err != nil {
		return nil, err
	}
	compileItemConditions(table.All(), log)
	return table, nil
}
