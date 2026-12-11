package engine_test

import (
	"testing"

	"github.com/fatal10110/acis_golang/shared/data/xml"
	"github.com/fatal10110/acis_golang/shared/geo/internal/datapack"
	"github.com/fatal10110/acis_golang/shared/model/door"
)

// shippedDoors loads doors.xml, which leaves out a door with a corner outside
// the world. The shipped-geodata golden pins the shape built for every door
// that stays.
func shippedDoors(t *testing.T) *door.Table {
	t.Helper()
	doors, err := xml.LoadDoors(datapack.Path(t, "data", "xml", "doors.xml"))
	if err != nil {
		t.Fatalf("doors.xml: %v", err)
	}
	return doors
}
