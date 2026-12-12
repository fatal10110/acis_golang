package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// ObserverStart puts the client in observer mode at a viewpoint.
type ObserverStart struct {
	At    location.Location
	Yaw   int32
	Pitch int32
}

// EncodeObserverStart writes an ObserverStart payload.
func EncodeObserverStart(w *wire.Writer, p ObserverStart) {
	w.WriteUint8(opcode.GameServerObserverStart)
	writeLocation(w, p.At)
	w.WriteInt32(p.Yaw)
	w.WriteInt32(p.Pitch)
}

// DecodeObserverStart parses an ObserverStart payload.
func DecodeObserverStart(payload []byte) (ObserverStart, error) {
	r := newReader("ObserverStart", opcode.GameServerObserverStart, payload)
	return decoded(&r, ObserverStart{At: r.location(), Yaw: r.ReadInt32(), Pitch: r.ReadInt32()})
}

// ObserverEnd takes the client out of observer mode, back to To.
type ObserverEnd struct {
	To location.Location
}

// EncodeObserverEnd writes an ObserverEnd payload.
func EncodeObserverEnd(w *wire.Writer, p ObserverEnd) {
	w.WriteUint8(opcode.GameServerObserverEnd)
	writeLocation(w, p.To)
}

// DecodeObserverEnd parses an ObserverEnd payload.
func DecodeObserverEnd(payload []byte) (ObserverEnd, error) {
	r := newReader("ObserverEnd", opcode.GameServerObserverEnd, payload)
	return decoded(&r, ObserverEnd{To: r.location()})
}
