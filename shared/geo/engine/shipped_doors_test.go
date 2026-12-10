package engine_test

import (
	"encoding/xml"
	"os"
	"slices"
	"testing"

	"github.com/fatal10110/acis_golang/shared/geo/engine"
	"github.com/fatal10110/acis_golang/shared/geo/internal/datapack"
	"github.com/fatal10110/acis_golang/shared/model/door"
	"github.com/fatal10110/acis_golang/shared/model/location"
)

// shippedDoors reads from doors.xml what a door's geodata is built from: its
// id, kind, position, height and outline. A door with a corner outside the
// world is left out, as the server leaves it out. The shipped-geodata golden
// pins the shape built for every one of them.
func shippedDoors(t *testing.T) *door.Table {
	t.Helper()
	data, err := os.ReadFile(datapack.Path(t, "data", "xml", "doors.xml"))
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Doors []struct {
			ID       int    `xml:"id,attr"`
			Type     string `xml:"type,attr"`
			Position struct {
				X int `xml:"x,attr"`
				Y int `xml:"y,attr"`
				Z int `xml:"z,attr"`
			} `xml:"position"`
			Stats struct {
				Height int `xml:"height,attr"`
			} `xml:"stats"`
			Corners []struct {
				X int `xml:"x,attr"`
				Y int `xml:"y,attr"`
			} `xml:"coordinates>loc"`
		} `xml:"door"`
	}
	if err := xml.Unmarshal(data, &doc); err != nil {
		t.Fatalf("doors.xml: %v", err)
	}
	var templates []*door.Template
	for _, d := range doc.Doors {
		kind, err := door.ParseKind(d.Type)
		if err != nil {
			t.Fatalf("door %d: %v", d.ID, err)
		}
		tmpl := &door.Template{
			ID:       d.ID,
			Kind:     kind,
			Position: location.Location{X: d.Position.X, Y: d.Position.Y, Z: d.Position.Z},
			Height:   d.Stats.Height,
		}
		for _, c := range d.Corners {
			tmpl.Coordinates = append(tmpl.Coordinates, location.Point{X: c.X, Y: c.Y})
		}
		if slices.ContainsFunc(tmpl.Coordinates, func(p location.Point) bool { return engine.OutOfWorld(p.X, p.Y) }) {
			continue
		}
		templates = append(templates, tmpl)
	}
	table, err := door.NewTable(templates)
	if err != nil {
		t.Fatalf("doors.xml: %v", err)
	}
	return table
}
