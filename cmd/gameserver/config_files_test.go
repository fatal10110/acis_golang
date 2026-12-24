package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/rs/zerolog"

	"github.com/fatal10110/acis_golang/internal/config"
	"github.com/fatal10110/acis_golang/internal/gameserver/app"
)

// readFiles reads the properties files paths names; a file it does not name
// stays nil.
func readFiles(t *testing.T, paths app.Paths) app.ConfigFiles {
	t.Helper()
	return readFilesTo(t, paths, zerolog.Nop())
}

// readFilesTo is readFiles with the files' warnings going to log.
func readFilesTo(t *testing.T, paths app.Paths, log zerolog.Logger) app.ConfigFiles {
	t.Helper()
	read := func(path string) *config.Properties {
		if path == "" {
			return nil
		}
		props, err := config.LoadFile(path, log)
		if err != nil {
			t.Fatal(err)
		}
		return props
	}
	return app.ConfigFiles{
		Server:    read(paths.ConfigPath),
		HexID:     read(paths.HexIDPath),
		Players:   read(paths.PlayersConfigPath),
		NPCs:      read(paths.NpcsConfigPath),
		GeoEngine: read(paths.GeoConfigPath),
		Events:    read(paths.EventsConfigPath),
		Clans:     read(paths.ClansConfigPath),
		Siege:     read(paths.SiegeConfigPath),
	}
}

