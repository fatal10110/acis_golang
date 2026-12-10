package geoconfig

import (
	"bytes"
	"reflect"
	"strings"
	"testing"

	"github.com/fatal10110/acis_golang/internal/config"
	"github.com/fatal10110/acis_golang/shared/geo/engine"
	"github.com/fatal10110/acis_golang/shared/geo/geodata"
	"github.com/fatal10110/acis_golang/shared/geo/pathfind"
	"github.com/rs/zerolog"
)

func TestEngineOptions(t *testing.T) {
	props, err := config.ParseString("MaxObstacleHeight = 40\nPartOfCharacterHeight = 60\n")
	if err != nil {
		t.Fatalf("ParseString(): %v", err)
	}
	got, err := EngineOptions(props)
	if err != nil {
		t.Fatalf("EngineOptions(): %v", err)
	}
	if want := (engine.Options{MaxObstacleHeight: 40, PartOfCharacterHeight: 60}); got != want {
		t.Fatalf("EngineOptions() = %#v, want %#v", got, want)
	}

	if got, err := EngineOptions(nil); err != nil || got != engine.DefaultOptions() {
		t.Fatalf("EngineOptions(nil) = %#v, %v, want the defaults", got, err)
	}

	for _, key := range []string{"MaxObstacleHeight", "PartOfCharacterHeight"} {
		props, err := config.ParseString(key + " = nope\n")
		if err != nil {
			t.Fatalf("ParseString(): %v", err)
		}
		if _, err := EngineOptions(props); err == nil || !strings.HasPrefix(err.Error(), "geo/engine: ") {
			t.Fatalf("bad %s: err = %v, want a geo/engine error", key, err)
		}
	}
}

// TestListedRegions pins the reference GeoEngine region selection
// (props.containsKey(rx + "_" + ry) over the tile range): a bare or valued
// "X_Y" key enables its tile, a "#X_Y" comment line and an out-of-range key
// do not, and unrelated keys are ignored.
func TestListedRegions(t *testing.T) {
	props, err := config.ParseString(`
GeoDataPath = ./data/geodata/
GeoDataType = L2OFF
16_10
16_11 = yes
#16_13 - not supported by L2 client
17_25
10_10
26_25
26_26
016_12
`)
	if err != nil {
		t.Fatal(err)
	}

	got := ListedRegions(props)
	want := []geodata.Region{{X: 16, Y: 10}, {X: 16, Y: 11}, {X: 17, Y: 25}, {X: 26, Y: 25}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ListedRegions() = %v, want %v", got, want)
	}

	if got := ListedRegions(nil); got != nil {
		t.Errorf("ListedRegions(nil) = %v, want nil", got)
	}
}

func TestPathfindOptions(t *testing.T) {
	props, err := config.ParseString(`
MoveWeight = 11
MoveWeightDiag = 15
ObstacleWeight = 31
HeuristicWeight = 13
MaxIterations = 1234
`)
	if err != nil {
		t.Fatalf("ParseString(): %v", err)
	}

	got, err := PathfindOptions(props)
	if err != nil {
		t.Fatalf("PathfindOptions(): %v", err)
	}

	want := pathfind.Options{
		MoveWeight:      11,
		MoveWeightDiag:  15,
		ObstacleWeight:  31,
		HeuristicWeight: 13,
		MaxIterations:   1234,
		Mode:            pathfind.ModeBidirectional,
	}
	if got != want {
		t.Fatalf("PathfindOptions() = %#v, want %#v", got, want)
	}
}

func TestPathfindOptionsDefaultsAndErrors(t *testing.T) {
	t.Run("defaults", func(t *testing.T) {
		props, err := config.ParseString("")
		if err != nil {
			t.Fatalf("ParseString(): %v", err)
		}

		got, err := PathfindOptions(props)
		if err != nil {
			t.Fatalf("PathfindOptions(): %v", err)
		}
		if got != pathfind.DefaultOptions() {
			t.Fatalf("PathfindOptions() = %#v, want %#v", got, pathfind.DefaultOptions())
		}
	})

	t.Run("invalid integer", func(t *testing.T) {
		props, err := config.ParseString("MoveWeight = nope\n")
		if err != nil {
			t.Fatalf("ParseString(): %v", err)
		}

		if _, err := PathfindOptions(props); err == nil {
			t.Fatal("PathfindOptions() error = nil, want error")
		}
	})
}

func optionsWithWarnings(t *testing.T, text string) (pathfind.Options, string) {
	t.Helper()
	props, err := config.ParseString(text)
	if err != nil {
		t.Fatalf("ParseString(): %v", err)
	}
	var output bytes.Buffer
	props = props.WithLogger(zerolog.New(&output))

	got, err := PathfindOptions(props)
	if err != nil {
		t.Fatalf("PathfindOptions(): %v", err)
	}
	return got, output.String()
}

// PathfindMode is optional: the shipped file never carries it, so its absence
// must not warn on every boot. It keeps the default search.
func TestPathfindOptionsModeOptional(t *testing.T) {
	const shipped = "MoveWeight = 10\nMoveWeightDiag = 14\nObstacleWeight = 30\nHeuristicWeight = 12\nMaxIterations = 10000\n"

	t.Run("shipped keys", func(t *testing.T) {
		got, log := optionsWithWarnings(t, shipped)
		if got.Mode != pathfind.ModeBidirectional {
			t.Fatalf("Mode = %d, want default %d", got.Mode, pathfind.ModeBidirectional)
		}
		if strings.Contains(log, "config property missing") {
			t.Fatalf("missing-property warning logged: %s", log)
		}
	})

	t.Run("other keys still warn", func(t *testing.T) {
		got, log := optionsWithWarnings(t, "")
		if got != pathfind.DefaultOptions() {
			t.Fatalf("PathfindOptions() = %#v, want %#v", got, pathfind.DefaultOptions())
		}
		if !strings.Contains(log, `"key":"MoveWeight"`) {
			t.Fatalf("missing MoveWeight did not warn: %s", log)
		}
		if strings.Contains(log, "PathfindMode") {
			t.Fatalf("PathfindMode warned: %s", log)
		}
	})
}

func TestPathfindOptionsMode(t *testing.T) {
	for _, tc := range []struct {
		value string
		want  pathfind.Mode
	}{
		{value: "bidirectional", want: pathfind.ModeBidirectional},
		{value: "reference", want: pathfind.ModeReference},
	} {
		props, err := config.ParseString("PathfindMode = " + tc.value + "\n")
		if err != nil {
			t.Fatalf("ParseString(): %v", err)
		}
		got, err := PathfindOptions(props)
		if err != nil {
			t.Fatalf("PathfindMode=%s: %v", tc.value, err)
		}
		if got.Mode != tc.want {
			t.Fatalf("PathfindMode=%s: Mode = %d, want %d", tc.value, got.Mode, tc.want)
		}
	}

	// The single-frontier form of the default search is not a file value, and
	// neither is any other word: boot fails instead of guessing.
	for _, value := range []string{"forward", "Reference", "astar", ""} {
		props, err := config.ParseString("PathfindMode = " + value + "\n")
		if err != nil {
			t.Fatalf("ParseString(): %v", err)
		}
		if _, err := PathfindOptions(props); err == nil || !strings.Contains(err.Error(), "PathfindMode") {
			t.Fatalf("PathfindMode=%q: err = %v, want a PathfindMode error", value, err)
		}
	}
}
