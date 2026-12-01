package pathfind

import (
	"fmt"
	"math"

	"github.com/fatal10110/acis_golang/internal/config"
	"github.com/fatal10110/acis_golang/internal/gameserver/geo/block"
)

const (
	defaultMoveWeight      = 10
	defaultMoveWeightDiag  = 14
	defaultObstacleWeight  = 30
	defaultHeuristicWeight = 12
	defaultMaxIterations   = 10000
)

// Options controls path search costs and limits loaded from geoengine.properties.
type Options struct {
	MoveWeight      int
	MoveWeightDiag  int
	ObstacleWeight  int
	HeuristicWeight int
	MaxIterations   int

	// Mode selects the search. The file key is PathfindMode.
	Mode Mode
}

// Mode is a path search algorithm. Every mode answers reachability the same
// way; they differ in the waypoints and cost of a found route.
type Mode uint8

const (
	// ModeBidirectional searches from both ends with a bounded any-angle
	// parent shortcut and stops at the first frontier meet, including
	// queued nodes. It is the default: parity exception #4791 (same
	// connectivity as ModeReference, different waypoints and cost, and a
	// different found answer near MaxIterations).
	ModeBidirectional Mode = iota
	// ModeForward is ModeBidirectional's single-frontier form.
	ModeForward
	// ModeReference is plain A* over cells: one frontier ordered by f alone,
	// every step parented on the expanding cell, and a queued or expanded
	// cell never revisited. Its routes and costs are the client-visible
	// reference ones (#4791).
	ModeReference
)

// modeNames are the PathfindMode values a file may set.
var modeNames = map[string]Mode{
	"bidirectional": ModeBidirectional,
	"reference":     ModeReference,
}

// DefaultOptions returns the shipped pathfinding defaults.
func DefaultOptions() Options {
	return Options{
		MoveWeight:      defaultMoveWeight,
		MoveWeightDiag:  defaultMoveWeightDiag,
		ObstacleWeight:  defaultObstacleWeight,
		HeuristicWeight: defaultHeuristicWeight,
		MaxIterations:   defaultMaxIterations,
		// Parity exception #4791: see ModeBidirectional.
		Mode: ModeBidirectional,
	}
}

// OptionsFromProperties reads pathfinding options from geoengine.properties semantics.
// PathfindMode is optional: the shipped file does not carry it, so an absent
// key keeps the default without a warning, and an unknown value is an error.
func OptionsFromProperties(props *config.Properties) (Options, error) {
	if props == nil {
		return DefaultOptions(), nil
	}

	options := DefaultOptions()
	f := config.NewFields(props, "geo/pathfind")
	options.MoveWeight = f.Int("MoveWeight", options.MoveWeight)
	options.MoveWeightDiag = f.Int("MoveWeightDiag", options.MoveWeightDiag)
	options.ObstacleWeight = f.Int("ObstacleWeight", options.ObstacleWeight)
	options.HeuristicWeight = f.Int("HeuristicWeight", options.HeuristicWeight)
	options.MaxIterations = f.Int("MaxIterations", options.MaxIterations)
	if raw, ok := props.Lookup("PathfindMode"); ok {
		mode, known := modeNames[raw]
		if !known {
			f.Fail(fmt.Errorf("PathfindMode %q: want bidirectional or reference", raw))
		}
		options.Mode = mode
	}
	if err := f.Err(); err != nil {
		return Options{}, err
	}
	return options, nil
}

// stepWeight is the cost of one grid step onto a cell with the given NSWE
// mask: a fully open cell costs the move weight, any other the obstacle
// weight, each in its diagonal form for a diagonal step.
func (o Options) stepWeight(nswe block.NSWE, diagonal bool) int {
	switch {
	case nswe == block.AllDirections && diagonal:
		return o.MoveWeightDiag
	case nswe == block.AllDirections:
		return o.MoveWeight
	case diagonal:
		return o.obstacleWeightDiag()
	default:
		return o.ObstacleWeight
	}
}

func (o Options) obstacleWeightDiag() int {
	return int(float64(o.ObstacleWeight) * math.Sqrt2)
}
