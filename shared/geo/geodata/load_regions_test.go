package geodata

import (
	"bytes"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fatal10110/acis_golang/shared/geo/engine"
)

func TestLoadRegions(t *testing.T) {
	listedX, listedY := engine.TileXMin, engine.TileYMin
	listed := []Region{{X: listedX, Y: listedY}}
	inListed := func() (int, int) { return engine.WorldX(0), engine.WorldY(0) }

	t.Run("loads every listed region and logs the count", func(t *testing.T) {
		dir := t.TempDir()
		writeFlatL2OFF(t, dir, listedX, listedY, 80)

		var logs bytes.Buffer
		e, err := LoadRegions(dir, L2OFF, listed, slog.New(slog.NewJSONHandler(&logs, nil)))
		if err != nil {
			t.Fatalf("LoadRegions(): %v", err)
		}
		x, y := inListed()
		if got := e.Height(x, y, 0); got != 80 {
			t.Errorf("Height() in listed region = %d, want 80", got)
		}
		if out := logs.String(); !strings.Contains(out, `"region_files":1`) || !strings.Contains(out, `"geodata_type":"L2OFF"`) {
			t.Errorf("log = %s, want region_files 1 for L2OFF", out)
		}
	})

	t.Run("an unlisted region file on disk stays null", func(t *testing.T) {
		dir := t.TempDir()
		writeFlatL2OFF(t, dir, listedX, listedY, 80)

		e, err := LoadRegions(dir, L2OFF, nil, slog.New(slog.DiscardHandler))
		if err != nil {
			t.Fatalf("LoadRegions(): %v", err)
		}
		x, y := inListed()
		if got := e.Height(x, y, 4321); got != 4321 {
			t.Errorf("Height() in unlisted region = %d, want unchanged worldZ 4321", got)
		}
	})

	t.Run("loads a listed L2J region", func(t *testing.T) {
		dir := t.TempDir()
		writeFlatL2J(t, dir, listedX, listedY, -40)

		e, err := LoadRegions(dir, L2J, listed, slog.New(slog.DiscardHandler))
		if err != nil {
			t.Fatalf("LoadRegions(): %v", err)
		}
		x, y := inListed()
		if got := e.Height(x, y, 0); got != -40 {
			t.Errorf("Height() = %d, want -40", got)
		}
	})

	t.Run("a missing listed region fails naming every failed file", func(t *testing.T) {
		dir := t.TempDir()
		writeFlatL2OFF(t, dir, listedX, listedY, 80)
		regions := append([]Region{}, listed...)
		regions = append(regions, Region{X: 17, Y: 25}, Region{X: 22, Y: 16})

		var logs bytes.Buffer
		_, err := LoadRegions(dir, L2OFF, regions, slog.New(slog.NewJSONHandler(&logs, nil)))
		if err == nil {
			t.Fatal("LoadRegions() error = nil, want error for missing listed regions")
		}
		msg := err.Error()
		for _, want := range []string{
			"failed to load 2 L2OFF region files",
			filepath.Join(dir, "17_25_conv.dat"),
			filepath.Join(dir, "22_16_conv.dat"),
			"GeoDataPath " + dir,
			"GeoDataType L2OFF",
		} {
			if !strings.Contains(msg, want) {
				t.Errorf("error %q does not contain %q", msg, want)
			}
		}
		if strings.Contains(msg, filepath.Join(dir, "16_10_conv.dat")) {
			t.Errorf("error %q names the region that loaded", msg)
		}
		if out := logs.String(); !strings.Contains(out, `"region_files":1`) {
			t.Errorf("log = %s, want the loaded count reported before failing", out)
		}
	})

	t.Run("a malformed listed region fails", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, fileNameFor(L2OFF, listedX, listedY))
		if err := os.WriteFile(path, []byte("too short"), 0o600); err != nil {
			t.Fatal(err)
		}
		_, err := LoadRegions(dir, L2OFF, listed, slog.New(slog.DiscardHandler))
		if err == nil || !strings.Contains(err.Error(), path) {
			t.Fatalf("LoadRegions() error = %v, want failure naming %s", err, path)
		}
	})

	t.Run("an unreadable listed region fails", func(t *testing.T) {
		if os.Geteuid() == 0 {
			t.Skip("root reads files regardless of mode")
		}
		dir := t.TempDir()
		writeFlatL2OFF(t, dir, listedX, listedY, 80)
		path := filepath.Join(dir, fileNameFor(L2OFF, listedX, listedY))
		if err := os.Chmod(path, 0); err != nil {
			t.Fatal(err)
		}
		_, err := LoadRegions(dir, L2OFF, listed, slog.New(slog.DiscardHandler))
		if err == nil || !strings.Contains(err.Error(), "permission denied") {
			t.Fatalf("LoadRegions() error = %v, want permission failure", err)
		}
	})

	t.Run("unknown geo type errors", func(t *testing.T) {
		if _, err := LoadRegions(t.TempDir(), "bogus", listed, slog.New(slog.DiscardHandler)); err == nil {
			t.Fatal("LoadRegions() error = nil, want error")
		}
	})
}
