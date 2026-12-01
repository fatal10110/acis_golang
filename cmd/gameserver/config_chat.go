package main

import (
	"time"

	"github.com/rs/zerolog"

	"github.com/fatal10110/acis_golang/internal/config"
	"github.com/fatal10110/acis_golang/internal/gameserver/app"
)

func loadChatConfig(paths app.Paths, log zerolog.Logger) (app.ChatConfig, error) {
	props, err := config.LoadFile(paths.ConfigPath, log)
	if err != nil {
		return app.ChatConfig{}, err
	}
	f := config.NewFields(props, "chat")
	ms := func(key string, def int) time.Duration { return time.Duration(f.Int(key, def)) * time.Millisecond }
	cfg := app.ChatConfig{
		LogChat:          f.Bool("LogChat", false),
		WalkerProtection: f.Bool("L2WalkerProtection", false),
		GlobalDelay:      ms("GlobalChatTime", 0),
		TradeDelay:       ms("TradeChatTime", 0),
		HeroVoiceDelay:   ms("HeroVoiceTime", 10000),
	}
	return cfg, f.Err()
}
