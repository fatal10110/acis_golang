package geodata

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/fatal10110/acis_golang/shared/geo/block"
	"github.com/fatal10110/acis_golang/shared/geo/engine"
	"github.com/fatal10110/acis_golang/shared/geo/reader"
)

// GeoType selects which geodata region-file format LoadEngine reads.
type GeoType string

const (
	L2OFF GeoType = "L2OFF"
	L2J   GeoType = "L2J"
)

// Region names one geodata region tile by its file coordinates.
type Region struct {
	X, Y int
}

// LoadRegions builds a geo Engine from exactly the listed region files at
// boot: every listed region is
// loaded from dir, every other tile keeps the engine's Null-block fallback
// even when its file is on disk. It logs the loaded count, then fails when
// any listed region could not be read or decoded (missing, unreadable, or
// malformed), naming each failed file plus dir and geoType, so the
// caller stops the boot. A nil log logs nothing.
func LoadRegions(dir string, geoType GeoType, regions []Region, log *slog.Logger, options ...engine.Options) (*engine.Engine, error) {
	log = orDiscard(log)
	if !geoType.Valid() {
		return nil, fmt.Errorf("geodata: unknown geodata type %q", geoType)
	}

	e := engine.New(options...)
	loaded := 0
	var failures []string
	for _, r := range regions {
		path := RegionPath(dir, geoType, r.X, r.Y)
		if err := loadRegion(e, path, geoType, r.X, r.Y, log); err != nil {
			log.Error("error loading geodata region file", "error", err, "region_file", path)
			failures = append(failures, fmt.Sprintf("%d_%d (%s): %v", r.X, r.Y, path, err))
			continue
		}
		loaded++
	}
	log.Info("geodata region files loaded", "region_files", loaded, "geodata_type", string(geoType))

	if len(failures) > 0 {
		return nil, fmt.Errorf("geodata: failed to load %d %s region files listed in geoengine.properties (GeoDataPath %s, GeoDataType %s); the server will not start until every listed region loads: %s",
			len(failures), geoType, dir, geoType, strings.Join(failures, "; "))
	}
	return e, nil
}

// LoadEngine builds a geo Engine from every region file present in dir,
// named per geoType's convention (L2OFF: "x_y_conv.dat"; L2J: "x_y.l2j").
// A region tile with no file on disk is left unloaded, answered by the
// engine's Null-block fallback, the same as any never-configured region.
// It is geoprobe's "load whatever exists" mode; the gameserver boot loads the
// geoengine.properties region list through LoadRegions instead. A nil log
// logs nothing.
func LoadEngine(dir string, geoType GeoType, log *slog.Logger, options ...engine.Options) (*engine.Engine, error) {
	log = orDiscard(log)
	if !geoType.Valid() {
		return nil, fmt.Errorf("geodata: unknown geodata type %q", geoType)
	}

	e := engine.New(options...)
	for x := engine.TileXMin; x <= engine.TileXMax; x++ {
		for y := engine.TileYMin; y <= engine.TileYMax; y++ {
			err := loadRegion(e, RegionPath(dir, geoType, x, y), geoType, x, y, log)
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			if err != nil {
				return nil, fmt.Errorf("geodata: load region %d_%d: %w", x, y, err)
			}
		}
	}
	return e, nil
}

// Valid reports whether t names a geodata format the server reads.
func (t GeoType) Valid() bool {
	return t == L2OFF || t == L2J
}

// loadRegion reads one region file into e. A file with unread trailing bytes
// still loads, with a warning.
func loadRegion(e *engine.Engine, path string, geoType GeoType, x, y int, log *slog.Logger) error {
	blocks, trailing, err := readRegion(path, geoType)
	if err != nil {
		return err
	}
	if trailing > 0 {
		log.Warn("geodata region has trailing bytes", "region_x", x, "region_y", y, "trailing_bytes", trailing)
	}
	return e.SetRegion(x, y, blocks)
}

// orDiscard returns log, or a logger that discards everything when log is nil.
func orDiscard(log *slog.Logger) *slog.Logger {
	if log == nil {
		return slog.New(slog.DiscardHandler)
	}
	return log
}

// RegionPath returns the file of region (x, y) in dir for geoType.
func RegionPath(dir string, geoType GeoType, x, y int) string {
	if geoType == L2J {
		return filepath.Join(dir, fmt.Sprintf("%d_%d.l2j", x, y))
	}
	return filepath.Join(dir, fmt.Sprintf("%d_%d_conv.dat", x, y))
}

// readRegion returns the region alongside the count of unread trailing bytes
// in its file, which only the L2OFF format reports.
func readRegion(path string, geoType GeoType) (*block.Region, int, error) {
	if geoType == L2J {
		f, err := os.Open(path)
		if err != nil {
			return nil, 0, err
		}
		defer f.Close()
		region, err := reader.ReadL2J(f)
		return region, 0, err
	}
	return reader.ReadL2OFF(path)
}
