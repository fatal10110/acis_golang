package xml

import (
	"encoding/xml"

	"github.com/fatal10110/acis_golang/shared/model/item"
)

// buildDrop reads one <drop> element's attributes into a Drop. itemid, min,
// max and chance are all required.
func buildDrop(attrs []xml.Attr) (item.Drop, error) {
	a := newAttrValues(foldAttrs(attrs), "drop")
	d := item.Drop{
		ItemID: a.int32Literal("itemid"),
		Min:    a.int32Literal("min"),
		Max:    a.int32Literal("max"),
		Chance: a.float64("chance"),
	}
	if err := a.Err(); err != nil {
		return item.Drop{}, err
	}
	return d, nil
}

// buildDropCategory reads one <category> element's attributes into a
// DropCategory over drops: type is required; chance defaults to 100 when
// absent.
func buildDropCategory(attrs []xml.Attr, drops []item.Drop) (item.DropCategory, error) {
	a := newAttrValues(foldAttrs(attrs), "drop category")
	c := item.DropCategory{
		Kind:   attrEnum(a, "type", item.ParseDropKind),
		Chance: a.float64Default("chance", 100),
		Drops:  drops,
	}
	if err := a.Err(); err != nil {
		return item.DropCategory{}, err
	}
	return c, nil
}
