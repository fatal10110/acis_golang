package engine_test

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/geo/dynamic"
	"github.com/fatal10110/acis_golang/internal/gameserver/geo/engine"
	"github.com/fatal10110/acis_golang/internal/gameserver/geo/pathfind"
	"github.com/fatal10110/acis_golang/shared/geo/block"
	"github.com/fatal10110/acis_golang/shared/geo/reader"
	"github.com/fatal10110/acis_golang/shared/model/door"
	"github.com/fatal10110/acis_golang/shared/model/location"
)

// The query goldens hold "query TAB answer" lines captured from the reference
// engine (testdata/oracle/query). Lines replay in order: object, door, add and
// remove lines build the overlay state every later query sees.

type oracleLine struct {
	number        int
	query, answer string
}

func readQueryGolden(t *testing.T, path string) []oracleLine {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("open golden: %v", err)
	}
	defer f.Close()
	var lines []oracleLine
	scanner := bufio.NewScanner(f)
	scanner.Buffer(nil, 1<<20)
	for number := 1; scanner.Scan(); number++ {
		query, answer, ok := strings.Cut(scanner.Text(), "\t")
		if !ok {
			t.Fatalf("%s:%d: no answer", path, number)
		}
		lines = append(lines, oracleLine{number: number, query: query, answer: answer})
	}
	if err := scanner.Err(); err != nil {
		t.Fatalf("read golden: %v", err)
	}
	return lines
}

type queryReplay struct {
	geo *engine.Engine
	// reference searches as the reference does; shipped is the default
	// search, whose routes differ by a recorded parity exception but whose
	// reachability must not.
	reference, shipped *pathfind.Finder
	doors              *door.Table
	objects            map[int]dynamic.Object
}

func newQueryReplay(geo *engine.Engine) *queryReplay {
	reference := pathfind.DefaultOptions()
	reference.Mode = pathfind.ModeReference
	return &queryReplay{
		geo:       geo,
		reference: pathfind.New(geo, reference),
		shipped:   pathfind.New(geo, pathfind.DefaultOptions()),
		objects:   map[int]dynamic.Object{},
	}
}

// run replays every line and reports the answers that differ.
func (r *queryReplay) run(t *testing.T, lines []oracleLine) {
	t.Helper()
	const maxReported = 15
	ran, failed := map[string]int{}, 0
	for _, line := range lines {
		fields := strings.Fields(line.query)
		kind := fields[0]
		if kind == "region" || kind == "block" || kind == "#" {
			continue
		}
		got := r.answer(t, kind, fields[1:])
		ran[kind]++
		if got != line.answer {
			failed++
			if failed <= maxReported {
				t.Errorf("line %d %q:\n got  %.300s\n want %.300s", line.number, line.query, got, line.answer)
			}
		}
	}
	if failed > 0 {
		t.Errorf("%d answers differ from the reference", failed)
	}
	t.Logf("replayed %v", ran)
}

