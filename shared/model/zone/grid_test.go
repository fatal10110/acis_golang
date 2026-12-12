package zone

import (
	"errors"
	"slices"
	"strconv"
	"testing"

	"github.com/fatal10110/acis_golang/shared/geo"
)

// A grid finds an item in every region its footprint touches, and nowhere
// outside the world.
func TestGridAttachesByFootprint(t *testing.T) {
	t.Parallel()
	var g Grid[int]
	// Items 1 and 2 share the region at the world's minimum corner; 2
	// reaches into the next column.
	for k, width := range []int{1: 10, 2: geo.RegionSize} {
		if k == 0 {
			continue
		}
		form, err := NewCuboid(geo.WorldXMin+1, geo.WorldXMin+1+width, geo.WorldYMin+1, geo.WorldYMin+10, 0, 100)
		if err != nil {
			t.Fatal(err)
		}
		g.Add(k, form)
	}

	if got := g.At(geo.WorldXMin, geo.WorldYMin); !slices.Equal(got, []int{1, 2}) {
		t.Errorf("At(min corner) = %v, want [1 2]", got)
	}
	if got := g.Cell(1, 0); !slices.Equal(got, []int{2}) {
		t.Errorf("Cell(1, 0) = %v, want [2]", got)
	}
	// Two columns east: only the block around it reaches item 2.
	x := geo.WorldXMin + 2*geo.RegionSize
	if got := g.At(x, geo.WorldYMin); got != nil {
		t.Errorf("At(two columns east) = %v, want none", got)
	}
	if got := g.Around(x, geo.WorldYMin); !slices.Equal(got, []int{2}) {
		t.Errorf("Around(two columns east) = %v, want [2]", got)
	}
	if at, around := g.At(geo.WorldXMin-1, geo.WorldYMin), g.Around(geo.WorldXMin-1, geo.WorldYMin); at != nil || around != nil {
		t.Errorf("outside the world: At = %v, Around = %v, want none", at, around)
	}

	mapped, err := MapGrid(&g, func(k int) (string, error) { return strconv.Itoa(k), nil })
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range [][2]int{{0, 0}, {1, 0}, {2, 0}} {
		var want []string
		for _, k := range g.Cell(c[0], c[1]) {
			want = append(want, strconv.Itoa(k))
		}
		if got := mapped.Cell(c[0], c[1]); !slices.Equal(got, want) {
			t.Errorf("mapped Cell%v = %v, want %v", c, got, want)
		}
	}
	if got := mapped.All(); !slices.Equal(got, []string{"1", "2"}) {
		t.Errorf("mapped All = %v, want [1 2]", got)
	}

	failure := errors.New("no")
	if _, err := MapGrid(&g, func(int) (string, error) { return "", failure }); !errors.Is(err, failure) {
		t.Errorf("MapGrid error = %v, want %v", err, failure)
	}
}
