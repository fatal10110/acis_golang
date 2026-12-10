package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/model/location"
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeMoveToLocation is the wire opcode for MoveToLocation, sent when a
// visible creature starts moving toward a world coordinate.
const OpcodeMoveToLocation = opcode.GameServerMoveToLocation

// FrameMoveToLocation builds the MoveToLocation packet as an owned frame.
func FrameMoveToLocation(objectID int32, destination, origin location.Location) wire.Frame {
	w := newWriter()
	layout.EncodeMoveToLocation(w, layout.MoveToLocation{ObjectID: objectID, Destination: destination, Origin: origin})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
