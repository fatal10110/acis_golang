package xml

import (
	"encoding/xml"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/fatal10110/acis_golang/shared/data/xmlread"
	"github.com/fatal10110/acis_golang/shared/model/location"
)

// literal32 is an int32 attribute written as an integer literal: decimal,
// "0x"/"#" hex, or leading-zero octal, parsed by textfmt.DecodeInt32 ("010"
// is 8, not 10). Like coord32 it rejects empty, padded, malformed and
// out-of-range values; declare a required attribute as *literal32.
type literal32 int32

func (l *literal32) UnmarshalXMLAttr(attr xml.Attr) error {
	n, err := xmlread.ParseAttr(attr, xmlread.ParseLiteral32)
	if err != nil {
		return err
	}
	*l = literal32(n)
	return nil
}

// canonicalizeLiteralAttrs replaces the raw value of each present key in
// vals with the decimal form of its integer-literal value (see literal32),
// so a later plain base-10 read sees the decoded number. It suits an
// element whose values can still be overridden by later attributes (its
// <set> children, a door's stats) after decoding. An absent key stays
// absent.
func canonicalizeLiteralAttrs(vals map[string]string, keys ...string) error {
	for _, key := range keys {
		raw, ok := vals[key]
		if !ok {
			continue
		}
		n, err := xmlread.ParseLiteral32(raw)
		if err != nil {
			return fmt.Errorf("%s: %w", key, err)
		}
		vals[key] = strconv.Itoa(int(n))
	}
	return nil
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

// pointElement is an element whose x/y attributes are a 2D world point,
// embedded into the element types that carry one alongside their own
// attributes. Every point is an integer literal (a zone, manor or restart
// area node, a door outline corner). The coordinates are required pointers,
// for the reason locationElement's are; literalLocation is the
// integer-literal counterpart of that type.
type pointElement struct {
	X *literal32 `xml:"x,attr"`
	Y *literal32 `xml:"y,attr"`
}

func (e pointElement) point() (location.Point, error) {
	if e.X == nil || e.Y == nil {
		return location.Point{}, fmt.Errorf("x and y are required")
	}
	return location.Point{X: int(*e.X), Y: int(*e.Y)}, nil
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

// readTemplateXML is readXML for a skill or item file: the decoder it uses
// brackets each CDATA section with cdataBound tokens (see cdataMarker).
func readTemplateXML(path string, dst any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("xml: read %s: %w", path, err)
	}
	if err := newTemplateDecoder(data).Decode(dst); err != nil {
		return fmt.Errorf("xml: parse %s: %w", path, err)
	}
	return nil
}
