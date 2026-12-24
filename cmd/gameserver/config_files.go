package main

import (
	"github.com/rs/zerolog"

	"github.com/fatal10110/acis_golang/internal/config"
	"github.com/fatal10110/acis_golang/internal/gameserver/app"
)

// loadConfigFiles reads the server's properties files for the boot, each
// one once. A missing or malformed file fails boot. logging.properties is
// not among them: provideGameServerLogger reads it to build log.
func loadConfigFiles(paths app.Paths, log zerolog.Logger) (app.ConfigFiles, error) {
	files, err := loadReloadedConfigFiles(paths, log)
	if err != nil {
		return app.ConfigFiles{}, err
	}
	r := configReads{log: log}
	files.Clans = r.read(paths.ClansConfigPath)
	files.Siege = r.read(paths.SiegeConfigPath)
	if r.err != nil {
		return app.ConfigFiles{}, r.err
	}
	return files, nil
}

// loadReloadedConfigFiles reads, each one once, the properties files
// //reload config reads anew. It leaves Clans and Siege nil: their settings
// keep the boot values, so a bad file there never fails a reload.
func loadReloadedConfigFiles(paths app.Paths, log zerolog.Logger) (app.ConfigFiles, error) {
	r := configReads{log: log}
	files := app.ConfigFiles{
		Server:    r.read(paths.ConfigPath),
		HexID:     r.read(paths.HexIDPath),
		Players:   r.read(paths.PlayersConfigPath),
		NPCs:      r.read(paths.NpcsConfigPath),
		GeoEngine: r.read(paths.GeoConfigPath),
		Events:    r.read(paths.EventsConfigPath),
	}
	if r.err != nil {
		return app.ConfigFiles{}, r.err
	}
	return files, nil
}

// configReads reads properties files in order until the first one fails,
// and keeps that failure.
type configReads struct {
	log zerolog.Logger
	err error
}

// read returns the properties file at path, or nil once a read has failed.
func (r *configReads) read(path string) *config.Properties {
	if r.err != nil {
		return nil
	}
	props, err := config.LoadFile(path, r.log)
	if err != nil {
		r.err = err
		return nil
	}
	return props
}
