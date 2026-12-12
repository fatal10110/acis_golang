package xml

import (
	"encoding/xml"
	"os"
	"slices"
	"strconv"
	"testing"
)

// The typed restart area nodes read every shipped coordinate as the raw
// attributes say.
func TestRestartAreaCoordinatesMatchRawAttributes(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile(datapackPath(t, "data/xml/restartPointAreas.xml"))
	if err != nil {
		t.Fatal(err)
	}
	var typed restartFile
	if err := xml.Unmarshal(data, &typed); err != nil {
		t.Fatal(err)
	}
	var raw struct {
		Areas []struct {
			Nodes []struct {
				X string `xml:"x,attr"`
				Y string `xml:"y,attr"`
			} `xml:"node"`
		} `xml:"area"`
	}
	if err := xml.Unmarshal(data, &raw); err != nil {
		t.Fatal(err)
	}

	var got, want [][2]int
	for _, a := range typed.Areas {
		for _, n := range a.Nodes {
			p, err := n.Point()
			if err != nil {
				t.Fatalf("Point(): %v", err)
			}
			got = append(got, [2]int{p.X, p.Y})
		}
	}
	for _, a := range raw.Areas {
		for _, n := range a.Nodes {
			x, errX := strconv.Atoi(n.X)
			y, errY := strconv.Atoi(n.Y)
			if errX != nil || errY != nil {
				t.Fatalf("node x=%q y=%q is not a pair of integers", n.X, n.Y)
			}
			want = append(want, [2]int{x, y})
		}
	}
	if len(want) == 0 {
		t.Fatal("no coordinates read through the raw path")
	}
	if !slices.Equal(got, want) {
		t.Fatalf("typed elements read %d coordinates, raw attributes %d, or they differ", len(got), len(want))
	}
}
