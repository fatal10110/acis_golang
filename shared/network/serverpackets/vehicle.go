package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// VehicleInfo shows a boat where it stands.
type VehicleInfo struct {
	ObjectID int32
	At       location.Location
	Heading  int32
}

// EncodeVehicleInfo writes a VehicleInfo payload.
func EncodeVehicleInfo(w *wire.Writer, p VehicleInfo) {
	writeVehiclePosition(w, opcode.GameServerVehicleInfo, p.ObjectID, p.At, p.Heading)
}

// DecodeVehicleInfo parses a VehicleInfo payload.
func DecodeVehicleInfo(payload []byte) (VehicleInfo, error) {
	r := newReader("VehicleInfo", opcode.GameServerVehicleInfo, payload)
	return decoded(&r, VehicleInfo{ObjectID: r.ReadInt32(), At: r.location(), Heading: r.ReadInt32()})
}

// OnVehicleCheckLocation corrects a passenger's view of the boat it rides
// on.
type OnVehicleCheckLocation struct {
	ObjectID int32
	At       location.Location
	Heading  int32
}

// EncodeOnVehicleCheckLocation writes an OnVehicleCheckLocation payload.
func EncodeOnVehicleCheckLocation(w *wire.Writer, p OnVehicleCheckLocation) {
	writeVehiclePosition(w, opcode.GameServerOnVehicleCheckLocation, p.ObjectID, p.At, p.Heading)
}

// DecodeOnVehicleCheckLocation parses an OnVehicleCheckLocation payload.
func DecodeOnVehicleCheckLocation(payload []byte) (OnVehicleCheckLocation, error) {
	r := newReader("OnVehicleCheckLocation", opcode.GameServerOnVehicleCheckLocation, payload)
	return decoded(&r, OnVehicleCheckLocation{ObjectID: r.ReadInt32(), At: r.location(), Heading: r.ReadInt32()})
}

func writeVehiclePosition(w *wire.Writer, op byte, objectID int32, at location.Location, heading int32) {
	w.WriteUint8(op)
	w.WriteInt32(objectID)
	writeLocation(w, at)
	w.WriteInt32(heading)
}

// VehicleDeparture sets a boat moving toward Destination.
type VehicleDeparture struct {
	ObjectID      int32
	MoveSpeed     int32
	RotationSpeed int32
	Destination   location.Location
}

// EncodeVehicleDeparture writes a VehicleDeparture payload.
func EncodeVehicleDeparture(w *wire.Writer, p VehicleDeparture) {
	w.WriteUint8(opcode.GameServerVehicleDeparture)
	w.WriteInt32(p.ObjectID)
	w.WriteInt32(p.MoveSpeed)
	w.WriteInt32(p.RotationSpeed)
	writeLocation(w, p.Destination)
}

// DecodeVehicleDeparture parses a VehicleDeparture payload.
func DecodeVehicleDeparture(payload []byte) (VehicleDeparture, error) {
	r := newReader("VehicleDeparture", opcode.GameServerVehicleDeparture, payload)
	p := VehicleDeparture{ObjectID: r.ReadInt32(), MoveSpeed: r.ReadInt32(), RotationSpeed: r.ReadInt32(), Destination: r.location()}
	return decoded(&r, p)
}

// VehicleStarted tells whether a boat runs its route.
type VehicleStarted struct {
	ObjectID int32
	Moving   bool
}

// EncodeVehicleStarted writes a VehicleStarted payload.
func EncodeVehicleStarted(w *wire.Writer, p VehicleStarted) {
	w.WriteUint8(opcode.GameServerVehicleStarted)
	w.WriteInt32(p.ObjectID)
	w.WriteInt32(wire.BoolInt32(p.Moving))
}

// DecodeVehicleStarted parses a VehicleStarted payload.
func DecodeVehicleStarted(payload []byte) (VehicleStarted, error) {
	r := newReader("VehicleStarted", opcode.GameServerVehicleStarted, payload)
	return decoded(&r, VehicleStarted{ObjectID: r.ReadInt32(), Moving: r.flag()})
}

// BoatSay is a boat schedule line: a system message shown on the boat chat
// channel, said by no one. It shares CreatureSay's opcode, with the boat
// sysstring and a message id in place of the speaker's name and text.
type BoatSay struct {
	MessageID int32
}

// EncodeBoatSay writes a BoatSay payload.
func EncodeBoatSay(w *wire.Writer, p BoatSay) {
	w.WriteUint8(opcode.GameServerCreatureSay)
	w.WriteInt32(0)
	w.WriteInt32(wireconst.SayTypeBoat)
	w.WriteInt32(wireconst.SysStringBoat)
	w.WriteInt32(p.MessageID)
}

// DecodeBoatSay parses a BoatSay payload.
func DecodeBoatSay(payload []byte) (BoatSay, error) {
	r := newReader("BoatSay", opcode.GameServerCreatureSay, payload)
	r.fixed(0)
	r.fixed(wireconst.SayTypeBoat)
	r.fixed(wireconst.SysStringBoat)
	return decoded(&r, BoatSay{MessageID: r.ReadInt32()})
}
