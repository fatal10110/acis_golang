package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rs/zerolog"

	"github.com/fatal10110/acis_golang/internal/gameserver/app"
)

// TestConfigLoadersWarnThroughTheirLogger: a config loader reports the
// missing-key warnings of its files to the logger they were read with,
// with no process-wide logger to install first.
func TestConfigLoadersWarnThroughTheirLogger(t *testing.T) {
	dir := t.TempDir()
	empty := func(name string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	paths := app.Paths{
		ConfigPath:        empty("server.properties"),
		PlayersConfigPath: empty("players.properties"),
		EventsConfigPath:  empty("events.properties"),
	}
	for name, load := range map[string]func(app.ConfigFiles) error{
		"loadPvPFlagOptions":    func(f app.ConfigFiles) error { _, err := loadPvPFlagOptions(f); return err },
		"loadPetConfig":         func(f app.ConfigFiles) error { _, err := loadPetConfig(f, app.GameplayConfig{}); return err },
		"loadSignsPriestConfig": func(f app.ConfigFiles) error { _, err := loadSignsPriestConfig(f); return err },
	} {
		var logged bytes.Buffer
		if err := load(readFilesTo(t, paths, zerolog.New(&logged))); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if !strings.Contains(logged.String(), "config property missing; using default value") {
			t.Errorf("%s: missing-key warnings did not reach its files' logger; got %q", name, logged.String())
		}
	}
}
