package main

import (
	"github.com/fatal10110/acis_golang/internal/config"
	"github.com/fatal10110/acis_golang/internal/gameserver/app"

	"github.com/rs/zerolog"
)

func loadAdminConfig(paths app.Paths, log zerolog.Logger) (app.AdminConfig, error) {
	server, err := config.LoadFile(paths.ConfigPath, log)
	if err != nil {
		return app.AdminConfig{}, err
	}
	players, err := config.LoadFile(paths.PlayersConfigPath, log)
	if err != nil {
		return app.AdminConfig{}, err
	}
	sf := config.NewFields(server, "gm audit")
	pf := config.NewFields(players, "gm startup")
	cfg := app.AdminConfig{
		GMAudit:               sf.Bool("GMAudit", false),
		GMStartupInvulnerable: pf.Bool("GMStartupInvulnerable", false),
		GMStartupInvisible:    pf.Bool("GMStartupInvisible", false),
		GMStartupBlockAll:     pf.Bool("GMStartupBlockAll", false),
		GMStartupAutoList:     pf.Bool("GMStartupAutoList", true),
		GMHeroAura:            pf.Bool("GMHeroAura", false),
		DefaultAccessLevel:    pf.Int("DefaultAccessLevel", 0),
	}
	if err := sf.Err(); err != nil {
		return app.AdminConfig{}, err
	}
	return cfg, pf.Err()
}
