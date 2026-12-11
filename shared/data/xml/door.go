package xml

import (
	"encoding/xml"
	"fmt"

	"github.com/fatal10110/acis_golang/shared/data/xmlread"
	"github.com/fatal10110/acis_golang/shared/geo/engine"
	"github.com/fatal10110/acis_golang/shared/model/door"
	"github.com/fatal10110/acis_golang/shared/model/location"
)

type doorFile struct {
	Doors []doorElement `xml:"door"`
}

type doorElement struct {
	Attrs       []xml.Attr             `xml:",any,attr"`
	Position    xmlread.Element        `xml:"position"`
	Coordinates []xmlread.PointElement `xml:"coordinates>loc"`
	Stats       xmlread.Element        `xml:"stats"`
	Function    xmlread.Element        `xml:"function"`
}

// LoadDoors parses doors.xml and returns static door templates. Runtime geo
// object generation and spawning belong to the world/geo slice, not this
// data loader. A door with a corner outside the world is left out and
// reported as a RejectedRow whose Err is an *OutOfWorldDoorError.
func LoadDoors(path string, opts ...Option) (*door.Table, error) {
	o := newOptions(opts)
	var doc doorFile
	if err := o.read(path, &doc, doorShape); err != nil {
		return nil, fmt.Errorf("doors: %w", err)
	}

	templates := make([]*door.Template, 0, len(doc.Doors))
doors:
	for _, el := range doc.Doors {
		tmpl, err := buildDoorTemplate(el)
		if err != nil {
			return nil, fmt.Errorf("xml: %s: %w", path, err)
		}
		for _, point := range tmpl.Coordinates {
			if engine.OutOfWorld(point.X, point.Y) {
				o.problem(Problem{Kind: RejectedRow, File: path, Element: "list/door", Err: &OutOfWorldDoorError{ID: tmpl.ID}})
				continue doors
			}
		}
		templates = append(templates, tmpl)
	}
	table, err := door.NewTable(templates)
	if err != nil {
		return nil, fmt.Errorf("xml: %s: %w", path, err)
	}
	return table, nil
}

// doorAttrNames are the attributes a door reads. The reader folds the
// attributes of <door>, <position>, <stats> and <function> into one set, so
// each of those elements may carry any of them.
var doorAttrNames = []string{
	"id", "name", "type", "level", "x", "y", "z", "hp", "pDef", "mDef", "height",
	"castle", "clanHall", "triggeredId", "opened", "openType", "openTime", "randomTime", "closeTime",
}

var doorShape = shape{children: map[string]shape{
	"door": {
		attrs: doorAttrNames,
		children: map[string]shape{
			"position": {attrs: doorAttrNames},
			"stats":    {attrs: doorAttrNames},
			"function": {attrs: doorAttrNames},
			// Every outline corner of the shipped file carries a z. The
			// outline is 2D, so it is not read, and its presence is not a
			// mistake in the file.
			"coordinates": {children: map[string]shape{"loc": {attrs: []string{"x", "y", "z"}}}},
		},
	},
}}

// buildDoorTemplate folds a <door> element's own, <position>, <stats> and
// <function> attributes, in that order with later ones winning, and reads
// the template from them. The position coordinates are integer literals;
// the function attributes default to a closed, NPC-opened door with no
// residence link or timers.
func buildDoorTemplate(el doorElement) (*door.Template, error) {
	vals := xmlread.Fold(el.Attrs)
	for k, v := range xmlread.Fold(el.Position.Attrs) {
		vals[k] = v
	}
	if err := xmlread.CanonicalizeLiteral(vals, "x", "y", "z"); err != nil {
		return nil, fmt.Errorf("door position: %w", err)
	}
	for _, attrs := range [][]xml.Attr{el.Stats.Attrs, el.Function.Attrs} {
		for k, v := range xmlread.Fold(attrs) {
			vals[k] = v
		}
	}

	a := xmlread.NewValues(vals, "door: template")
	id := a.Int("id")
	if err := a.Err(); err != nil {
		return nil, err
	}
	a.Prefix = fmt.Sprintf("door: template %d", id)

	t := &door.Template{
		ID:       id,
		Name:     a.StrDefault("name", ""),
		Kind:     xmlread.Enum(a, "type", door.ParseKind),
		Level:    a.Int("level"),
		Position: location.Location{X: a.Int("x"), Y: a.Int("y"), Z: a.Int("z")},

		HP:     a.Int("hp"),
		PDef:   a.Int("pDef"),
		MDef:   a.Int("mDef"),
		Height: a.Int("height"),

		CastleID:    a.IntDefault("castle", 0),
		ClanHallID:  a.IntDefault("clanHall", 0),
		TriggeredID: a.IntDefault("triggeredId", 0),
		Opened:      a.BoolDefault("opened", false),
		OpenKind:    xmlread.EnumDefault(a, "openType", door.ParseOpenKind, door.OpenNPC),
		OpenTime:    a.IntDefault("openTime", 0),
		RandomTime:  a.IntDefault("randomTime", 0),
		CloseTime:   a.IntDefault("closeTime", 0),
	}
	if t.Name == "" {
		a.Fail(fmt.Errorf("name is required"))
	}
	for _, c := range el.Coordinates {
		point, err := c.Point()
		if err != nil {
			return nil, err
		}
		t.Coordinates = append(t.Coordinates, point)
	}
	if len(t.Coordinates) < 3 {
		a.Fail(fmt.Errorf("coords requires at least 3 points"))
	}
	if err := a.Err(); err != nil {
		return nil, err
	}
	return t, nil
}
