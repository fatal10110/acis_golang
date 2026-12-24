package main

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/rs/zerolog"

	"github.com/fatal10110/acis_golang/internal/config"
	"github.com/fatal10110/acis_golang/internal/gameserver/app"
	"github.com/fatal10110/acis_golang/internal/testsupport/datapack"
)

// TestGameServerConfigRangeChecksLoginPort: the port the game server dials
// the login server on must be a usable port, else config loading fails with
// an error naming the key (#4705).
func TestGameServerConfigRangeChecksLoginPort(t *testing.T) {
	hex, err := config.ParseString("ServerID = 1\nHexID = -7fff\n")
	if err != nil {
		t.Fatal(err)
	}
	load := func(value string) (app.ServerConfig, error) {
		props, err := config.ParseString("LoginPort = " + value + "\n")
		if err != nil {
			t.Fatal(err)
		}
		return gameServerConfigFromProperties(props, hex)
	}
	for _, value := range []string{"1", "65535"} {
		cfg, err := load(value)
		if err != nil || cfg.LoginAddr != "127.0.0.1:"+value {
			t.Errorf("LoginPort = %s: LoginAddr = %q, error = %v", value, cfg.LoginAddr, err)
		}
	}
	for _, value := range []string{"-1", "0", "65536"} {
		if _, err := load(value); err == nil || !strings.Contains(err.Error(), "LoginPort") {
			t.Errorf("LoginPort = %s: error = %v, want a LoginPort error", value, err)
		}
	}
}

// shippedConfigPaths names the files of the config directory dir.
func shippedConfigPaths(t *testing.T, dir string) app.Paths {
	file := func(name string) string { return filepath.Join(dir, name) }
	return app.Paths{
		ConfigPath:        file("server.properties"),
		PlayersConfigPath: file("players.properties"),
		GeoConfigPath:     file("geoengine.properties"),
		NpcsConfigPath:    file("npcs.properties"),
		ClansConfigPath:   file("clans.properties"),
		EventsConfigPath:  file("events.properties"),
		SiegeConfigPath:   file("siege.properties"),
		DataRoot:          t.TempDir(),
	}
}

// forShippedConfigs runs check once per shipped config directory: the docker
// bundle and, where it is checked out, the reference's.
func forShippedConfigs(t *testing.T, check func(t *testing.T, paths app.Paths)) {
	t.Run("docker", func(t *testing.T) {
		check(t, shippedConfigPaths(t, configBundle))
	})
	t.Run("reference", func(t *testing.T) {
		root := datapack.Reference(t, "config/server.properties")
		check(t, shippedConfigPaths(t, filepath.Join(root, "config")))
	})
}

// TestShippedGameServerConfigsLoad: every loader takes the shipped files,
// and none of them holds a bool value that is neither true nor false.
func TestShippedGameServerConfigsLoad(t *testing.T) {
	forShippedConfigs(t, func(t *testing.T, paths app.Paths) {
		var logged bytes.Buffer
		runFileLoaders(t, paths, zerolog.New(&logged))
		hex, err := config.ParseString("ServerID = 1\nHexID = -7fff\n")
		if err != nil {
			t.Fatal(err)
		}
		server, err := config.LoadFile(paths.ConfigPath, zerolog.New(&logged))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := gameServerConfigFromProperties(server, hex); err != nil {
			t.Errorf("server.properties does not load: %v", err)
		}
		for line := range strings.Lines(logged.String()) {
			if strings.Contains(line, "neither true nor false") {
				t.Errorf("bad bool value in a shipped file: %s", line)
			}
		}
	})
}

// TestMissingKeysTakeShippedValues: a file without one of the death drop
// keys, the clan warehouse size or the clan join penalty gets what the
// shipped files set (#4705).
func TestMissingKeysTakeShippedValues(t *testing.T) {
	forShippedConfigs(t, func(t *testing.T, shipped app.Paths) {
		empty := shippedConfigPaths(t, t.TempDir())
		for _, path := range []string{
			empty.ConfigPath, empty.PlayersConfigPath, empty.ClansConfigPath,
			empty.NpcsConfigPath, empty.GeoConfigPath, empty.EventsConfigPath, empty.SiegeConfigPath,
		} {
			writeEmpty(t, path)
		}
		read := func(paths app.Paths) []any {
			files := readFiles(t, paths)
			drops, err := loadDeathDropRules(files)
			if err != nil {
				t.Fatal(err)
			}
			slots, err := loadStorageSlots(files)
			if err != nil {
				t.Fatal(err)
			}
			clans, err := loadClanConfig(files)
			if err != nil {
				t.Fatal(err)
			}
			return []any{drops.Monster, drops.Karma, slots.ClanWarehouse, clans.JoinDays}
		}
		if got, want := read(empty), read(shipped); !reflect.DeepEqual(got, want) {
			t.Errorf("missing keys give %+v, the shipped files %+v", got, want)
		}
	})
}

func writeEmpty(t *testing.T, path string) {
	t.Helper()
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
}
