package pathfind

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/geo/block"
)

// TestFindReferenceModeCostsGridSteps pins reference mode's cost on an open
// floor: five grid steps, two of them diagonal (2*14 + 3*10). The default
// search may shortcut from a grandparent, so it reports a different cost for
// the same reachable target (#4791).
func TestFindReferenceModeCostsGridSteps(t *testing.T) {
	e := newGridEngine(t, 16, 16, func(int, int) block.Cell {
		return block.Cell{Height: 0, NSWE: block.AllDirections}
	})
	origin, target := at(0, 0, 0), at(5, 2, 0)

	options := DefaultOptions()
	options.Mode = ModeReference
	path, cost, ok := New(e, options).Find(origin, target)
	if !ok || cost != 58 {
		t.Fatalf("reference Find() = %v, cost %d, ok %v; want cost 58", path, cost, ok)
	}
	if len(path) != 1 || path[0] != target {
		t.Fatalf("reference path = %v, want the open floor smoothed to [%v]", path, target)
	}

	_, defaultCost, ok := New(e, DefaultOptions()).Find(origin, target)
	if !ok || defaultCost == cost {
		t.Fatalf("default Find() cost %d, ok %v; want a route at a cost other than %d", defaultCost, ok, cost)
	}
}

// TestFindReferenceModeRoutesAroundWall routes reference mode around a wall
// on column 3 (rows 0-5): the smoothed route must be walkable, and the
// path-less search must report the same cost as Find.
func TestFindReferenceModeRoutesAroundWall(t *testing.T) {
	e := newGridEngine(t, 16, 16, func(x, y int) block.Cell {
		cell := block.Cell{Height: 0, NSWE: block.AllDirections}
		switch {
		case x == 3 && y <= 5:
			cell.NSWE = block.NoDirections
		case x == 2 && y <= 5:
			cell.NSWE &^= block.East
		case x == 4 && y <= 5:
			cell.NSWE &^= block.West
		case x == 3 && y == 6:
			cell.NSWE &^= block.North
		}
		return cell
	})

	options := DefaultOptions()
	options.Mode = ModeReference
	f := New(e, options)
	path, cost, ok := f.Find(at(1, 1, 0), at(5, 1, 0))
	if !ok {
		t.Fatal("reference Find() found no route around the wall")
	}
	_, hasCost, _ := f.find(nil, at(1, 1, 0), at(5, 1, 0), false, nil)
	if hasCost != cost {
		t.Fatalf("HasPath search cost %d, Find cost %d", hasCost, cost)
	}
	assertPathCanMove(t, e, at(1, 1, 0), path)
	if len(path) < 2 {
		t.Fatalf("reference path = %v, want a corner before the target", path)
	}
}
