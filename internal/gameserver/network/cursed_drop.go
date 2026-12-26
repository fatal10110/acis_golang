package network

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/cursedweapon"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// A weapon dropping from a monster turns every sky red for cursedDropRedSky
// seconds and shakes the ground around it.
const (
	cursedDropRedSky         = 10
	cursedDropQuakeIntensity = 14
	cursedDropQuakeDuration  = 3
)

// cursedDropAnnouncer tells every player online in state about the cursed
// weapons monsters drop.
type cursedDropAnnouncer struct {
	state *world.State
}

// NewCursedDropAnnouncer returns the announcer telling every player online
// in state about the cursed weapons monsters drop.
func NewCursedDropAnnouncer(state *world.State) cursedweapon.DropAnnouncer {
	return cursedDropAnnouncer{state: state}
}

// MonsterDropped turns every sky red, shakes the ground around the weapon
// and tells every player in which region, killer's, itemID dropped.
func (a cursedDropAnnouncer) MonsterDropped(itemID int32, at, killer location.Location) {
	broadcastOnline(a.state, func() wire.Frame { return serverpackets.FrameExRedSky(cursedDropRedSky) })
	broadcastOnline(a.state, func() wire.Frame {
		return serverpackets.FrameEarthquake(at.X, at.Y, at.Z, cursedDropQuakeIntensity, cursedDropQuakeDuration, false)
	})
	broadcastOnline(a.state, func() wire.Frame {
		return serverpackets.FrameSystemMessageParams(serverpackets.SystemMessageS2WasDroppedInTheS1Region,
			serverpackets.ZoneNameParam(killer.X, killer.Y, killer.Z), serverpackets.ItemNameParam(itemID))
	})
}
