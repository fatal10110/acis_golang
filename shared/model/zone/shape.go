package zone

import "github.com/fatal10110/acis_golang/shared/model/geometry"

// ShapeKind is the ground plan a form was built on.
type ShapeKind uint8

const (
	// ShapeBox is the axis-aligned box of NewCuboid.
	ShapeBox ShapeKind = iota + 1
	// ShapePolygon is the vertex ring of NewPolygon.
	ShapePolygon
	// ShapeCylinder is the disc of NewCylinder. It has no corners: its centre
	// is the middle of the form's Bounds and its radius half their width.
	ShapeCylinder
)

// ShapeOf returns the ground plan of f; 0 for a form this package did not
// build.
func ShapeOf(f Form) ShapeKind {
	switch groundPlan(f).(type) {
	case geometry.Rectangle:
		return ShapeBox
	case geometry.Polygon:
		return ShapePolygon
	case geometry.Circle:
		return ShapeCylinder
	}
	return 0
}

// Vertices returns the corners of f's ground plan in ring order, the last
// joined back to the first, in a slice of the caller's own. A box's four run
// (minX, minY), (maxX, minY), (maxX, maxY), (minX, maxY); a polygon's are in
// the order it was built with. It reports false for a cylinder and for a form
// this package did not build.
func Vertices(f Form) ([]geometry.Point, bool) {
	switch s := groundPlan(f).(type) {
	case geometry.Rectangle:
		return s.Vertices(), true
	case geometry.Polygon:
		return s.Vertices(), true
	}
	return nil, false
}

// groundPlan is the 2D shape of a form this package built, nil for any other.
func groundPlan(f Form) geometry.Shape {
	if zf, ok := f.(zoneForm); ok && len(zf.Shapes) > 0 {
		return zf.Shapes[0]
	}
	return nil
}
