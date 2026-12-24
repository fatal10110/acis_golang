package main

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/app"
)

// loadSocialConfig reads the settings of the social and economy
// subsystems from the config files.
func loadSocialConfig(files app.ConfigFiles, gameplay app.GameplayConfig) (app.SocialConfig, error) {
	var cfg app.SocialConfig
	var err error
	if cfg.Clan, err = loadClanConfig(files); err != nil {
		return app.SocialConfig{}, err
	}
	if cfg.Siege, err = loadSiegeConfig(files); err != nil {
		return app.SocialConfig{}, err
	}
	if cfg.CastleManor, err = loadCastleManorConfig(files, gameplay.Manor); err != nil {
		return app.SocialConfig{}, err
	}
	if cfg.Olympiad, err = loadOlympiadConfig(files); err != nil {
		return app.SocialConfig{}, err
	}
	// One key sets the matches a noble needs to be classed and to be
	// elected hero.
	cfg.HeroMinMatches = cfg.Olympiad.MinMatches
	if cfg.Lottery, err = loadLotteryConfig(files); err != nil {
		return app.SocialConfig{}, err
	}
	if cfg.FishingChampionship, err = loadFishingChampionshipConfig(files); err != nil {
		return app.SocialConfig{}, err
	}
	if cfg.Wedding, err = loadWeddingConfig(files); err != nil {
		return app.SocialConfig{}, err
	}
	if cfg.SchemeBuffer, err = loadSchemeBufferConfig(files); err != nil {
		return app.SocialConfig{}, err
	}
	if cfg.Board, cfg.ShowServerNews, err = loadBoardConfig(files); err != nil {
		return app.SocialConfig{}, err
	}
	return cfg, nil
}
