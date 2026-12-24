package gameservertest

import (
	"github.com/rs/zerolog"

	"github.com/fatal10110/acis_golang/internal/gameserver/castle"
	"github.com/fatal10110/acis_golang/internal/gameserver/fence"
	"github.com/fatal10110/acis_golang/internal/gameserver/fishchamp"
	"github.com/fatal10110/acis_golang/internal/gameserver/lottery"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	castledata "github.com/fatal10110/acis_golang/internal/gameserver/model/residence/castle"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/zone"
	"github.com/fatal10110/acis_golang/internal/gameserver/network"
	"github.com/fatal10110/acis_golang/internal/gameserver/siege"
	"github.com/fatal10110/acis_golang/shared/geo/engine"
)

// fillLinkStandIns gives the link an in-memory service with no store for
// each one the Boot options left out (the lottery and the fishing
// championship without their options), and fences placed on an empty
// geodata engine. Without WithZones, WithNPCs or WithSieges the players get
// a server with no zone, no NPC template and no castle to besiege. The link
// requires every one.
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
	if cfg.Zones == nil {
		cfg.Zones = zone.NewIndex()
	}
	if cfg.NPCs == nil {
		cfg.NPCs = npc.NewTable(nil)
	}
	if cfg.Sieges == nil {
		clans := cfg.Clans.Table()
		cfg.Sieges = siege.New(siege.DefaultConfig(), castle.NewManager(&castledata.Table{}, clans, nil, nil, log), clans, nil, nil, nil, log)
	}
}
