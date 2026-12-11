package main

import (
	"context"
	"path/filepath"

	"github.com/fatal10110/acis_golang/internal/config"
	"github.com/fatal10110/acis_golang/internal/gameserver/app"

	"github.com/fatal10110/acis_golang/internal/gameserver/network"
	"github.com/fatal10110/acis_golang/internal/gameserver/script"
	"github.com/fatal10110/acis_golang/internal/gameserver/script/catalog"
	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
	"github.com/rs/zerolog"
	"go.uber.org/fx"
)

// provideScriptSources returns what the script registry is built from:
// scripts.xml's listing, the catalogs, and the kind of each NPC template
// the boot loaded.
func provideScriptSources(paths app.Paths, data *app.Data, log zerolog.Logger) (app.ScriptSources, error) {
	list, err := script.LoadList(filepath.Join(paths.DataRoot, "data", "xml", "scripts.xml"), log)
	if err != nil {
		return app.ScriptSources{}, err
	}
	joined, err := catalog.ScriptCatalog(data.SoulCrystals, data.NewbieBuffs)
	if err != nil {
		return app.ScriptSources{}, err
	}
	return app.ScriptSources{List: list, Catalog: joined, HandleOps: catalog.HandleOps(), KindOf: script.NPCKindOf(data.NPCs)}, nil
}

// loadQuestRates reads the server.properties RateQuestDrop, RateQuestReward,
// RateQuestRewardXP, RateQuestRewardSP and RateQuestRewardAdena rates, each
// defaulting to 1. A malformed value fails.
func loadQuestRates(serverProps *config.Properties) (script.Rates, error) {
	var rates script.Rates
	for _, r := range []struct {
		key string
		dst *float64
	}{
		{"RateQuestDrop", &rates.Drop},
		{"RateQuestReward", &rates.Reward},
		{"RateQuestRewardXP", &rates.XP},
		{"RateQuestRewardSP", &rates.SP},
		{"RateQuestRewardAdena", &rates.RewardAdena},
	} {
		v, err := serverProps.Float64(r.key, 1)
		if err != nil {
			return script.Rates{}, err
		}
		*r.dst = v
	}
	return rates, nil
}

// provideQuestRates returns the quest rates read from server.properties.
func provideQuestRates(serverProps *config.Properties) (script.Rates, error) {
	return loadQuestRates(serverProps)
}

// buildScripts makes the boot build the registry, so scripts.xml is read
// and every unported or refused script is reported, before the slices that
// raise hooks take it as a dependency.
func buildScripts(*script.Registry) {}

// startSchedule runs the scheduled tasks against link. It starts once
// everything the tasks act on is restored (it is invoked after the Seven
// Signs, castles and clans start), so a task due at boot never stores
// state that is not loaded yet; on shutdown it stops before their final
// saves.
func startSchedule(lc fx.Lifecycle, scripts *script.Registry, link *network.GameClientLink, pool *sim.Pool) {
	queue := pool.NewQueue("script-schedule")
	var sch *script.Schedule
	lc.Append(fx.Hook{
		OnStart: func(context.Context) error {
			sch = script.StartSchedule(scripts, queue, link)
			return nil
		},
		OnStop: func(context.Context) error {
			sch.Stop()
			return nil
		},
	})
}
