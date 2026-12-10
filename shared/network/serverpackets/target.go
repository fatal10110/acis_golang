package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// MyTargetSelected confirms a client's own target selection.
type MyTargetSelected struct {
	ObjectID int32
	// Color is the level difference the client tints the target's name by;
	// it is negative for a stronger target.
	Color int16
}

// EncodeMyTargetSelected writes a MyTargetSelected payload.
func EncodeMyTargetSelected(w *wire.Writer, p MyTargetSelected) {
	w.WriteUint8(opcode.GameServerMyTargetSelected)
	w.WriteInt32(p.ObjectID)
	w.WriteUint16(uint16(p.Color))
}

// DecodeMyTargetSelected parses a MyTargetSelected payload.
func DecodeMyTargetSelected(payload []byte) (MyTargetSelected, error) {
	r := newReader("MyTargetSelected", opcode.GameServerMyTargetSelected, payload)
	return decoded(&r, MyTargetSelected{ObjectID: r.ReadInt32(), Color: int16(r.ReadUint16())})
}

// TargetSelected tells observers that a creature selected a target.
type TargetSelected struct {
	ObjectID int32
	TargetID int32
	// At is the selecting creature's position.
	At location.Location
}

// EncodeTargetSelected writes a TargetSelected payload.
func EncodeTargetSelected(w *wire.Writer, p TargetSelected) {
	w.WriteUint8(opcode.GameServerTargetSelected)
	w.WriteInt32(p.ObjectID)
	w.WriteInt32(p.TargetID)
	writeLocation(w, p.At)
}

// DecodeTargetSelected parses a TargetSelected payload.
func DecodeTargetSelected(payload []byte) (TargetSelected, error) {
	r := newReader("TargetSelected", opcode.GameServerTargetSelected, payload)
	return decoded(&r, TargetSelected{ObjectID: r.ReadInt32(), TargetID: r.ReadInt32(), At: r.location()})
}

// TargetUnselected tells observers that a creature dropped its target.
type TargetUnselected struct {
	ObjectID int32
	At       location.Location
}

// EncodeTargetUnselected writes a TargetUnselected payload.
func EncodeTargetUnselected(w *wire.Writer, p TargetUnselected) {
	w.WriteUint8(opcode.GameServerTargetUnselected)
	w.WriteInt32(p.ObjectID)
	writeLocation(w, p.At)
}

// DecodeTargetUnselected parses a TargetUnselected payload.
func DecodeTargetUnselected(payload []byte) (TargetUnselected, error) {
	r := newReader("TargetUnselected", opcode.GameServerTargetUnselected, payload)
	return decoded(&r, TargetUnselected{ObjectID: r.ReadInt32(), At: r.location()})
}

// StatusAttribute is one type/value pair in a StatusUpdate packet. Value goes
// on the wire as an int32.
type StatusAttribute struct {
	Type  wireconst.StatusType
	Value int
}

// statusAttributeSize is the wire length of one StatusAttribute.
const statusAttributeSize = 2 * 4

// StatusUpdate carries the attributes of one object that changed.
type StatusUpdate struct {
	ObjectID   int32
	Attributes []StatusAttribute
}

// EncodeStatusUpdate writes a StatusUpdate payload.
func EncodeStatusUpdate(w *wire.Writer, p StatusUpdate) {
	w.WriteUint8(opcode.GameServerStatusUpdate)
	w.WriteInt32(p.ObjectID)
	w.WriteInt32(int32(len(p.Attributes)))
	for _, attr := range p.Attributes {
		w.WriteInt32(int32(attr.Type))
		w.WriteInt32(int32(attr.Value))
	}
}

// DecodeStatusUpdate parses a StatusUpdate payload.
func DecodeStatusUpdate(payload []byte) (StatusUpdate, error) {
	r := newReader("StatusUpdate", opcode.GameServerStatusUpdate, payload)
	p := StatusUpdate{ObjectID: r.ReadInt32()}
	if n := r.count(statusAttributeSize); n > 0 {
		p.Attributes = make([]StatusAttribute, n)
		for i := range p.Attributes {
			p.Attributes[i] = StatusAttribute{Type: wireconst.StatusType(r.ReadInt32()), Value: int(r.ReadInt32())}
		}
	}
	return decoded(&r, p)
}
