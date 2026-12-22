package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fatal10110/acis_golang/shared/geo/block"
	"github.com/fatal10110/acis_golang/shared/geo/engine"
	"github.com/fatal10110/acis_golang/shared/geo/geodata"
)

// writeObstacleRegion writes an L2OFF region that is flat open floor at
// height 0 but for one cell of height 40 at geo cell (1, 0).
func writeObstacleRegion(t *testing.T) string {
	t.Helper()
	const open, obstacle = 0x000F, 0x005F // cell codes: height 0 and 40, all directions open
	buf := make([]byte, 18, 18+block.RegionBlockCount*6+block.CellCount*2)
	u16 := func(v uint16) { buf = binary.LittleEndian.AppendUint16(buf, v) }
	u16(0x0040) // complex block
	for cell := range block.CellCount {
		if cell == block.CellsY { // cells are ordered x*CellsY+y: (1, 0)
			u16(obstacle)
			continue
		}
		u16(open)
	}
	for range block.RegionBlockCount - 1 {
		u16(0x0000) // flat block
		u16(0)
		u16(0)
	}
	dir := t.TempDir()
	if err := os.WriteFile(geodata.RegionPath(dir, geodata.L2OFF, engine.TileXMin, engine.TileYMin), buf, 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

// A line of sight over a 40-height obstacle is blocked at the default
// MaxObstacleHeight and open at the one -config sets.
func TestRun_LineOfSightFollowsConfiguredObstacleHeight(t *testing.T) {
	dir := writeObstacleRegion(t)
	x, y := engine.WorldXMin+8, engine.WorldYMin+8
	query := fmt.Sprintf("los:%d,%d,0->%d,%d,0", x, y, x+32, y)

	properties := func(value string) string {
		path := filepath.Join(t.TempDir(), "geoengine.properties")
		if err := os.WriteFile(path, []byte("MaxObstacleHeight = "+value+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	probeLine := func(args ...string) (int, string, string) {
		var stdout, stderr bytes.Buffer
		args = append([]string{"-geodata", dir, "-expected-dump", writeFile(t, query+"\tresult=true\n")}, args...)
		code := run(args, &stdout, &stderr)
		return code, stdout.String(), stderr.String()
	}

	if code, stdout, stderr := probeLine(); code != exitDiffFound {
		t.Fatalf("default options: exit = %d, want %d; stdout=%s stderr=%s", code, exitDiffFound, stdout, stderr)
	}
	if code, stdout, stderr := probeLine("-config", properties("48")); code != exitOK {
		t.Fatalf("MaxObstacleHeight 48: exit = %d, want %d; stdout=%s stderr=%s", code, exitOK, stdout, stderr)
	}
	if code, _, stderr := probeLine("-config", properties("tall")); code != exitError || !strings.Contains(stderr, "MaxObstacleHeight") {
		t.Fatalf("unreadable MaxObstacleHeight: exit = %d, want %d naming the key; stderr=%s", code, exitError, stderr)
	}
}
