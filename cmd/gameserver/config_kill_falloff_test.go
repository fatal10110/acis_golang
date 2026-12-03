package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fatal10110/acis_golang/internal/config"
	"github.com/fatal10110/acis_golang/internal/gameserver/app"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/rs/zerolog"
)

// killRewardsFrom loads the kill reward settings from a server.properties
// body beside an empty players.properties.
func killRewardsFrom(t *testing.T, body string) (player.KillLevelFalloff, error) {
	t.Helper()
	dir := t.TempDir()
	players := filepath.Join(dir, "players.properties")
	server := filepath.Join(dir, "server.properties")
	if err := os.WriteFile(players, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(server, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	props, err := config.LoadFile(server, config.StderrLogger())
	if err != nil {
		t.Fatal(err)
	}
	got, err := provideKillRewardConfig(app.Paths{PlayersConfigPath: players}, props, &app.Data{}, zerolog.Nop())
	if err != nil {
		return player.KillLevelFalloff{}, err
	}
	return got.Settings.Settings().KillFalloff, nil
}

// TestKillRewardConfigReadsLevelFalloff pins KillLevelPenaltyLevelGap and
// KillLevelPenaltyFactor into the kill rewards: missing keys give the stock
// 5 and exactly 5/6, and set ones are read as written.
func TestKillRewardConfigReadsLevelFalloff(t *testing.T) {
	for _, tc := range []struct {
		body string
		want player.KillLevelFalloff
	}{
		{"", player.KillLevelFalloff{LevelGap: 5, Factor: 5.0 / 6.0}},
		{"KillLevelPenaltyLevelGap = 0\nKillLevelPenaltyFactor = 1\n", player.KillLevelFalloff{LevelGap: 0, Factor: 1}},
		{"KillLevelPenaltyLevelGap = 12\nKillLevelPenaltyFactor = 0.95\n", player.KillLevelFalloff{LevelGap: 12, Factor: 0.95}},
	} {
		got, err := killRewardsFrom(t, tc.body)
		if err != nil {
			t.Fatalf("load %q: %v", tc.body, err)
		}
		if got != tc.want {
			t.Fatalf("load %q falloff = %+v, want %+v", tc.body, got, tc.want)
		}
	}
}

// TestKillRewardConfigRefusesBadLevelFalloff fails the load, naming the
// key, on a negative gap, a factor outside (0, 1] or an unreadable value.
func TestKillRewardConfigRefusesBadLevelFalloff(t *testing.T) {
	for _, tc := range []struct{ body, key string }{
		{"KillLevelPenaltyLevelGap = -1\n", "KillLevelPenaltyLevelGap"},
		{"KillLevelPenaltyLevelGap = far\n", "KillLevelPenaltyLevelGap"},
		{"KillLevelPenaltyFactor = 0\n", "KillLevelPenaltyFactor"},
		{"KillLevelPenaltyFactor = -0.5\n", "KillLevelPenaltyFactor"},
		{"KillLevelPenaltyFactor = 1.01\n", "KillLevelPenaltyFactor"},
		{"KillLevelPenaltyFactor = NaN\n", "KillLevelPenaltyFactor"},
		{"KillLevelPenaltyFactor = half\n", "KillLevelPenaltyFactor"},
	} {
		_, err := killRewardsFrom(t, tc.body)
		if err == nil || !strings.Contains(err.Error(), tc.key) {
			t.Fatalf("load %q error = %v, want one naming %s", tc.body, err, tc.key)
		}
	}
}

// TestConfigBundleKillFalloffIsStock pins the shipped server.properties
// falloff to the stock 5 and 5/6 to the last bit, so a default install pays
// what a missing key would.
func TestConfigBundleKillFalloffIsStock(t *testing.T) {
	got, err := killLevelFalloff(loadProps(t, filepath.Join(configBundle, "server.properties")))
	if err != nil {
		t.Fatal(err)
	}
	if want := (player.KillLevelFalloff{LevelGap: player.DefaultKillLevelGap, Factor: player.DefaultKillLevelFactor}); got != want {
		t.Fatalf("bundle falloff = %+v, want %+v", got, want)
	}
}