// bootFiles writes a config directory that boots with no optional key set:
// the hexid registration and the listen host, and every other file empty.
func bootFiles(t *testing.T) app.Paths {
	t.Helper()
	dir := t.TempDir()
	write := func(name, body string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	return app.Paths{
		ConfigPath:        write("server.properties", "GameserverHostname = *\n"),
		HexIDPath:         write("hexid.txt", "ServerID = 3\nHexID = -7fff\n"),
		PlayersConfigPath: write("players.properties", ""),
		NpcsConfigPath:    write("npcs.properties", ""),
		GeoConfigPath:     write("geoengine.properties", ""),
		ClansConfigPath:   write("clans.properties", ""),
		EventsConfigPath:  write("events.properties", ""),
		SiegeConfigPath:   write("siege.properties", ""),
		DataRoot:          dir,
	}
}

// loadBootConfig runs, on files, every loader the boot runs, and returns
// the gameplay and social settings.
func loadBootConfig(t *testing.T, paths app.Paths, files app.ConfigFiles, log zerolog.Logger) (app.GameplayConfig, app.SocialConfig) {
	t.Helper()
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	_, err := gameServerConfigFromLoadedProperties(files)
	check(err)
	gameplay, err := loadGameplayConfig(files)
	check(err)
	_, err = loadPvPFlagOptions(files)
	check(err)
	_, err = loadPetConfig(files, gameplay)
	check(err)
	social, err := loadSocialConfig(files, gameplay)
	check(err)
	_, err = loadGeodata(paths, files, log)
	check(err)
	_, err = provideGroundItemOptions(files)
	check(err)
	_, err = loadFestivalConfig(files)
	check(err)
	_, err = loadSignsPriestConfig(files)
	check(err)
	_, err = provideKillRewardConfig(files, &app.Data{})
	check(err)
	_, err = provideEventRules(files)
	check(err)
	_, err = provideQuestRates(files)
	check(err)
	_, err = provideSpellbookPolicy(files, &app.Data{})
	check(err)
	_, err = loadHallSiegeConfig(files)
	check(err)
	reportConfigKeys(files, log)
	return gameplay, social
}

// missingKeyWarnings counts, by key, the missing-key warnings in logged.
func missingKeyWarnings(t *testing.T, logged []byte) map[string]int {
	t.Helper()
	warned := map[string]int{}
	for line := range bytes.Lines(logged) {
		var entry map[string]any
		if err := json.Unmarshal(line, &entry); err != nil {
			t.Fatalf("logged line %q: %v", line, err)
		}
		if entry[zerolog.MessageFieldName] == "config property missing; using default value" {
			key, _ := entry["key"].(string)
			warned[key]++
		}
	}
	return warned
}

// TestMissingConfigKeyWarnsOnce: every key has one reader, so a key missing
// from its file is reported once at boot and once per //reload config
// (#4705).
func TestMissingConfigKeyWarnsOnce(t *testing.T) {
	paths := bootFiles(t)
	var logged bytes.Buffer
	log := zerolog.New(&logged)
	check := func(when string, keys ...string) {
		t.Helper()
		warned := missingKeyWarnings(t, logged.Bytes())
		for key, n := range warned {
			if n != 1 {
				t.Errorf("%s: %d missing-key warnings for %s, want 1", when, n, key)
			}
		}
		for _, key := range keys {
			if warned[key] == 0 {
				t.Errorf("%s: no missing-key warning for %s", when, key)
			}
		}
		logged.Reset()
	}

	files, err := loadConfigFiles(paths, log)
	if err != nil {
		t.Fatal(err)
	}
	loadBootConfig(t, paths, files, log)
	check("boot", "WeightLimit", "OlyMinMatchesToBeClassed", "MaxGeopathFailCount", "GeoDataPath", "DaysBeforeJoinAClan", "SiegeLength")

	reloads := provideDataReloads(paths, app.ServerConfig{}, &app.Data{}, nil, app.GameplayConfig{}, log)
	if _, err := reloads.Config(); err != nil {
		t.Fatal(err)
	}
	check("reload", "WeightLimit", "RateXp", "NeededPartyMembers")
}

// TestConfigSnapshotOutlivesTheFiles: the loaders read the snapshot, not
// the files, so an edit between the read and a loader, or a //reload config
// that reads that edit, never shows in the settings the boot builds (#4705).
func TestConfigSnapshotOutlivesTheFiles(t *testing.T) {
	paths := bootFiles(t)
	write := func(path, body string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(paths.PlayersConfigPath, "WeightLimit = 2\nMaxBuffsAmount = 24\n")
	write(paths.EventsConfigPath, "OlyMinMatchesToBeClassed = 9\n")
	files, err := loadConfigFiles(paths, zerolog.Nop())
	if err != nil {
		t.Fatal(err)
	}

	write(paths.PlayersConfigPath, "WeightLimit = 3\nMaxBuffsAmount = 30\n")
	write(paths.EventsConfigPath, "OlyMinMatchesToBeClassed = 1\n")
	settings, err := provideDataReloads(paths, app.ServerConfig{}, &app.Data{}, nil, app.GameplayConfig{}, zerolog.Nop()).Config()
	if err != nil {
		t.Fatal(err)
	}
	if settings.MaxBuffsAmount != 30 {
		t.Errorf("reloaded MaxBuffsAmount = %d, want the edited 30", settings.MaxBuffsAmount)
	}
	for _, path := range []string{
		paths.ConfigPath, paths.HexIDPath, paths.PlayersConfigPath, paths.NpcsConfigPath,
		paths.GeoConfigPath, paths.ClansConfigPath, paths.EventsConfigPath, paths.SiegeConfigPath,
	} {
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
	}

	gameplay, social := loadBootConfig(t, paths, files, zerolog.Nop())
	if gameplay.WeightLimitMultiplier != 2 || gameplay.MaxBuffsAmount != 24 {
		t.Errorf("boot weight limit %v, buffs %d; want the 2 and 24 it read", gameplay.WeightLimitMultiplier, gameplay.MaxBuffsAmount)
	}
	if social.HeroMinMatches != 9 || social.Olympiad.MinMatches != 9 {
		t.Errorf("boot matches: hero %d, Olympiad %d; want the 9 it read", social.HeroMinMatches, social.Olympiad.MinMatches)
	}
}

// TestConfigFilesRequired: the boot refuses a missing properties file,
// whichever it is; //reload config refuses one it reads, and does not read
// the clans and siege files.
func TestConfigFilesRequired(t *testing.T) {
	for _, tc := range []struct {
		name     string
		path     func(*app.Paths) *string
		reloaded bool
	}{
		{"server", func(p *app.Paths) *string { return &p.ConfigPath }, true},
		{"hexid", func(p *app.Paths) *string { return &p.HexIDPath }, true},
		{"players", func(p *app.Paths) *string { return &p.PlayersConfigPath }, true},
		{"npcs", func(p *app.Paths) *string { return &p.NpcsConfigPath }, true},
		{"geoengine", func(p *app.Paths) *string { return &p.GeoConfigPath }, true},
		{"events", func(p *app.Paths) *string { return &p.EventsConfigPath }, true},
		{"clans", func(p *app.Paths) *string { return &p.ClansConfigPath }, false},
		{"siege", func(p *app.Paths) *string { return &p.SiegeConfigPath }, false},
	} {
		paths := bootFiles(t)
		*tc.path(&paths) = filepath.Join(t.TempDir(), "missing")
		if _, err := loadConfigFiles(paths, zerolog.Nop()); err == nil {
			t.Errorf("boot without the %s file = nil error, want one", tc.name)
		}
		_, err := provideDataReloads(paths, app.ServerConfig{}, &app.Data{}, nil, app.GameplayConfig{}, zerolog.Nop()).Config()
		if (err != nil) != tc.reloaded {
			t.Errorf("reload without the %s file: error %v, want an error %v", tc.name, err, tc.reloaded)
		}
	}
}
