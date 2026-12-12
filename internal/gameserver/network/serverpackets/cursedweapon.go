package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/model/location"
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// CursedWeaponLocation is where one active cursed weapon is.
type CursedWeaponLocation = layout.CursedWeaponLocation

// FrameExCursedWeaponList builds the cursed weapon item-id list.
func FrameExCursedWeaponList(ids []int32) wire.Frame {
	w := newWriter()
	layout.EncodeExCursedWeaponList(w, layout.ExCursedWeaponList{ItemIDs: ids})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameExCursedWeaponLocation builds the active cursed weapon location list.
func FrameExCursedWeaponLocation(entries []CursedWeaponLocation) wire.Frame {
	w := newWriter()
	layout.EncodeExCursedWeaponLocation(w, layout.ExCursedWeaponLocation{Weapons: entries})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// OpcodeEarthquake is the wire opcode for Earthquake, which shakes the
// screen of every client near a point.
const OpcodeEarthquake = opcode.GameServerEarthquake

// FrameEarthquake builds an Earthquake at (x, y, z) of the given intensity
// lasting duration seconds; npc marks one an NPC causes.
func FrameEarthquake(x, y, z int, intensity, duration int32, npc bool) wire.Frame {
	w := newWriter()
	layout.EncodeEarthquake(w, layout.Earthquake{
		At:        location.Location{X: x, Y: y, Z: z},
		Intensity: intensity,
		Duration:  duration,
		NPC:       npc,
	})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// Cursed weapon system message ids.
const (
	SystemMessageS2HoursOfUsageTimeLeftForS1   = wireconst.SystemMessageS2HoursOfUsageTimeLeftForS1   // item-name then number parameter
	SystemMessageS2MinutesOfUsageTimeLeftForS1 = wireconst.SystemMessageS2MinutesOfUsageTimeLeftForS1 // item-name then number parameter
	SystemMessageS2WasDroppedInTheS1Region     = wireconst.SystemMessageS2WasDroppedInTheS1Region     // zone-name then item-name parameter
	SystemMessageOwnerOfS2AppearedInS1Region   = wireconst.SystemMessageOwnerOfS2AppearedInS1Region   // zone-name then item-name parameter
	SystemMessageS2OwnerLoggedIntoS1Region     = wireconst.SystemMessageS2OwnerLoggedIntoS1Region     // zone-name then item-name parameter
	SystemMessageS1HasDisappeared              = wireconst.SystemMessageS1HasDisappeared              // item-name parameter
)
