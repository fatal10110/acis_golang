package pathfind

import (
	"bytes"
	"strings"
	"testing"

	"github.com/fatal10110/acis_golang/internal/config"
	"github.com/rs/zerolog"
)

func optionsWithWarnings(t *testing.T, text string) (Options, string) {
	t.Helper()
	props, err := config.ParseString(text)
	if err != nil {
		t.Fatalf("ParseString(): %v", err)
	}
	var output bytes.Buffer
	props = props.WithLogger(zerolog.New(&output))

	got, err := OptionsFromProperties(props)
	if err != nil {
		t.Fatalf("OptionsFromProperties(): %v", err)
	}
	return got, output.String()
}

// PathfindMode is optional: the shipped file never carries it, so its absence
// must not warn on every boot. It keeps the default search.
func TestOptionsFromPropertiesPathfindModeOptional(t *testing.T) {
	const shipped = "MoveWeight = 10\nMoveWeightDiag = 14\nObstacleWeight = 30\nHeuristicWeight = 12\nMaxIterations = 10000\n"

	t.Run("shipped keys", func(t *testing.T) {
		got, log := optionsWithWarnings(t, shipped)
		if got.Mode != ModeBidirectional {
			t.Fatalf("Mode = %d, want default %d", got.Mode, ModeBidirectional)
		}
		if strings.Contains(log, "config property missing") {
			t.Fatalf("missing-property warning logged: %s", log)
		}
	})

	t.Run("other keys still warn", func(t *testing.T) {
		got, log := optionsWithWarnings(t, "")
		if got != DefaultOptions() {
			t.Fatalf("OptionsFromProperties() = %#v, want %#v", got, DefaultOptions())
		}
		if !strings.Contains(log, `"key":"MoveWeight"`) {
			t.Fatalf("missing MoveWeight did not warn: %s", log)
		}
		if strings.Contains(log, "PathfindMode") {
			t.Fatalf("PathfindMode warned: %s", log)
		}
	})
}

func TestOptionsFromPropertiesPathfindMode(t *testing.T) {
	for _, tc := range []struct {
		value string
		want  Mode
	}{
		{value: "bidirectional", want: ModeBidirectional},
		{value: "reference", want: ModeReference},
	} {
		props, err := config.ParseString("PathfindMode = " + tc.value + "\n")
		if err != nil {
			t.Fatalf("ParseString(): %v", err)
		}
		got, err := OptionsFromProperties(props)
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
		if _, err := OptionsFromProperties(props); err == nil || !strings.Contains(err.Error(), "PathfindMode") {
			t.Fatalf("PathfindMode=%q: err = %v, want a PathfindMode error", value, err)
		}
	}
}
