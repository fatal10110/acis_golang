package main

import (
	"fmt"
	"math"
	"time"

	"github.com/rs/zerolog"

	"github.com/fatal10110/acis_golang/internal/config"
	"github.com/fatal10110/acis_golang/internal/gameserver/app"
)

func loadDropItemDelay(paths app.Paths, log zerolog.Logger) (time.Duration, error) {
	props, err := config.LoadFile(paths.ConfigPath, log)
	if err != nil {
		return 0, err
	}
	fields := config.NewFields(props, "drop item reuse delay")
	millis := fields.Int("DropItemTime", 1000)
	if err := fields.Err(); err != nil {
		return 0, err
	}
	if millis < math.MinInt32 || millis > math.MaxInt32 {
		return 0, fmt.Errorf("DropItemTime %d outside int32 range", millis)
	}
	return time.Duration(time.Duration(millis) * time.Millisecond), nil
}

func loadWarehouseAllowed(paths app.Paths, log zerolog.Logger) (bool, error) {
	props, err := config.LoadFile(paths.ConfigPath, log)
	if err != nil {
		return false, err
	}
	return bool(config.NewFields(props, "allow warehouse").Bool("AllowWarehouse", true)), nil
}

func loadNoSpawns(paths app.Paths, log zerolog.Logger) (bool, error) {
	props, err := config.LoadFile(paths.ConfigPath, log)
	if err != nil {
		return false, err
	}
	return bool(config.NewFields(props, "no spawns").Bool("NoSpawns", false)), nil
}

func loadFakeDeathUpProtection(paths app.Paths, log zerolog.Logger) (time.Duration, error) {
	props, err := config.LoadFile(paths.PlayersConfigPath, log)
	if err != nil {
		return 0, err
	}
	fields := config.NewFields(props, "fake death up protection")
	seconds := fields.Int("PlayerFakeDeathUpProtection", 5)
	if err := fields.Err(); err != nil {
		return 0, err
	}
	return fakeDeathUpProtectionFromSeconds(seconds)
}

// fakeDeathUpProtectionFromSeconds converts the configured seconds to the
// grace. The milliseconds are an int32 product, so a value past 2147483
// seconds wraps, possibly negative, which leaves no grace at all; a value
// outside int32 is malformed.
func fakeDeathUpProtectionFromSeconds(seconds int) (time.Duration, error) {
	if seconds < math.MinInt32 || seconds > math.MaxInt32 {
		return 0, fmt.Errorf("PlayerFakeDeathUpProtection %d outside int32 range", seconds)
	}
	millis := int32(seconds) * 1000
	return time.Duration(time.Duration(millis) * time.Millisecond), nil
}

func loadShowSummonCrest(paths app.Paths, log zerolog.Logger) (bool, error) {
	props, err := config.LoadFile(paths.NpcsConfigPath, log)
	if err != nil {
		return false, err
	}
	return bool(config.NewFields(props, "show summon crest").Bool("ShowSummonCrest", false)), nil
}

// reportConfigKeys logs, once per key, every key of the server's
// properties files that it does not read (config.ReportUnreadKeys).
func reportConfigKeys(paths app.Paths, log zerolog.Logger) error {
	for _, f := range []struct{ name, path string }{
		{"clans.properties", paths.ClansConfigPath},
		{"events.properties", paths.EventsConfigPath},
		{"geoengine.properties", paths.GeoConfigPath},
		{"npcs.properties", paths.NpcsConfigPath},
		{"players.properties", paths.PlayersConfigPath},
		{"server.properties", paths.ConfigPath},
		{"siege.properties", paths.SiegeConfigPath},
	} {
		props, err := config.LoadFile(f.path, log)
		if err != nil {
			return err
		}
		config.ReportUnreadKeys(log, config.GameServer, f.name, props)
	}
	return nil
}
