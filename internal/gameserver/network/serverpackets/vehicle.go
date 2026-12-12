package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/model/location"
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// Boat packet opcodes.
const (
	// OpcodeVehicleInfo shows a boat where it stands, facing where it faces.
	OpcodeVehicleInfo = opcode.GameServerVehicleInfo
	// OpcodeVehicleDeparture sets a boat moving toward a point at a given
	// move and rotation speed.
	OpcodeVehicleDeparture = opcode.GameServerVehicleDeparture
	// OpcodeOnVehicleCheckLocation corrects a passenger's view of the boat
	// it rides on.
	OpcodeOnVehicleCheckLocation = opcode.GameServerOnVehicleCheckLocation
	// OpcodeVehicleStarted tells whether a boat runs its route.
	OpcodeVehicleStarted = opcode.GameServerVehicleStarted
)

// FrameVehicleInfo builds the packet showing boat objectID at at, facing
// heading.
func FrameVehicleInfo(objectID int32, at location.Location, heading int) wire.Frame {
	w := newWriter()
	layout.EncodeVehicleInfo(w, layout.VehicleInfo{ObjectID: objectID, At: at, Heading: int32(heading)})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameOnVehicleCheckLocation builds the passenger's correction of boat
// objectID to at, facing heading.
func FrameOnVehicleCheckLocation(objectID int32, at location.Location, heading int) wire.Frame {
	w := newWriter()
	layout.EncodeOnVehicleCheckLocation(w, layout.OnVehicleCheckLocation{ObjectID: objectID, At: at, Heading: int32(heading)})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameVehicleDeparture builds the packet setting boat objectID moving
// toward destination at moveSpeed, turning at rotationSpeed.
func FrameVehicleDeparture(objectID int32, moveSpeed, rotationSpeed int, destination location.Location) wire.Frame {
	w := newWriter()
	layout.EncodeVehicleDeparture(w, layout.VehicleDeparture{ObjectID: objectID, MoveSpeed: int32(moveSpeed), RotationSpeed: int32(rotationSpeed), Destination: destination})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameVehicleStarted builds the packet telling that boat objectID set off
// on its route (moving) or stopped at the end of it.
func FrameVehicleStarted(objectID int32, moving bool) wire.Frame {
	w := newWriter()
	layout.EncodeVehicleStarted(w, layout.VehicleStarted{ObjectID: objectID, Moving: moving})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameBoatSay builds a boat schedule line: system message messageID shown
// on the boat chat channel, said by no one.
func FrameBoatSay(messageID int) wire.Frame {
	w := newWriter()
	layout.EncodeBoatSay(w, layout.BoatSay{MessageID: int32(messageID)})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
