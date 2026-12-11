package xml

import (
	"encoding/xml"
	"fmt"
	"strings"

	"github.com/fatal10110/acis_golang/shared/data/xmlread"
	"github.com/fatal10110/acis_golang/shared/model/location"
)

// canonicalizeLiteralAttrs is xmlread.CanonicalizeLiteral.
func canonicalizeLiteralAttrs(vals map[string]string, keys ...string) error {
	return xmlread.CanonicalizeLiteral(vals, keys...)
}

// floatAttr is a required float64 attribute, rejecting malformed input.
type floatAttr float64

func (f *floatAttr) UnmarshalXMLAttr(attr xml.Attr) error {
	v, err := xmlread.ParseAttr(attr, xmlread.ParseFloat64)
	if err != nil {
		return err
	}
	*f = floatAttr(v)
	return nil
}

// boolAttr coerces an attribute value permissively: case-insensitively
// "true" is true, anything else present is false. It never fails to parse,
// unlike encoding/xml's stricter native bool decode.
type boolAttr bool

func (b *boolAttr) UnmarshalXMLAttr(attr xml.Attr) error {
	*b = boolAttr(xmlread.PermissiveBool(attr.Value))
	return nil
}

// dashPairAttr is a "left-right" attribute (an item requirement or a
// shared-reuse skill reference): a 32-bit id and a plain count/level. A
// third part is an error rather than ignored (issue #4779).
type dashPairAttr struct {
	ID    int32
	Count int
}

func (d *dashPairAttr) UnmarshalXMLAttr(attr xml.Attr) error {
	parts := strings.Split(attr.Value, "-")
	if len(parts) != 2 {
		return fmt.Errorf("%s: want \"left-right\"", attr.Name.Local)
	}
	id, err := xmlread.ParseDecimal32(parts[0])
	if err != nil {
		return fmt.Errorf("%s: %w", attr.Name.Local, err)
	}
	count, err := xmlread.ParseDecimal(parts[1])
	if err != nil {
		return fmt.Errorf("%s: %w", attr.Name.Local, err)
	}
	d.ID, d.Count = id, count
	return nil
}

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
