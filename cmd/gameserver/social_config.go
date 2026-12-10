package main

import (
	"github.com/rs/zerolog"

	"github.com/fatal10110/acis_golang/internal/gameserver/app"
)

// loadSocialConfig reads the settings of the social and economy
// subsystems from the config files.
func loadSocialConfig(paths app.Paths, gameplay app.GameplayConfig, log zerolog.Logger) (app.SocialConfig, error) {
	var cfg app.SocialConfig
	var err error
	if cfg.Clan, err = loadClanConfig(paths, log); err != nil {
		return app.SocialConfig{}, err
	}
	if cfg.Siege, err = loadSiegeConfig(paths, log); err != nil {
		return app.SocialConfig{}, err
	}
	if cfg.CastleManor, err = loadCastleManorConfig(paths, gameplay.Manor, log); err != nil {
		return app.SocialConfig{}, err
	}
	if cfg.HeroMinMatches, err = loadHeroMinMatches(paths, log); err != nil {
		return app.SocialConfig{}, err
	}
	if cfg.Olympiad, err = loadOlympiadConfig(paths, log); err != nil {
		return app.SocialConfig{}, err
	}
	if cfg.Lottery, err = loadLotteryConfig(paths, log); err != nil {
		return app.SocialConfig{}, err
	}
	if cfg.FishingChampionship, err = loadFishingChampionshipConfig(paths, log); err != nil {
		return app.SocialConfig{}, err
	}
	if cfg.Wedding, err = loadWeddingConfig(paths, log); err != nil {
		return app.SocialConfig{}, err
	}
	if cfg.SchemeBuffer, err = loadSchemeBufferConfig(paths, log); err != nil {
		return app.SocialConfig{}, err
	}
	if cfg.Board, cfg.ShowServerNews, err = loadBoardConfig(paths, log); err != nil {
		return app.SocialConfig{}, err
	}
	return cfg, nil
}
