package xml

import (
	"fmt"

	"github.com/fatal10110/acis_golang/shared/data/xmlread"
	"github.com/fatal10110/acis_golang/shared/model/henna"
)

type hennaFile struct {
	Hennas []hennaElement `xml:"henna"`
}

// hennaElement is one <henna> element. symbolId, dyeId and classes are
// required; the price and the six stat modifiers are optional and default to
// 0, but a present-but-malformed value is rejected by xmlread.Coord.
type hennaElement struct {
	SymbolID *xmlread.Coord32 `xml:"symbolId,attr"`
	DyeID    *xmlread.Coord32 `xml:"dyeId,attr"`
	Price    *xmlread.Coord   `xml:"price,attr"`
	INT      *xmlread.Coord   `xml:"INT,attr"`
	STR      *xmlread.Coord   `xml:"STR,attr"`
	CON      *xmlread.Coord   `xml:"CON,attr"`
	MEN      *xmlread.Coord   `xml:"MEN,attr"`
	DEX      *xmlread.Coord   `xml:"DEX,attr"`
	WIT      *xmlread.Coord   `xml:"WIT,attr"`
	Classes  *xmlread.IntList `xml:"classes,attr"`
}

var hennaShape = shape{children: map[string]shape{
	"henna": {attrs: []string{"symbolId", "dyeId", "price", "INT", "STR", "CON", "MEN", "DEX", "WIT", "classes"}},
}}

func (e hennaElement) build() (henna.Henna, error) {
	if e.SymbolID == nil {
		return henna.Henna{}, fmt.Errorf("henna: symbolId is required")
	}
	if e.DyeID == nil {
		return henna.Henna{}, fmt.Errorf("henna %d: dyeId is required", *e.SymbolID)
	}
	if e.Classes == nil {
		return henna.Henna{}, fmt.Errorf("henna %d: classes is required", *e.SymbolID)
	}
	h := henna.Henna{
		SymbolID: int(*e.SymbolID),
		DyeID:    int32(*e.DyeID),
		Classes:  []int(*e.Classes),
	}
	if e.Price != nil {
		h.DrawPrice = int(*e.Price)
	}
	if e.INT != nil {
		h.INT = int(*e.INT)
	}
	if e.STR != nil {
		h.STR = int(*e.STR)
	}
	if e.CON != nil {
		h.CON = int(*e.CON)
	}
	if e.MEN != nil {
		h.MEN = int(*e.MEN)
	}
	if e.DEX != nil {
		h.DEX = int(*e.DEX)
	}
	if e.WIT != nil {
		h.WIT = int(*e.WIT)
	}
	return h, nil
}

// LoadHennas parses hennas.xml and returns hennas keyed by symbol id.
func LoadHennas(path string, opts ...Option) (*henna.Table, error) {
	var file hennaFile
	if err := newOptions(opts).read(path, &file, hennaShape); err != nil {
		return nil, fmt.Errorf("hennas: %w", err)
	}
	hennas := make([]henna.Henna, 0, len(file.Hennas))
	for _, el := range file.Hennas {
		h, err := el.build()
		if err != nil {
			return nil, fmt.Errorf("xml: %s: %w", path, err)
		}
		hennas = append(hennas, h)
	}
	return henna.NewTable(hennas), nil
}
