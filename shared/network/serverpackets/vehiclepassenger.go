package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// GetOnVehicle shows a player aboard a boat, standing at a point of its
// deck.
type GetOnVehicle struct {
	ObjectID int32
	BoatID   int32
	At       location.Location
}

// EncodeGetOnVehicle writes a GetOnVehicle payload.
func EncodeGetOnVehicle(w *wire.Writer, p GetOnVehicle) {
	writePassenger(w, opcode.GameServerGetOnVehicle, p.ObjectID, p.BoatID, p.At)
}

// DecodeGetOnVehicle parses a GetOnVehicle payload.
func DecodeGetOnVehicle(payload []byte) (GetOnVehicle, error) {
	r := newReader("GetOnVehicle", opcode.GameServerGetOnVehicle, payload)
	return decoded(&r, GetOnVehicle{ObjectID: r.ReadInt32(), BoatID: r.ReadInt32(), At: r.location()})
}

// GetOffVehicle shows a player stepping off a boat toward a point.
type GetOffVehicle struct {
	ObjectID int32
	BoatID   int32
	At       location.Location
}

// EncodeGetOffVehicle writes a GetOffVehicle payload.
func EncodeGetOffVehicle(w *wire.Writer, p GetOffVehicle) {
	writePassenger(w, opcode.GameServerGetOffVehicle, p.ObjectID, p.BoatID, p.At)
}

// DecodeGetOffVehicle parses a GetOffVehicle payload.
func DecodeGetOffVehicle(payload []byte) (GetOffVehicle, error) {
	r := newReader("GetOffVehicle", opcode.GameServerGetOffVehicle, payload)
	return decoded(&r, GetOffVehicle{ObjectID: r.ReadInt32(), BoatID: r.ReadInt32(), At: r.location()})
}

func writePassenger(w *wire.Writer, op byte, objectID, boatID int32, at location.Location) {
	w.WriteUint8(op)
	w.WriteInt32(objectID)
	w.WriteInt32(boatID)
	writeLocation(w, at)
}

// MoveToLocationInVehicle shows a player walking from Origin to Target on a
// boat's deck.
type MoveToLocationInVehicle struct {
	ObjectID int32
	BoatID   int32
	Target   location.Location
	Origin   location.Location
}

// EncodeMoveToLocationInVehicle writes a MoveToLocationInVehicle payload.
func EncodeMoveToLocationInVehicle(w *wire.Writer, p MoveToLocationInVehicle) {
	writePassenger(w, opcode.GameServerMoveToLocationInVehicle, p.ObjectID, p.BoatID, p.Target)
	writeLocation(w, p.Origin)
}

// DecodeMoveToLocationInVehicle parses a MoveToLocationInVehicle payload.
func DecodeMoveToLocationInVehicle(payload []byte) (MoveToLocationInVehicle, error) {
	r := newReader("MoveToLocationInVehicle", opcode.GameServerMoveToLocationInVehicle, payload)
	p := MoveToLocationInVehicle{ObjectID: r.ReadInt32(), BoatID: r.ReadInt32(), Target: r.location(), Origin: r.location()}
	return decoded(&r, p)
}

// StopMoveInVehicle stops a player's walk on a boat's deck.
type StopMoveInVehicle struct {
	ObjectID int32
	BoatID   int32
	At       location.Location
	Heading  int32
}

// EncodeStopMoveInVehicle writes a StopMoveInVehicle payload.
func EncodeStopMoveInVehicle(w *wire.Writer, p StopMoveInVehicle) {
	writePassenger(w, opcode.GameServerStopMoveInVehicle, p.ObjectID, p.BoatID, p.At)
	w.WriteInt32(p.Heading)
}

// DecodeStopMoveInVehicle parses a StopMoveInVehicle payload.
func DecodeStopMoveInVehicle(payload []byte) (StopMoveInVehicle, error) {
	r := newReader("StopMoveInVehicle", opcode.GameServerStopMoveInVehicle, payload)
	p := StopMoveInVehicle{ObjectID: r.ReadInt32(), BoatID: r.ReadInt32(), At: r.location(), Heading: r.ReadInt32()}
	return decoded(&r, p)
}

// ValidateLocationInVehicle corrects a player's position on a boat's deck.
type ValidateLocationInVehicle struct {
	ObjectID int32
	BoatID   int32
	At       location.Location
	Heading  int32
}

// EncodeValidateLocationInVehicle writes a ValidateLocationInVehicle
// payload.
func EncodeValidateLocationInVehicle(w *wire.Writer, p ValidateLocationInVehicle) {
	writePassenger(w, opcode.GameServerValidateLocationInVehicle, p.ObjectID, p.BoatID, p.At)
	w.WriteInt32(p.Heading)
}

// DecodeValidateLocationInVehicle parses a ValidateLocationInVehicle
// payload.
func DecodeValidateLocationInVehicle(payload []byte) (ValidateLocationInVehicle, error) {
	r := newReader("ValidateLocationInVehicle", opcode.GameServerValidateLocationInVehicle, payload)
	p := ValidateLocationInVehicle{ObjectID: r.ReadInt32(), BoatID: r.ReadInt32(), At: r.location(), Heading: r.ReadInt32()}
	return decoded(&r, p)
}
