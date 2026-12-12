package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/model/location"
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// Boat passenger packet opcodes.
const (
	// OpcodeGetOnVehicle shows a player aboard a boat, standing at a point
	// of its deck.
	OpcodeGetOnVehicle = opcode.GameServerGetOnVehicle
	// OpcodeGetOffVehicle shows a player stepping off a boat.
	OpcodeGetOffVehicle = opcode.GameServerGetOffVehicle
	// OpcodeMoveToLocationInVehicle shows a player walking across a boat's
	// deck.
	OpcodeMoveToLocationInVehicle = opcode.GameServerMoveToLocationInVehicle
	// OpcodeStopMoveInVehicle stops a player's walk on a boat's deck.
	OpcodeStopMoveInVehicle = opcode.GameServerStopMoveInVehicle
	// OpcodeValidateLocationInVehicle corrects a player's position on a
	// boat's deck. Nothing sends it: a passenger's drift is corrected with
	// GetOnVehicle instead.
	OpcodeValidateLocationInVehicle = opcode.GameServerValidateLocationInVehicle
)

// Boat passenger system messages.
const (
	SystemMessageEnterPeacefulZone    = wireconst.SystemMessageEnterPeacefulZone
	SystemMessageExitPeacefulZone     = wireconst.SystemMessageExitPeacefulZone
	SystemMessageNotCorrectBoatTicket = wireconst.SystemMessageNotCorrectBoatTicket
	SystemMessageReleasePetOnBoat     = wireconst.SystemMessageReleasePetOnBoat
)

// FrameGetOnVehicle builds the packet showing player objectID aboard boat
// boatID at deck point at.
func FrameGetOnVehicle(objectID, boatID int32, at location.Location) wire.Frame {
	w := newWriter()
	layout.EncodeGetOnVehicle(w, layout.GetOnVehicle{ObjectID: objectID, BoatID: boatID, At: at})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameGetOffVehicle builds the packet showing player objectID stepping off
// boat boatID toward at.
func FrameGetOffVehicle(objectID, boatID int32, at location.Location) wire.Frame {
	w := newWriter()
	layout.EncodeGetOffVehicle(w, layout.GetOffVehicle{ObjectID: objectID, BoatID: boatID, At: at})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameMoveToLocationInVehicle builds the packet showing player objectID
// walking from deck point origin to deck point target of boat boatID.
func FrameMoveToLocationInVehicle(objectID, boatID int32, target, origin location.Location) wire.Frame {
	w := newWriter()
	layout.EncodeMoveToLocationInVehicle(w, layout.MoveToLocationInVehicle{ObjectID: objectID, BoatID: boatID, Target: target, Origin: origin})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameStopMoveInVehicle builds the packet stopping player objectID at deck
// point at of boat boatID, facing heading.
func FrameStopMoveInVehicle(objectID, boatID int32, at location.Location, heading int) wire.Frame {
	w := newWriter()
	layout.EncodeStopMoveInVehicle(w, layout.StopMoveInVehicle{ObjectID: objectID, BoatID: boatID, At: at, Heading: int32(heading)})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameValidateLocationInVehicle builds the packet setting player objectID
// at deck point at of boat boatID, facing heading.
func FrameValidateLocationInVehicle(objectID, boatID int32, at location.Location, heading int) wire.Frame {
	w := newWriter()
	layout.EncodeValidateLocationInVehicle(w, layout.ValidateLocationInVehicle{ObjectID: objectID, BoatID: boatID, At: at, Heading: int32(heading)})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
