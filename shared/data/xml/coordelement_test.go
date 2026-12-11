package xml

import (
	"encoding/xml"
	"os"
	"strconv"
	"testing"
)

// The typed instant teleport elements read every shipped coordinate as the
// raw attributes say.
func TestInstantTeleportCoordinatesMatchRawAttributes(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile(datapackPath(t, "data/xml/instantTeleports.xml"))
	if err != nil {
		t.Fatal(err)
	}
	var typed instantTeleportFile
	if err := xml.Unmarshal(data, &typed); err != nil {
		t.Fatal(err)
	}
	var raw struct {
		Lists []struct {
			Locs []struct {
				Attrs []xml.Attr `xml:",any,attr"`
			} `xml:"loc"`
		} `xml:"telPosList"`
	}
	if err := xml.Unmarshal(data, &raw); err != nil {
		t.Fatal(err)
	}

	var got, want [][3]int
	for _, l := range typed.Lists {
		for _, el := range l.Locs {
			v, err := el.Loc()
			if err != nil {
				t.Fatalf("Loc(): %v", err)
			}
			got = append(got, [3]int{v.X, v.Y, v.Z})
		}
	}
	for _, l := range raw.Lists {
		for _, el := range l.Locs {
			var p [3]int
			for _, a := range el.Attrs {
				i := map[string]int{"x": 0, "y": 1, "z": 2}[a.Name.Local]
				if p[i], err = strconv.Atoi(a.Value); err != nil {
					t.Fatalf("%s=%q: %v", a.Name.Local, a.Value, err)
				}
			}
			want = append(want, p)
		}
	}
	if len(want) == 0 {
		t.Fatal("no coordinates read through the raw path")
	}
	if len(got) != len(want) {
		t.Fatalf("typed elements read %d coordinates, raw attributes %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("coordinate %d = %v through the typed elements, %v through raw attributes", i, got[i], want[i])
		}
	}
}
