package xmlread

import (
	"encoding/xml"
	"fmt"
	"strings"

	"github.com/fatal10110/acis_golang/shared/model/location"
)

// Element captures every attribute of an element, whatever their names, so
// they can be folded into a name-keyed value map.
type Element struct {
	Attrs []xml.Attr `xml:",any,attr"`
}

// Fold folds an attribute list into a name-keyed value map, last value
// winning.
func Fold(attrs []xml.Attr) map[string]string {
	vals := make(map[string]string, len(attrs))
	for _, attr := range attrs {
		vals[attr.Name.Local] = attr.Value
	}
	return vals
}

// CleanStrings trims whitespace from each element of in and drops any that
// are empty afterward, or returns nil if nothing remains.
func CleanStrings(in []string) []string {
	if len(in) == 0 {
		return nil
	}
	out := make([]string, 0, len(in))
	for _, s := range in {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		out = append(out, s)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// Coord is a world-coordinate attribute. It parses itself with strconv.Atoi
// so the accepted input set matches the Values bag's exactly: the decoder's
// own int conversion accepts an empty value as 0 and trims surrounding
// space, both of which the bag rejects.
type Coord int

// UnmarshalXMLAttr implements xml.UnmarshalerAttr.
func (c *Coord) UnmarshalXMLAttr(attr xml.Attr) error {
	n, err := ParseAttr(attr, ParseDecimal)
	if err != nil {
		return err
	}
	*c = Coord(n)
	return nil
}

// Coord32 is like Coord but for an attribute that must fit int32 (an id, a z
// bound, a heading), rejecting malformed, empty, padded, and out-of-range
// input. Declare a required attribute as *Coord32 so absence stays
// distinguishable; a plain Coord32 is an optional attribute whose default
// is 0.
type Coord32 int32

// UnmarshalXMLAttr implements xml.UnmarshalerAttr.
func (c *Coord32) UnmarshalXMLAttr(attr xml.Attr) error {
	n, err := ParseAttr(attr, ParseDecimal32)
	if err != nil {
		return err
	}
	*c = Coord32(n)
	return nil
}

// IntList is a ";"-separated list of ints (a henna's class list). It parses
// itself with strconv.Atoi per element, rejecting the same malformed and
// empty input the Values bag's array accessor does.
type IntList []int

// UnmarshalXMLAttr implements xml.UnmarshalerAttr.
func (l *IntList) UnmarshalXMLAttr(attr xml.Attr) error {
	out, err := ParseAttr(attr, ParseInts)
	if err != nil {
		return err
	}
	*l = out
	return nil
}

// Location is an element whose x/y/z attributes are a world location in
// plain decimal (a teleport destination, a player spawn). It is embedded
// into the element types that carry coordinates alongside their own
// attributes, so the decoder converts them like any other tagged field.
//
// The coordinates are pointers because they are required and zero is a legal
// coordinate: a non-pointer cannot tell an absent attribute from x="0", and a
// missing coordinate silently reading as the world origin is exactly the
// data-file corruption the loaders are meant to reject. A malformed value is
// rejected by the attribute type itself, so nil here means only "attribute
// absent".
type Location struct {
	X *Coord `xml:"x,attr"`
	Y *Coord `xml:"y,attr"`
	Z *Coord `xml:"z,attr"`
}

// Loc returns the location, failing when a coordinate is absent.
func (e Location) Loc() (location.Location, error) {
	if e.X == nil || e.Y == nil || e.Z == nil {
		return location.Location{}, fmt.Errorf("x, y and z are required")
	}
	return location.Location{X: int(*e.X), Y: int(*e.Y), Z: int(*e.Z)}, nil
}
