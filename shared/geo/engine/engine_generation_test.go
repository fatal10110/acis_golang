package engine

import (
	"sync"
	"testing"

	"github.com/fatal10110/acis_golang/shared/geo/block"
	"github.com/fatal10110/acis_golang/shared/geo/dynamic"
)

// Every geodata change moves the state number on by a whole step, and a
// reader may take it while doors open and close.
func TestGenerationCountsGeodataChanges(t *testing.T) {
	e := New()
	last := e.Generation()
	changed := func(change string) {
		t.Helper()
		got := e.Generation()
		if got <= last || got&1 != 0 {
			t.Fatalf("Generation() after %s = %d, want an even number over %d", change, got, last)
		}
		last = got
	}

	region, err := block.NewRegionFromBlocks([]block.Block{block.NewFlat(0)})
	if err != nil {
		t.Fatal(err)
	}
	if err := e.SetRegion(TileXMin, TileYMin, region); err != nil {
		t.Fatal(err)
	}
	changed("SetRegion")

	door := dynamic.NewObject(1, 1, -16, 32, [][]block.NSWE{{block.NoDirections}})
	e.AddObject(door)
	changed("AddObject")
	e.RemoveObject(door)
	changed("RemoveObject")

	var wg sync.WaitGroup
	wg.Go(func() {
		for range 100 {
			e.AddObject(door)
			e.RemoveObject(door)
		}
	})
	for seen := last; seen < last+400; {
		got := e.Generation()
		if got < seen {
			t.Fatalf("Generation() went back from %d to %d", seen, got)
		}
		seen = got
	}
	wg.Wait()
}
