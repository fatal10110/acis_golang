package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/app"
)

// TestLoadHeroMinMatches pins OlyMinMatchesToBeClassed: the shipped 9, the
// reference default 5 when unset, and a malformed value failing the load.
// The hero election and the Olympiad take the same value.
func TestLoadHeroMinMatches(t *testing.T) {
	dir := t.TempDir()
	empty := writeProps(t, "")
	for _, tt := range []struct {
		name, props string
		want        int
		wantErr     bool
	}{
		{name: "shipped", props: "# Minimum matches.\nOlyMinMatchesToBeClassed = 9\n", want: 9},
		{name: "empty", props: "", want: 5},
		{name: "malformed", props: "OlyMinMatchesToBeClassed = nine\n", wantErr: true},
	} {
		path := filepath.Join(dir, tt.name+".properties")
		if err := os.WriteFile(path, []byte(tt.props), 0o600); err != nil {
			t.Fatal(err)
		}
		cfg, err := loadSocialConfig(readFiles(t, app.Paths{
			ConfigPath:        empty,
			PlayersConfigPath: empty,
			NpcsConfigPath:    empty,
			ClansConfigPath:   empty,
			SiegeConfigPath:   empty,
			EventsConfigPath:  path,
		}), app.GameplayConfig{})
		got := cfg.HeroMinMatches
		if tt.wantErr {
			if err == nil {
				t.Errorf("%s: HeroMinMatches = %d, nil; want an error", tt.name, got)
			}
			continue
		}
		if err != nil || got != tt.want || cfg.Olympiad.MinMatches != tt.want {
			t.Errorf("%s: HeroMinMatches = %d, Olympiad.MinMatches = %d, %v; want %d", tt.name, got, cfg.Olympiad.MinMatches, err, tt.want)
		}
	}
}
