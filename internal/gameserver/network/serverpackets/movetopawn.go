package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/model/location"
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeMoveToPawn is the wire opcode for MoveToPawn, sent when a visible
// creature moves toward a target object.
const OpcodeMoveToPawn = opcode.GameServerMoveToPawn

// FrameMoveToPawn builds the MoveToPawn packet as an owned frame.
func FrameMoveToPawn(objectID, targetID int32, distance int, origin location.Location) wire.Frame {
	w := newWriter()
	layout.EncodeMoveToPawn(w, layout.MoveToPawn{ObjectID: objectID, TargetID: targetID, Distance: int32(distance), Origin: origin})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
