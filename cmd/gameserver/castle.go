package main

import (
	"github.com/rs/zerolog"

	"github.com/fatal10110/acis_golang/internal/gameserver/castle"
	"github.com/fatal10110/acis_golang/internal/gameserver/data/manager"
	castledata "github.com/fatal10110/acis_golang/internal/gameserver/model/residence/castle"
)

// provideCastleDoors hands the castles the doors standing in the world,
// which their gate upgrades reach.
func provideCastleDoors(doors *manager.WorldObjects) castle.Doors { return doors }

// startCastleArtifacts places every castle's control towers, then its
// holy artifacts, once, after the NPC spawns.
func startCastleArtifacts(castles *castle.Manager, npcs *manager.Npcs, log zerolog.Logger) {
	towers := castles.SpawnTowers(func(castleID int, t castledata.ControlTower) (castle.Tower, bool) {
		return npcs.SpawnTower(castleID, t)
	})
	log.Info().Int("castle_towers", towers).Msg("castle control towers spawned")
	placed := castles.SpawnArtifacts(npcs.SpawnArtifact)
	log.Info().Int("castle_artifacts", placed).Msg("castle artifacts spawned")
}
