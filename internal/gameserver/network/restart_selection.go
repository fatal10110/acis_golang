package network

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameserver/restartpoint"
	"github.com/fatal10110/acis_golang/shared/model/location"
)

// restartPoints resolves where a restart, a recall or a teleport to town sends
// a player.
func (l *GameClientLink) restartPoints() restartpoint.Resolver {
	return restartpoint.Resolver{
		Clans:         l.clanService(),
		Restarts:      l.restarts,
		HallData:      l.clanHallData,
		HallFunctions: l.hallFunctions,
		Halls:         l.halls,
		CastleData:    l.castleData,
		Sieges:        l.sieges,
		SevenSigns:    l.sevenSigns,
	}
}

// restartDestination is where a teleport to town sends live
// (restartpoint.Resolver.Town).
func (l *GameClientLink) restartDestination(live *livePlayer) (location.Location, bool) {
	return l.restartPoints().Town(live.Character)
}

// dieOptions are the restart choices the death window of live offers.
func (l *GameClientLink) dieOptions(live *livePlayer) serverpackets.DieOptions {
	offered := l.restartPoints().Offered(live.Character, live.accessLevel())
	return serverpackets.DieOptions{
		ClanHall: offered.ClanHall,
		Castle:   offered.Castle,
		SiegeHQ:  offered.SiegeHQ,
		FixedRes: offered.Fixed,
	}
}
