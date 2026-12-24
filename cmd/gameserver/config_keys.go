package main

import (
	"fmt"
	"math"
	"time"

	"github.com/rs/zerolog"

	"github.com/fatal10110/acis_golang/internal/config"
	"github.com/fatal10110/acis_golang/internal/gameserver/app"
)

func loadDropItemDelay(files app.ConfigFiles) (time.Duration, error) {
	fields := config.NewFields(files.Server, "drop item reuse delay")
	millis := fields.Int("DropItemTime", 1000)
	if err := fields.Err(); err != nil {
		return 0, err
	}
	if millis < math.MinInt32 || millis > math.MaxInt32 {
		return 0, fmt.Errorf("DropItemTime %d outside int32 range", millis)
	}
	return time.Duration(millis) * time.Millisecond, nil
}

func loadWarehouseAllowed(files app.ConfigFiles) (bool, error) {
	return config.NewFields(files.Server, "allow warehouse").Bool("AllowWarehouse", true), nil
}

func loadNoSpawns(files app.ConfigFiles) (bool, error) {
	return config.NewFields(files.Server, "no spawns").Bool("NoSpawns", false), nil
}

func loadFakeDeathUpProtection(files app.ConfigFiles) (time.Duration, error) {
	fields := config.NewFields(files.Players, "fake death up protection")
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
	return time.Duration(millis) * time.Millisecond, nil
}

func loadShowSummonCrest(files app.ConfigFiles) (bool, error) {
	return config.NewFields(files.NPCs, "show summon crest").Bool("ShowSummonCrest", false), nil
}

// reportConfigKeys logs, once per key, every key of the server's
// properties files that it does not read (config.ReportUnreadKeys).
func reportConfigKeys(files app.ConfigFiles, log zerolog.Logger) {
	for _, f := range []struct {
		name  string
		props *config.Properties
	}{
		{"clans.properties", files.Clans},
		{"events.properties", files.Events},
		{"geoengine.properties", files.GeoEngine},
		{"npcs.properties", files.NPCs},
		{"players.properties", files.Players},
		{"server.properties", files.Server},
		{"siege.properties", files.Siege},
	} {
		config.ReportUnreadKeys(log, config.GameServer, f.name, f.props)
	}
}