func (r *queryReplay) answer(t *testing.T, kind string, args []string) string {
	t.Helper()
	integer := func(i int) int {
		v, err := strconv.Atoi(args[i])
		if err != nil {
			t.Fatalf("%s %v: %v", kind, args, err)
		}
		return v
	}
	number := func(i int) float64 {
		v, err := strconv.ParseFloat(args[i], 64)
		if err != nil {
			t.Fatalf("%s %v: %v", kind, args, err)
		}
		return v
	}
	point := func(i int) location.Location {
		return location.Location{X: integer(i), Y: integer(i + 1), Z: integer(i + 2)}
	}
	object := func(i int) dynamic.Object {
		id := integer(i)
		if id == 0 {
			return nil
		}
		o, ok := r.objects[id]
		if !ok {
			t.Fatalf("%s %v: unknown object %d", kind, args, id)
		}
		return o
	}

	switch kind {
	case "object":
		var inside [][]bool
		for _, column := range strings.Split(args[5], "/") {
			cells := make([]bool, len(column))
			for i := range column {
				cells[i] = column[i] == '1'
			}
			inside = append(inside, cells)
		}
		o := dynamic.NewObject(integer(1), integer(2), integer(3), integer(4), dynamic.CalculateGeoObject(inside))
		r.objects[integer(0)] = o
		return describeObject(o)
	case "door":
		tmpl, ok := r.doors.Get(integer(0))
		if !ok {
			t.Fatalf("door %s missing from the datapack", args[0])
		}
		o, err := dynamic.NewDoorObject(tmpl, r.geo)
		if err != nil {
			return "skipped"
		}
		r.objects[integer(0)] = o
		return describeObject(o)
	case "add":
		r.geo.AddObject(object(0))
		return "-"
	case "remove":
		r.geo.RemoveObject(object(0))
		return "-"
	case "cell":
		return engine.OracleCell(r.geo, integer(0), integer(1), integer(2), object(3))
	case "height":
		p := point(0)
		return strconv.Itoa(int(r.geo.Height(p.X, p.Y, p.Z)))
	case "move":
		a, b := point(0), point(3)
		return strconv.FormatBool(r.geo.CanMove(a.X, a.Y, a.Z, b.X, b.Y, b.Z))
	case "valid":
		a, b := point(0), point(3)
		return formatLocation(r.geo.ValidLocation(a.X, a.Y, a.Z, b.X, b.Y, b.Z))
	case "see":
		a, ah, b, bh, ignore := point(0), number(3), point(4), number(7), object(8)
		forth := r.geo.CanSeeOneWayTraced(a.X, a.Y, a.Z, ah, b.X, b.Y, b.Z, bh, ignore, nil)
		back := r.geo.CanSeeOneWayTraced(b.X, b.Y, b.Z, bh, a.X, a.Y, a.Z, ah, ignore, nil)
		if both := r.geo.CanSeeWithHeightsIgnoring(a.X, a.Y, a.Z, ah, b.X, b.Y, b.Z, bh, ignore); both != (forth && back) {
			t.Errorf("see %v: both ways = %v, one way each = %v, %v", args, both, forth, back)
		}
		return fmt.Sprintf("%v,%v", forth, back)
	case "path":
		a, b := point(0), point(3)
		answer := route(r.reference, a, b)
		if shipped := route(r.shipped, a, b); (shipped == "none") != (answer == "none") {
			t.Errorf("path %v: default search answers %s, reference search %s", args, shipped, answer)
		}
		return answer
	case "cutoff":
		// Near the iteration limit the default search may give up where
		// the reference does not (parity exception #4791).
		return route(r.reference, point(0), point(3))
	case "trace":
		a, ah, b, bh := point(1), number(4), point(5), number(8)
		tr := &engine.Trace{}
		var result string
		switch args[0] {
		case "move":
			result = strconv.FormatBool(r.geo.CanMoveTraced(a.X, a.Y, a.Z, b.X, b.Y, b.Z, tr))
		case "valid":
			result = formatLocation(r.geo.ValidLocationTraced(a.X, a.Y, a.Z, b.X, b.Y, b.Z, tr))
		case "see":
			result = strconv.FormatBool(r.geo.CanSeeOneWayTraced(a.X, a.Y, a.Z, ah, b.X, b.Y, b.Z, bh, nil, tr))
		case "fly":
			result = formatLocation(r.geo.ValidFlyLocationTraced(a.X, a.Y, a.Z, ah, b.X, b.Y, b.Z, tr))
		default:
			t.Fatalf("unknown trace %q", args[0])
		}
		// The drawing packet writes every point, then every line, each in
		// the order drawn.
		var points, lines []string
		for _, s := range tr.Strokes {
			colored := 0
			if s.LabelColored {
				colored = 1
			}
			text := fmt.Sprintf("%s,%06x,%d,%d,%d,%d", s.Label, s.Color, colored, s.X, s.Y, s.Z)
			if s.Line {
				lines = append(lines, fmt.Sprintf("%s,%d,%d,%d", text, s.X2, s.Y2, s.Z2))
			} else {
				points = append(points, text)
			}
		}
		return result + "|" + strings.Join(points, ";") + "|" + strings.Join(lines, ";")
	}
	t.Fatalf("unknown query %q", kind)
	return ""
}

// route formats a search result as cost;waypoint;..., or none.
func route(finder *pathfind.Finder, origin, target location.Location) string {
	path, cost, found := finder.Find(origin, target)
	if !found || len(path) == 0 {
		return "none"
	}
	var s strings.Builder
	s.WriteString(strconv.Itoa(cost))
	for _, p := range path {
		s.WriteString(";" + formatLocation(p))
	}
	return s.String()
}

