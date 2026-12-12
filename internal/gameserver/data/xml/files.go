package xml

import (
	"fmt"

	"github.com/fatal10110/acis_golang/shared/data/xmlread"
	"github.com/fatal10110/acis_golang/shared/model/location"
)

// canonicalizeLiteralAttrs is xmlread.CanonicalizeLiteral.
func canonicalizeLiteralAttrs(vals map[string]string, keys ...string) error {
	return xmlread.CanonicalizeLiteral(vals, keys...)
}

// The attribute types the shared loaders use too.
type (
	floatAttr = xmlread.Float
	boolAttr  = xmlread.Bool
)

// literalLocation is a locationElement whose coordinates are integer
// literals (a zone or residence spawn point, a control tower position).
type literalLocation struct {
	X *literal32 `xml:"x,attr"`
	Y *literal32 `xml:"y,attr"`
	Z *literal32 `xml:"z,attr"`
}

func (e literalLocation) loc() (location.Location, error) {
	if e.X == nil || e.Y == nil || e.Z == nil {
		return location.Location{}, fmt.Errorf("x, y and z are required")
	}
	return location.Location{X: int(*e.X), Y: int(*e.Y), Z: int(*e.Z)}, nil
}
