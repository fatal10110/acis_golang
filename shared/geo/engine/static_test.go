package engine

import (
	"slices"
	"testing"

	"github.com/fatal10110/acis_golang/shared/geo/block"
)

// The static engine answers as the engine it came from does with no object,
// and a door toggled on that one, before or after, never shows on it.
func TestStaticIgnoresDynamicObjects(t *testing.T) {
	region, err := block.NewRegionFromBlocks([]block.Block{block.NewFlat(0)})
	if err != nil {
		t.Fatal(err)
	}
	e := New(Options{MaxObstacleHeight: 7, PartOfCharacterHeight: 61})
	if err := e.SetRegion(TileXMin, TileYMin, region); err != nil {
		t.Fatal(err)
	}
	ox, oy, tx := WorldX(0), WorldY(0), WorldX(1)
	door := &dynamicStub{height: 32, data: [][]block.NSWE{{block.NoDirections}}}

	e.AddObject(door)
	static := e.Static()
	if e.CanMove(ox, oy, 0, tx, oy, 0) {
		t.Fatal("CanMove() = true through the door")
	}
	if !static.CanMove(ox, oy, 0, tx, oy, 0) {
		t.Fatal("static CanMove() = false, want the door open")
	}
	e.RemoveObject(door)
	e.AddObject(door)
	if !static.CanMove(ox, oy, 0, tx, oy, 0) {
		t.Fatal("static CanMove() = false after the door closed again")
	}
	if static.MaxObstacleHeight() != 7 || static.PartOfCharacterHeight() != 61 {
		t.Fatalf("options = %d, %d; want the engine's 7, 61", static.MaxObstacleHeight(), static.PartOfCharacterHeight())
	}
}

func TestAppendLayers(t *testing.T) {
	e := newMultilayerTestEngine(t)
	tests := []struct {
		name       string
		geoX, geoY int
		want       []int16
	}{
		{"lowest floor first", 1, 2, []int16{-48, 64, 512}},
		{"one floor", 0, 0, []int16{-64}},
		{"no geodata: one open layer at 0", -4, 100, []int16{0}},
	}
	for _, tc := range tests {
		var buf [block.MaxLayers]block.Cell
		var got []int16
		for _, layer := range e.AppendLayers(buf[:0], tc.geoX, tc.geoY) {
			got = append(got, layer.Height)
		}
		if !slices.Equal(got, tc.want) {
			t.Errorf("%s: heights = %v, want %v", tc.name, got, tc.want)
		}
		if allocs := testing.AllocsPerRun(100, func() { _ = e.AppendLayers(buf[:0], tc.geoX, tc.geoY) }); allocs != 0 {
			t.Errorf("%s: allocations = %.0f, want 0", tc.name, allocs)
		}
	}
}
