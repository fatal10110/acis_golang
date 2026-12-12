package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/model/location"
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

const (
	// OpcodeStopMove is the wire opcode for StopMove.
	OpcodeStopMove = opcode.GameServerStopMove
	// OpcodeValidateLocation is the wire opcode for ValidateLocation.
	OpcodeValidateLocation = opcode.GameServerValidateLocation
	// OpcodeStartRotation is the wire opcode for StartRotation.
	OpcodeStartRotation = opcode.GameServerStartRotation
	// OpcodeStopRotation is the wire opcode for StopRotation.
	OpcodeStopRotation = opcode.GameServerStopRotation
)

// FrameStopMove builds a stopped-movement correction packet.
func FrameStopMove(objectID int32, at location.Location, heading int) wire.Frame {
	w := newWriter()
	layout.EncodeStopMove(w, layout.StopMove{ObjectID: objectID, At: at, Heading: int32(heading)})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameValidateLocation builds a position correction packet.
func FrameValidateLocation(objectID int32, at location.Location, heading int) wire.Frame {
	w := newWriter()
	layout.EncodeValidateLocation(w, layout.ValidateLocation{ObjectID: objectID, At: at, Heading: int32(heading)})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameStartRotation builds a rotation-start broadcast packet.
func FrameStartRotation(objectID int32, degree, side, speed int) wire.Frame {
	w := newWriter()
	layout.EncodeStartRotation(w, layout.StartRotation{ObjectID: objectID, Degree: int32(degree), Side: int32(side), Speed: int32(speed)})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameStopRotation builds a rotation-stop broadcast packet.
func FrameStopRotation(objectID int32, degree, speed int) wire.Frame {
	w := newWriter()
	layout.EncodeStopRotation(w, layout.StopRotation{ObjectID: objectID, Degree: int32(degree), Speed: int32(speed)})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