func formatLocation(p location.Location) string {
	return fmt.Sprintf("%d,%d,%d", p.X, p.Y, p.Z)
}

func describeObject(o dynamic.Object) string {
	var s strings.Builder
	fmt.Fprintf(&s, "%d,%d,%d,%d,", o.GeoX(), o.GeoY(), o.GeoZ(), o.Height())
	for i, column := range o.GeoData() {
		if i > 0 {
			s.WriteByte('/')
		}
		for _, cell := range column {
			fmt.Fprintf(&s, "%02x", uint8(cell))
		}
	}
	return s.String()
}

// syntheticRegion builds the L2J region file the golden's region and block
// lines describe, the same bytes the reference loaded, and decodes it.
func syntheticRegion(t *testing.T, lines []oracleLine) (regionX, regionY int, region *block.Region) {
	t.Helper()
	blocks := map[[2]int]string{}
	for _, line := range lines {
		fields := strings.Fields(line.query)
		switch fields[0] {
		case "region":
			regionX, regionY = atoi(t, fields[1]), atoi(t, fields[2])
		case "block":
			blocks[[2]int{atoi(t, fields[1]), atoi(t, fields[2])}] = line.answer
		}
	}
	var file bytes.Buffer
	word := func(hex string) {
		v, err := strconv.ParseUint(hex, 16, 16)
		if err != nil {
			t.Fatalf("block word %q: %v", hex, err)
		}
		file.Write(binary.LittleEndian.AppendUint16(nil, uint16(v)))
	}
	for bx := range 256 {
		for by := range 256 {
			spec, ok := blocks[[2]int{bx, by}]
			if !ok {
				spec = "flat:0000"
			}
			kind, body, _ := strings.Cut(spec, ":")
			switch kind {
			case "flat":
				file.WriteByte(0)
				word(body)
			case "complex":
				file.WriteByte(1)
				for _, cell := range strings.Split(body, ",") {
					word(cell)
				}
			case "multi":
				file.WriteByte(2)
				for _, cell := range strings.Split(body, ",") {
					layers := strings.Split(cell, ".")
					file.WriteByte(byte(len(layers)))
					for _, layer := range layers {
						word(layer)
					}
				}
			default:
				t.Fatalf("unknown block %q", spec)
			}
		}
	}
	region, err := reader.ReadL2J(&file)
	if err != nil {
		t.Fatalf("ReadL2J: %v", err)
	}
	return regionX, regionY, region
}

func atoi(t *testing.T, s string) int {
	t.Helper()
	v, err := strconv.Atoi(s)
	if err != nil {
		t.Fatalf("integer %q: %v", s, err)
	}
	return v
}

// applyDivergences replaces the reference answer of every query the
// divergence golden holds, an owner-approved difference. Each must name
// exactly one query, and one the reference really answers differently.
func applyDivergences(t *testing.T, lines []oracleLine, path string) {
	t.Helper()
	for _, d := range readQueryGolden(t, path) {
		matched := 0
		for i := range lines {
			if lines[i].query != d.query {
				continue
			}
			matched++
			if lines[i].answer == d.answer {
				t.Errorf("%s:%d: the reference answers the same", path, d.number)
			}
			lines[i].answer = d.answer
		}
		if matched != 1 {
			t.Errorf("%s:%d: %d queries named %q, want 1", path, d.number, matched, d.query)
		}
	}
}

// TestQueriesMatchReferenceOnSyntheticRegion replays the reference's answers
// on a hand-made L2J region next to an unloaded one: decoded layers, walks
// into and out of the unloaded region, sight at eye heights, stacked overlay
// objects over a lower floor, routes through them, and debug drawings.
func TestQueriesMatchReferenceOnSyntheticRegion(t *testing.T) {
	lines := readQueryGolden(t, "testdata/query_synthetic.golden")
	regionX, regionY, region := syntheticRegion(t, lines)
	geo := engine.New()
	if err := geo.SetRegion(regionX, regionY, region); err != nil {
		t.Fatalf("SetRegion: %v", err)
	}
	applyDivergences(t, lines, "testdata/query_divergence.golden")
	newQueryReplay(geo).run(t, lines)
}
