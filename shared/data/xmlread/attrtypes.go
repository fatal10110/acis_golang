package xmlread

import (
	"encoding/xml"
	"fmt"
	"strings"
)

// Float is a float64 attribute, rejecting malformed input.
type Float float64

// UnmarshalXMLAttr implements xml.UnmarshalerAttr.
func (f *Float) UnmarshalXMLAttr(attr xml.Attr) error {
	v, err := ParseAttr(attr, ParseFloat64)
	if err != nil {
		return err
	}
	*f = Float(v)
	return nil
}

// Bool coerces an attribute value permissively: case-insensitively "true" is
// true, anything else present is false. It never fails to parse, unlike
// encoding/xml's stricter native bool decode.
type Bool bool

// UnmarshalXMLAttr implements xml.UnmarshalerAttr.
func (b *Bool) UnmarshalXMLAttr(attr xml.Attr) error {
	*b = Bool(PermissiveBool(attr.Value))
	return nil
}

// DashPair is a "left-right" attribute (an item requirement or a shared-reuse
// skill reference): a 32-bit id and a plain count/level. A third part is an
// error rather than ignored.
type DashPair struct {
	ID    int32
	Count int
}

// UnmarshalXMLAttr implements xml.UnmarshalerAttr.
func (d *DashPair) UnmarshalXMLAttr(attr xml.Attr) error {
	parts := strings.Split(attr.Value, "-")
	if len(parts) != 2 {
		return fmt.Errorf("%s: want \"left-right\"", attr.Name.Local)
	}
	id, err := ParseDecimal32(parts[0])
	if err != nil {
		return fmt.Errorf("%s: %w", attr.Name.Local, err)
	}
	count, err := ParseDecimal(parts[1])
	if err != nil {
		return fmt.Errorf("%s: %w", attr.Name.Local, err)
	}
	d.ID, d.Count = id, count
	return nil
}
