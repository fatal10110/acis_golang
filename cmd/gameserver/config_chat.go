package main

import (
	"time"

	"github.com/fatal10110/acis_golang/internal/config"
	"github.com/fatal10110/acis_golang/internal/gameserver/app"
)

func loadChatConfig(files app.ConfigFiles) (app.ChatConfig, error) {
	f := config.NewFields(files.Server, "chat")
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
