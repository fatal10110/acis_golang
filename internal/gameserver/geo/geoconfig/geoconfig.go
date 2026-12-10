// Package geoconfig reads geoengine.properties into the plain values the
// shared geodata engine, region loader and pathfinder take.
package geoconfig

import (
	"fmt"

	"github.com/fatal10110/acis_golang/internal/config"
	"github.com/fatal10110/acis_golang/shared/geo/engine"
	"github.com/fatal10110/acis_golang/shared/geo/geodata"
	"github.com/fatal10110/acis_golang/shared/geo/pathfind"
)

// EngineOptions reads the geo-engine options. A nil props gives the defaults.
func EngineOptions(props *config.Properties) (engine.Options, error) {
	if props == nil {
		return engine.DefaultOptions(), nil
	}

	options := engine.DefaultOptions()
	var err error
	if options.MaxObstacleHeight, err = props.Int("MaxObstacleHeight", options.MaxObstacleHeight); err != nil {
		return engine.Options{}, fmt.Errorf("geo/engine: %w", err)
	}
	if options.PartOfCharacterHeight, err = props.Int("PartOfCharacterHeight", options.PartOfCharacterHeight); err != nil {
		return engine.Options{}, fmt.Errorf("geo/engine: %w", err)
	}
	return options, nil
}

// pathfindModes are the PathfindMode values a file may set.
var pathfindModes = map[string]pathfind.Mode{
	"bidirectional": pathfind.ModeBidirectional,
	"reference":     pathfind.ModeReference,
}

// PathfindOptions reads the path search options. A nil props gives the
// defaults. PathfindMode is optional: the shipped file does not carry it, so
// an absent key keeps the default without a warning, and an unknown value is
// an error.
func PathfindOptions(props *config.Properties) (pathfind.Options, error) {
	if props == nil {
		return pathfind.DefaultOptions(), nil
	}

	options := pathfind.DefaultOptions()
	f := config.NewFields(props, "geo/pathfind")
	options.MoveWeight = f.Int("MoveWeight", options.MoveWeight)
	options.MoveWeightDiag = f.Int("MoveWeightDiag", options.MoveWeightDiag)
	options.ObstacleWeight = f.Int("ObstacleWeight", options.ObstacleWeight)
	options.HeuristicWeight = f.Int("HeuristicWeight", options.HeuristicWeight)
	options.MaxIterations = f.Int("MaxIterations", options.MaxIterations)
	if raw, ok := props.Lookup("PathfindMode"); ok {
		mode, known := pathfindModes[raw]
		if !known {
			f.Fail(fmt.Errorf("PathfindMode %q: want bidirectional or reference", raw))
		}
		options.Mode = mode
	}
	if err := f.Err(); err != nil {
		return pathfind.Options{}, err
	}
	return options, nil
}

// ListedRegions returns the region tiles the file enables, in tile order:
// every in-range tile whose exact "X_Y" key is present, whatever its value; a
// commented-out "#X_Y" line is no key and leaves the tile unlisted. A nil
// props lists none.
func ListedRegions(props *config.Properties) []geodata.Region {
	if props == nil {
		return nil
	}
	var regions []geodata.Region
	for x := engine.TileXMin; x <= engine.TileXMax; x++ {
		for y := engine.TileYMin; y <= engine.TileYMax; y++ {
			if _, ok := props.Lookup(fmt.Sprintf("%d_%d", x, y)); ok {
				regions = append(regions, geodata.Region{X: x, Y: y})
			}
		}
	}
	return regions
}
