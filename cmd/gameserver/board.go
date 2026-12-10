package main

import (
	"github.com/rs/zerolog"

	"github.com/fatal10110/acis_golang/internal/config"
	"github.com/fatal10110/acis_golang/internal/gameserver/app"
	"github.com/fatal10110/acis_golang/internal/gameserver/bbs"
)

// loadBoardConfig reads the server.properties community board and server
// news settings, defaulting as shipped.
func loadBoardConfig(paths app.Paths, log zerolog.Logger) (bbs.Config, bool, error) {
	props, err := config.LoadFile(paths.ConfigPath, log)
	if err != nil {
		return bbs.Config{}, false, err
	}
	f := config.NewFields(props, "community board")
	def := bbs.DefaultConfig()
	cfg := bbs.Config{
		Enabled: f.Bool("EnableCommunityBoard", def.Enabled),
		Home:    f.String("BBSDefault", def.Home),
	}
	news := f.Bool("ShowServerNews", false)
	return cfg, news, f.Err()
}
