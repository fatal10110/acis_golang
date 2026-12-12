package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// MoveToLocation reports a creature starting to move toward a world
// coordinate.
type MoveToLocation struct {
	ObjectID    int32
	Destination location.Location
	Origin      location.Location
}

// EncodeMoveToLocation writes a MoveToLocation payload.
func EncodeMoveToLocation(w *wire.Writer, p MoveToLocation) {
	w.WriteUint8(opcode.GameServerMoveToLocation)
	w.WriteInt32(p.ObjectID)
	writeLocation(w, p.Destination)
	writeLocation(w, p.Origin)
}

// DecodeMoveToLocation parses a MoveToLocation payload.
func DecodeMoveToLocation(payload []byte) (MoveToLocation, error) {
	r := newReader("MoveToLocation", opcode.GameServerMoveToLocation, payload)
	return decoded(&r, MoveToLocation{ObjectID: r.ReadInt32(), Destination: r.location(), Origin: r.location()})
}

// MoveToPawn reports a creature moving toward another object.
type MoveToPawn struct {
	ObjectID int32
	TargetID int32
	// Distance is how close to the target the creature stops.
	Distance int32
	Origin   location.Location
}

// EncodeMoveToPawn writes a MoveToPawn payload.
func EncodeMoveToPawn(w *wire.Writer, p MoveToPawn) {
	w.WriteUint8(opcode.GameServerMoveToPawn)
	w.WriteInt32(p.ObjectID)
	w.WriteInt32(p.TargetID)
	w.WriteInt32(p.Distance)
	writeLocation(w, p.Origin)
}

// DecodeMoveToPawn parses a MoveToPawn payload.
func DecodeMoveToPawn(payload []byte) (MoveToPawn, error) {
	r := newReader("MoveToPawn", opcode.GameServerMoveToPawn, payload)
	return decoded(&r, MoveToPawn{ObjectID: r.ReadInt32(), TargetID: r.ReadInt32(), Distance: r.ReadInt32(), Origin: r.location()})
}

// StopMove reports a creature that stopped moving, and where.
type StopMove struct {
	ObjectID int32
	At       location.Location
	Heading  int32
}

// EncodeStopMove writes a StopMove payload.
func EncodeStopMove(w *wire.Writer, p StopMove) {
	w.WriteUint8(opcode.GameServerStopMove)
	w.WriteInt32(p.ObjectID)
	writeLocation(w, p.At)
	w.WriteInt32(p.Heading)
}

// DecodeStopMove parses a StopMove payload.
func DecodeStopMove(payload []byte) (StopMove, error) {
	r := newReader("StopMove", opcode.GameServerStopMove, payload)
	return decoded(&r, StopMove{ObjectID: r.ReadInt32(), At: r.location(), Heading: r.ReadInt32()})
}

// ValidateLocation corrects the position a client shows for a creature.
type ValidateLocation struct {
	ObjectID int32
	At       location.Location
	Heading  int32
}

// EncodeValidateLocation writes a ValidateLocation payload.
func EncodeValidateLocation(w *wire.Writer, p ValidateLocation) {
	w.WriteUint8(opcode.GameServerValidateLocation)
	w.WriteInt32(p.ObjectID)
	writeLocation(w, p.At)
	w.WriteInt32(p.Heading)
}

// DecodeValidateLocation parses a ValidateLocation payload.
func DecodeValidateLocation(payload []byte) (ValidateLocation, error) {
	r := newReader("ValidateLocation", opcode.GameServerValidateLocation, payload)
	return decoded(&r, ValidateLocation{ObjectID: r.ReadInt32(), At: r.location(), Heading: r.ReadInt32()})
}

// TeleportToLocation reports an object that changed position without moving
// there.
type TeleportToLocation struct {
	ObjectID int32
	To       location.Location
	// Fast corrects the position in place; otherwise the client shows a
	// black screen for the transition.
	Fast bool
}

// EncodeTeleportToLocation writes a TeleportToLocation payload.
func EncodeTeleportToLocation(w *wire.Writer, p TeleportToLocation) {
	w.WriteUint8(opcode.GameServerTeleportToLocation)
	w.WriteInt32(p.ObjectID)
	writeLocation(w, p.To)
	w.WriteInt32(wire.BoolInt32(p.Fast))
}

