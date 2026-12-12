package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/fatal10110/acis_golang/shared/model/skill"
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeFlyToLocation is the wire opcode for FlyToLocation.
const OpcodeFlyToLocation = opcode.GameServerFlyToLocation

// FrameFlyToLocation builds a forced-flight animation packet: the client
// plays the actor moving from its current position to dest, tagged with the
// trajectory kind (knockback, charge, ...). The server applies the actual
// XYZ change separately once the effect driving the flight ends.
func FrameFlyToLocation(objectID int32, dest, at location.Location, flight skill.Flight) wire.Frame {
	w := newWriter()
	layout.EncodeFlyToLocation(w, layout.FlyToLocation{ObjectID: objectID, Destination: dest, Origin: at, Flight: flight})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
