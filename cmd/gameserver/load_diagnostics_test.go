package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/rs/zerolog"
)

// TestLoadDiagnosticsSummary: each loader's warn-or-worse records are
// counted under its name, lower levels are not, every record still reaches
// the base logger, and the summary is one line, at warn level only when a
// loader logged a diagnostic.
func TestLoadDiagnosticsSummary(t *testing.T) {
	t.Parallel()
	var out bytes.Buffer
	diag := newLoadDiagnostics(zerolog.New(&out))
	items := diag.logger("items")
	npcs := diag.logger("npcs")
	items.Info().Msg("info")
	items.Debug().Msg("debug")
	items.Warn().Msg("skipped")
	npcs.Error().Msg("bad")
	npcs.Warn().Msg("skipped")
	diag.logSummary()

	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 6 {
		t.Fatalf("log lines = %d, want 5 passed through and 1 summary:\n%s", len(lines), out.String())
	}
	msg := `,"` + zerolog.MessageFieldName + `":`
	want := `{"level":"warn","items":1,"npcs":2,"total":3` + msg + `"game data load diagnostics"}`
	if lines[5] != want {
		t.Errorf("summary = %s, want %s", lines[5], want)
	}

	out.Reset()
	clean := newLoadDiagnostics(zerolog.New(&out))
	skills := clean.logger("skills")
	skills.Info().Msg("loaded")
	clean.logSummary()
	if got, want := strings.TrimSpace(out.String()), `{"level":"info"`+msg+`"loaded"}`+"\n"+`{"level":"info","skills":0,"total":0`+msg+`"game data load diagnostics"}`; got != want {
		t.Errorf("clean log = %s, want %s", got, want)
	}
}
