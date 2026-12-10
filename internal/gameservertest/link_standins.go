package gameservertest

import (
	"github.com/rs/zerolog"

	"github.com/fatal10110/acis_golang/internal/gameserver/fence"
	"github.com/fatal10110/acis_golang/internal/gameserver/fishchamp"
	"github.com/fatal10110/acis_golang/internal/gameserver/geo/engine"
	"github.com/fatal10110/acis_golang/internal/gameserver/lottery"
	"github.com/fatal10110/acis_golang/internal/gameserver/network"
)

// fillLinkStandIns gives the link an in-memory service with no store for
// each one the Boot options left out (the lottery and the fishing
// championship without their options), and fences placed on an empty
// geodata engine. The link requires every one.
func fillLinkStandIns(cfg *network.GameClientLinkConfig, q *queues, log zerolog.Logger) {
	if cfg.FishingChampionship == nil {
		cfg.FishingChampionship = fishchamp.New(fishchamp.Config{}, nil, nil, q.NewQueue("fishchamp"), log)
	}
	if cfg.Lottery == nil {
		cfg.Lottery = lottery.New(lottery.DefaultConfig(), nil, nil, nil, q.NewQueue("lottery"), log)
	}
	if cfg.Fences == nil {
		cfg.Fences = fence.NewManager(engine.New(), cfg.World, cfg.IDs)
	}
}
