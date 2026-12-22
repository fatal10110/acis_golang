package zone

import (
	"slices"
	"testing"

	"github.com/fatal10110/acis_golang/shared/model/geometry"
	"github.com/fatal10110/acis_golang/shared/model/location"
)

// foreignForm is a Form built outside this package.
type foreignForm struct{ Form }

func TestShapeAndVertices(t *testing.T) {
	t.Parallel()
	must := func(f Form, err error) Form {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return f
	}
	box := must(NewCuboid(200, -100, 400, -300, -3000, -3500))

	for name, tc := range map[string]struct {
		form Form
		kind ShapeKind
		ring []geometry.Point
	}{
		// Corners given high first come back in the documented order.
		"box": {box, ShapeBox, []geometry.Point{{X: -100, Y: -300}, {X: 200, Y: -300}, {X: 200, Y: 400}, {X: -100, Y: 400}}},
		"polygon": {
			must(NewPolygon([]location.Point{{X: 0, Y: 0}, {X: 100, Y: 0}, {X: 50, Y: 80}}, 0, 100)),
			ShapePolygon,
			[]geometry.Point{{X: 0, Y: 0}, {X: 100, Y: 0}, {X: 50, Y: 80}},
		},
		"cylinder": {must(NewCylinder(10, 20, 0, 100, 7)), ShapeCylinder, nil},
		"foreign":  {foreignForm{box}, 0, nil},
		"nil":      {nil, 0, nil},
	} {
		t.Run(name, func(t *testing.T) {
			if got := ShapeOf(tc.form); got != tc.kind {
				t.Errorf("ShapeOf() = %d, want %d", got, tc.kind)
			}
			ring, ok := Vertices(tc.form)
			if ok != (tc.ring != nil) || !slices.Equal(ring, tc.ring) {
				t.Errorf("Vertices() = %v, %v, want %v", ring, ok, tc.ring)
			}
			if !ok {
				return
			}
			ring[0].X++
			if again, _ := Vertices(tc.form); !slices.Equal(again, tc.ring) {
				t.Errorf("Vertices() after changing the returned slice = %v, want %v", again, tc.ring)
			}
		})
	}
}
