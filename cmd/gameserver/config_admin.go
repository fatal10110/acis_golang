package main

import (
	"github.com/fatal10110/acis_golang/internal/config"
	"github.com/fatal10110/acis_golang/internal/gameserver/app"
)

func loadAdminConfig(files app.ConfigFiles) (app.AdminConfig, error) {
	sf := config.NewFields(files.Server, "gm audit")
	pf := config.NewFields(files.Players, "gm startup")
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
