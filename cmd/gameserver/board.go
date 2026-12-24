package main

import (
	"github.com/fatal10110/acis_golang/internal/config"
	"github.com/fatal10110/acis_golang/internal/gameserver/app"
	"github.com/fatal10110/acis_golang/internal/gameserver/bbs"
)

// loadBoardConfig reads the server.properties community board and server
// news settings, defaulting as shipped.
func loadBoardConfig(files app.ConfigFiles) (bbs.Config, bool, error) {
	f := config.NewFields(files.Server, "community board")
	def := bbs.DefaultConfig()
	cfg := bbs.Config{
		Enabled: f.Bool("EnableCommunityBoard", def.Enabled),
		Home:    f.String("BBSDefault", def.Home),
	}
	news := f.Bool("ShowServerNews", false)
	return cfg, news, f.Err()
}
