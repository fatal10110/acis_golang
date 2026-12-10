package main

import (
	"context"

	"github.com/rs/zerolog"
	"go.uber.org/fx"

	"github.com/fatal10110/acis_golang/internal/config"
	"github.com/fatal10110/acis_golang/internal/gameserver/app"
	"github.com/fatal10110/acis_golang/internal/gameserver/fishchamp"
)

// loadFishingChampionshipConfig reads the events.properties
// AllowFishChampionship switch and FishChampionship* prizes, each
// defaulting to its shipped value when a key is missing. A malformed value
// fails boot.
func loadFishingChampionshipConfig(paths app.Paths, log zerolog.Logger) (fishchamp.Config, error) {
	events, err := config.LoadFile(paths.EventsConfigPath, log)
	if err != nil {
		return fishchamp.Config{}, err
	}
	def := fishchamp.DefaultConfig()
	f := config.NewFields(events, "events")
	cfg := fishchamp.Config{
		Enabled:      f.Bool("AllowFishChampionship", def.Enabled),
		RewardItemID: int32Setting(f, "FishChampionshipRewardItemId", def.RewardItemID),
	}
	for i, key := range [fishchamp.Places]string{"FishChampionshipReward1", "FishChampionshipReward2", "FishChampionshipReward3", "FishChampionshipReward4", "FishChampionshipReward5"} {
		cfg.Rewards[i] = int32Setting(f, key, def.Rewards[i])
	}
	return cfg, f.Err()
}

// startFishingChampionship restores the championship before any character
// can log in and ends a week found over; on shutdown it stops the calendar
// and saves the championship. The save waits for one already running on
// the persistence lane, bounded by fishchamp.TaskTimeout, then has its own
// shutdownSaveTimeout.
func startFishingChampionship(lc fx.Lifecycle, c *fishchamp.Championship, log zerolog.Logger) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			if err := c.Restore(ctx); err != nil {
				return err
			}
			c.Start()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			saveOnStop(ctx, fishchamp.TaskTimeout+shutdownSaveTimeout, log, "save fishing championship", c.Stop)
			return nil
		},
	})
}
