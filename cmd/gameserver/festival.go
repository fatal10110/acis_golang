package main

import (
	"database/sql"
	"time"

	"github.com/fatal10110/acis_golang/internal/config"
	"github.com/fatal10110/acis_golang/internal/gameserver/app"
	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	"github.com/fatal10110/acis_golang/internal/gameserver/festival"
	"github.com/fatal10110/acis_golang/internal/gameserver/persist"
	"github.com/fatal10110/acis_golang/internal/gameserver/sevensigns"
	"github.com/rs/zerolog"
)

// loadFestivalConfig reads the events.properties Festival of Darkness
// settings, the times in milliseconds, with the shipped defaults for a
// missing key; the party minimum is held to 2 to 9.
func loadFestivalConfig(paths app.Paths, log zerolog.Logger) (festival.Config, error) {
	props, err := config.LoadFile(paths.EventsConfigPath, log)
	if err != nil {
		return festival.Config{}, err
	}
	f := config.NewFields(props, "events")
	def := festival.DefaultConfig()
	millis := func(key string, d time.Duration) time.Duration {
		return time.Duration(f.Int64(key, d.Milliseconds())) * time.Millisecond
	}
	cfg := festival.Config{
		ManagerStart: millis("FestivalManagerStart", def.ManagerStart),
		Length:       millis("FestivalLength", def.Length),
		CycleLength:  millis("FestivalCycleLength", def.CycleLength),
		MinPlayers:   min(max(f.Int("FestivalMinPlayer", def.MinPlayers), 2), 9),
		FirstSpawn:   millis("FestivalFirstSpawn", def.FirstSpawn),
		FirstSwarm:   millis("FestivalFirstSwarm", def.FirstSwarm),
		SecondSpawn:  millis("FestivalSecondSpawn", def.SecondSpawn),
		SecondSwarm:  millis("FestivalSecondSwarm", def.SecondSwarm),
		ChestSpawn:   millis("FestivalChestSpawn", def.ChestSpawn),
	}
	return cfg, f.Err()
}

// provideFestival returns the Festival of Darkness, persisting through the
// gameserver database on worker, following the Seven Signs calendar and
// running its steps on the Seven Signs' queue.
func provideFestival(paths app.Paths, db *sql.DB, queue sevenSignsQueue, worker *persist.Worker, sevenSigns *sevensigns.State, log zerolog.Logger) (*festival.Manager, error) {
	cfg, err := loadFestivalConfig(paths, log)
	if err != nil {
		return nil, err
	}
	return festival.New(cfg, gamesql.NewFestivalStore(db), sevenSigns, log, time.Now, queue.Queue, worker, nil), nil
}
