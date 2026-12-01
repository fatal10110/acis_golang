package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fatal10110/acis_golang/internal/datadiff"
	"github.com/fatal10110/acis_golang/internal/testsupport/datapack"
)

// foundPathDump is the Java-captured found-path oracle (#4791): height,
// canmove and path queries out of and into ten live pathfinding hotspots, 174
// of its path queries routed. See testdata/oracle/README.md.
var foundPathDump = filepath.Join("testdata", "oracle", "java_found_paths.dump")

// writeGeoConfig writes a geoengine.properties with the shipped pathfinding
// weights plus extra lines, and returns its path.
func writeGeoConfig(t *testing.T, extra string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "geoengine.properties")
	text := "MoveWeight = 10\nMoveWeightDiag = 14\nObstacleWeight = 30\nHeuristicWeight = 12\nMaxIterations = 10000\n" + extra
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// TestFoundPathOracleReferenceModeMatchesExactly replays the found-path oracle
// with PathfindMode = reference and requires every answer, including each
// routed path's cost and waypoints, to match. Local only: CI has no geodata.
func TestFoundPathOracleReferenceModeMatchesExactly(t *testing.T) {
	geodata := datapack.Geodata(t)
	raw, err := os.ReadFile(foundPathDump)
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(raw), "found=true"); n < 150 {
		t.Fatalf("oracle dump holds %d routed path queries, want at least 150", n)
	}

	var stdout, stderr bytes.Buffer
	cfg := writeGeoConfig(t, "PathfindMode = reference\n")
	code := run([]string{"-geodata", geodata, "-geotype", "L2OFF", "-config", cfg, "-expected-dump", foundPathDump}, &stdout, &stderr)
	if code != exitOK || !strings.Contains(stdout.String(), "agreement=100.00%") {
		t.Fatalf("reference-mode replay exit = %d, want %d:\n%.4000s\n%.1000s", code, exitOK, stdout.String(), stderr.String())
	}
}

// TestFoundPathOracleDefaultModeAgreesOnReachability replays the found-path
// oracle with the default search. Its waypoints and cost are a recorded
// parity exception (#4791), so only those two path fields are left out: every
// height, canmove and found answer must still match.
func TestFoundPathOracleDefaultModeAgreesOnReachability(t *testing.T) {
	geodata := datapack.Geodata(t)
	got := filepath.Join(t.TempDir(), "got.dump")

	var stdout, stderr bytes.Buffer
	code := run([]string{"-geodata", geodata, "-geotype", "L2OFF", "-config", writeGeoConfig(t, ""), "-expected-dump", foundPathDump, "-dump", got}, &stdout, &stderr)
	if code == exitError {
		t.Fatalf("default-mode replay exit = %d:\n%s", code, stderr.String())
	}

	want := readReachability(t, foundPathDump)
	report, err := datadiff.Compare(want, readReachability(t, got))
	if err != nil {
		t.Fatal(err)
	}
	if !report.Equal() {
		t.Fatalf("default mode disagrees on reachability: %.4000v", report)
	}
	if n := strings.Count(stdout.String(), "field points:"); n == 0 {
		t.Fatal("default mode matched every reference waypoint; the parity exception is stale")
	}
}

// readReachability reads a dump without the path cost and waypoint fields.
func readReachability(t *testing.T, path string) []datadiff.Record {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	records, err := datadiff.ReadDump(f)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range records {
		delete(r.Fields, "cost")
		delete(r.Fields, "points")
	}
	return records
}
