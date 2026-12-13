package geodata

import (
	"bytes"
	"encoding/binary"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/shared/geo/block"
	"github.com/fatal10110/acis_golang/shared/geo/engine"
)

var openRegions = []Region{{X: engine.TileXMin, Y: engine.TileYMin}, {X: engine.TileXMin + 1, Y: engine.TileYMin}}

// packedRegions writes openRegions with floors at 80 and 90 and packs them.
func packedRegions(t *testing.T) (dir, cachePath string) {
	t.Helper()
	dir = t.TempDir()
	writeMixedL2OFF(t, dir, openRegions[0].X, openRegions[0].Y, 80)
	writeMixedL2OFF(t, dir, openRegions[1].X, openRegions[1].Y, 90)
	cachePath = filepath.Join(t.TempDir(), "geodata.cache")
	if _, err := WriteCache(cachePath, dir, L2OFF, openRegions, nil); err != nil {
		t.Fatalf("WriteCache(): %v", err)
	}
	return dir, cachePath
}

// readIfPresent returns the file's bytes, or nil when there is no file.
func readIfPresent(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	return b
}

func fileCount(t *testing.T, dir string) int {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	return len(entries)
}

// TestOpenCache pins that an open serves the cache's regions, reports the
// checksum the file records, and only stats the region files: with their
// contents replaced at the same size and modification time, the cache still
// opens and answers as it was packed.
func TestOpenCache(t *testing.T) {
	dir, cachePath := packedRegions(t)
	packed := readIfPresent(t, cachePath)
	for _, r := range openRegions {
		path := RegionPath(dir, L2OFF, r.X, r.Y)
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, make([]byte, info.Size()), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(path, info.ModTime(), info.ModTime()); err != nil {
			t.Fatal(err)
		}
	}

	c, err := OpenCache(dir, L2OFF, openRegions, cachePath)
	if err != nil {
		t.Fatalf("OpenCache(): %v", err)
	}
	defer c.Close()
	if got, want := c.CRC(), binary.LittleEndian.Uint32(packed[20:]); got != want {
		t.Fatalf("CRC() = %08x, want the header's %08x", got, want)
	}
	for tile, want := range []int16{80, 90} {
		x, y := engine.WorldX(tile*block.RegionBlocksX*block.CellsX), engine.WorldY(0)
		if got := c.Engine.Height(x, y, 0); got != want {
			t.Fatalf("region %d Height() = %d, want %d", tile, got, want)
		}
	}
	c.Close()
	c.Close()
	if !bytes.Equal(readIfPresent(t, cachePath), packed) {
		t.Fatal("opening changed the cache file")
	}
}

// TestOpenCacheRefuses pins that a cache that cannot be used as it stands is
// an error, and that refusing it writes nothing.
func TestOpenCacheRefuses(t *testing.T) {
	rewrite := func(edit func(b []byte) []byte) func(t *testing.T, dir, cachePath string) {
		return func(t *testing.T, _, cachePath string) {
			if err := os.WriteFile(cachePath, edit(readIfPresent(t, cachePath)), 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
	firstRegion := func(dir string) string {
		return RegionPath(dir, L2OFF, openRegions[0].X, openRegions[0].Y)
	}
	for name, tc := range map[string]struct {
		spoil    func(t *testing.T, dir, cachePath string)
		geoType  GeoType
		regions  []Region
		notExist bool
	}{
		"missing cache": {
			spoil: func(t *testing.T, _, cachePath string) {
				if err := os.Remove(cachePath); err != nil {
					t.Fatal(err)
				}
			},
			notExist: true,
		},
		"stale source": {spoil: func(t *testing.T, dir, _ string) {
			later := time.Now().Add(time.Hour)
			if err := os.Chtimes(firstRegion(dir), later, later); err != nil {
				t.Fatal(err)
			}
		}},
		"missing listed source": {
			spoil: func(t *testing.T, dir, _ string) {
				if err := os.Remove(firstRegion(dir)); err != nil {
					t.Fatal(err)
				}
			},
			notExist: true,
		},
		"corrupt":             {spoil: rewrite(func(b []byte) []byte { b[len(b)-100] ^= 0x40; return b })},
		"truncated":           {spoil: rewrite(func(b []byte) []byte { return b[:len(b)/2] })},
		"shorter than header": {spoil: rewrite(func(b []byte) []byte { return b[:cacheHeaderSize-1] })},
		"foreign file":        {spoil: rewrite(func(b []byte) []byte { b[0] = 'X'; return b })},
		"older format": {spoil: rewrite(func(b []byte) []byte {
			binary.LittleEndian.PutUint32(b[8:], cacheVersion-1)
			return b
		})},
		"another region list": {regions: openRegions[:1]},
		"unknown type":        {geoType: "bogus"},
	} {
		t.Run(name, func(t *testing.T) {
			dir, cachePath := packedRegions(t)
			if tc.spoil != nil {
				tc.spoil(t, dir, cachePath)
			}
			geoType, regions := L2OFF, openRegions
			if tc.geoType != "" {
				geoType = tc.geoType
			}
			if tc.regions != nil {
				regions = tc.regions
			}
			before := readIfPresent(t, cachePath)
			files := fileCount(t, filepath.Dir(cachePath))

			c, err := OpenCache(dir, geoType, regions, cachePath)
			if err == nil {
				c.Close()
				t.Fatal("OpenCache() succeeded, want an error")
			}
			if tc.notExist && !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("OpenCache() error = %v, want os.ErrNotExist", err)
			}
			if after := readIfPresent(t, cachePath); !bytes.Equal(after, before) || (after == nil) != (before == nil) {
				t.Fatal("a refused open changed the cache file")
			}
			if got := fileCount(t, filepath.Dir(cachePath)); got != files {
				t.Fatalf("cache dir holds %d files after a refused open, had %d", got, files)
			}
		})
	}
}

// TestWriteCacheWarnsAboutTrailingBytes pins the write path's one message.
func TestWriteCacheWarnsAboutTrailingBytes(t *testing.T) {
	dir := t.TempDir()
	region := Region{X: 20, Y: 20}
	writeMixedL2OFF(t, dir, region.X, region.Y, 64)
	f, err := os.OpenFile(RegionPath(dir, L2OFF, region.X, region.Y), os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Write([]byte{1, 2, 3}); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	var logs bytes.Buffer
	if _, err := WriteCache(filepath.Join(t.TempDir(), "geodata.cache"), dir, L2OFF, []Region{region},
		slog.New(slog.NewJSONHandler(&logs, nil))); err != nil {
		t.Fatalf("WriteCache(): %v", err)
	}
	for _, want := range []string{`"level":"WARN"`, "geodata region has trailing bytes", `"region_x":20`, `"trailing_bytes":3`} {
		if !bytes.Contains(logs.Bytes(), []byte(want)) {
			t.Fatalf("log = %s, want %s", logs.String(), want)
		}
	}
}