// DecodeTeleportToLocation parses a TeleportToLocation payload.
func DecodeTeleportToLocation(payload []byte) (TeleportToLocation, error) {
	r := newReader("TeleportToLocation", opcode.GameServerTeleportToLocation, payload)
	return decoded(&r, TeleportToLocation{ObjectID: r.ReadInt32(), To: r.location(), Fast: r.flag()})
}

// ChangeMoveType reports a creature switching between walking and running.
type ChangeMoveType struct {
	ObjectID int32
	Running  bool
	Swimming bool
}

// EncodeChangeMoveType writes a ChangeMoveType payload.
func EncodeChangeMoveType(w *wire.Writer, p ChangeMoveType) {
	w.WriteUint8(opcode.GameServerChangeMoveType)
	w.WriteInt32(p.ObjectID)
	w.WriteInt32(wire.BoolInt32(p.Running))
	w.WriteInt32(wire.BoolInt32(p.Swimming))
}

// DecodeChangeMoveType parses a ChangeMoveType payload.
func DecodeChangeMoveType(payload []byte) (ChangeMoveType, error) {
	r := newReader("ChangeMoveType", opcode.GameServerChangeMoveType, payload)
	return decoded(&r, ChangeMoveType{ObjectID: r.ReadInt32(), Running: r.flag(), Swimming: r.flag()})
}

// ChangeWaitType reports a creature sitting down, standing up or faking
// death.
type ChangeWaitType struct {
	ObjectID int32
	WaitType wireconst.WaitType
	At       location.Location
}

// EncodeChangeWaitType writes a ChangeWaitType payload.
func EncodeChangeWaitType(w *wire.Writer, p ChangeWaitType) {
	w.WriteUint8(opcode.GameServerChangeWaitType)
	w.WriteInt32(p.ObjectID)
	w.WriteInt32(int32(p.WaitType))
	writeLocation(w, p.At)
}

// DecodeChangeWaitType parses a ChangeWaitType payload.
func DecodeChangeWaitType(payload []byte) (ChangeWaitType, error) {
	r := newReader("ChangeWaitType", opcode.GameServerChangeWaitType, payload)
	return decoded(&r, ChangeWaitType{ObjectID: r.ReadInt32(), WaitType: wireconst.WaitType(r.ReadInt32()), At: r.location()})
}

// StartRotation turns a creature toward a new heading.
type StartRotation struct {
	ObjectID int32
	Degree   int32
	Side     int32
	Speed    int32
}

// EncodeStartRotation writes a StartRotation payload.
func EncodeStartRotation(w *wire.Writer, p StartRotation) {
	w.WriteUint8(opcode.GameServerStartRotation)
	w.WriteInt32(p.ObjectID)
	w.WriteInt32(p.Degree)
	w.WriteInt32(p.Side)
	w.WriteInt32(p.Speed)
}

// DecodeStartRotation parses a StartRotation payload.
func DecodeStartRotation(payload []byte) (StartRotation, error) {
	r := newReader("StartRotation", opcode.GameServerStartRotation, payload)
	return decoded(&r, StartRotation{ObjectID: r.ReadInt32(), Degree: r.ReadInt32(), Side: r.ReadInt32(), Speed: r.ReadInt32()})
}

// StopRotation ends a creature's turn. The wire ends with the low byte of
// Degree.
type StopRotation struct {
	ObjectID int32
	Degree   int32
	Speed    int32
}

// EncodeStopRotation writes a StopRotation payload.
func EncodeStopRotation(w *wire.Writer, p StopRotation) {
	w.WriteUint8(opcode.GameServerStopRotation)
	w.WriteInt32(p.ObjectID)
	w.WriteInt32(p.Degree)
	w.WriteInt32(p.Speed)
	w.WriteUint8(uint8(p.Degree))
}

// DecodeStopRotation parses a StopRotation payload.
func DecodeStopRotation(payload []byte) (StopRotation, error) {
	r := newReader("StopRotation", opcode.GameServerStopRotation, payload)
	p := StopRotation{ObjectID: r.ReadInt32(), Degree: r.ReadInt32(), Speed: r.ReadInt32()}
	r.fixedByte(uint8(p.Degree))
	return decoded(&r, p)
}
