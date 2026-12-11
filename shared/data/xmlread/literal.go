package xmlread

import (
	"encoding/xml"
	"fmt"
	"strconv"
	"unique"

	"github.com/fatal10110/acis_golang/shared/model/location"
)

// Literal32 is an int32 attribute written as an integer literal: decimal,
// "0x"/"#" hex, or leading-zero octal, parsed by ParseLiteral32 ("010" is 8,
// not 10). Like Coord32 it rejects empty, padded, malformed and out-of-range
// values; declare a required attribute as *Literal32.
type Literal32 int32

// UnmarshalXMLAttr implements xml.UnmarshalerAttr.
func (l *Literal32) UnmarshalXMLAttr(attr xml.Attr) error {
	n, err := ParseAttr(attr, ParseLiteral32)
	if err != nil {
		return err
	}
	*l = Literal32(n)
	return nil
}

// CanonicalizeLiteral replaces the raw value of each present key in vals with
// the decimal form of its integer-literal value (see Literal32), so a later
// plain base-10 read sees the decoded number. It suits an element whose
// values can still be overridden by later attributes after decoding. An
// absent key stays absent.
func CanonicalizeLiteral(vals map[string]string, keys ...string) error {
	for _, key := range keys {
		raw, ok := vals[key]
		if !ok {
			continue
		}
		n, err := ParseLiteral32(raw)
		if err != nil {
			return fmt.Errorf("%s: %w", key, err)
		}
		vals[key] = strconv.Itoa(int(n))
	}
	return nil
}

// PointElement is an element whose x/y attributes are a 2D world point, each
// an integer literal (a zone, manor or restart area node, a door outline
// corner). The coordinates are required pointers, for the reason Location's
// are.
type PointElement struct {
	X *Literal32 `xml:"x,attr"`
	Y *Literal32 `xml:"y,attr"`
}

// Point returns the point, failing when a coordinate is absent.
func (e PointElement) Point() (location.Point, error) {
	if e.X == nil || e.Y == nil {
		return location.Point{}, fmt.Errorf("x and y are required")
	}
	return location.Point{X: int(*e.X), Y: int(*e.Y)}, nil
}

// Intern returns the one shared copy of s. A loaded template keeps the
// strings it reads, and some of them repeat across thousands of templates: an
// interned one is held once, not once per template. The copy is independent
// of s, so it never keeps a decode buffer alive either.
func Intern(s string) string {
	return unique.Make(s).Value()
}
