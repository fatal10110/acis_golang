package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// EventTrigger turns a client-side map effect on or off.
type EventTrigger struct {
	EventID int32
	Active  bool
}

// EncodeEventTrigger writes an EventTrigger payload.
func EncodeEventTrigger(w *wire.Writer, p EventTrigger) {
	w.WriteUint8(opcode.GameServerEventTrigger)
	w.WriteInt32(p.EventID)
	writeByteFlag(w, p.Active)
}

// DecodeEventTrigger parses an EventTrigger payload.
func DecodeEventTrigger(payload []byte) (EventTrigger, error) {
	r := newReader("EventTrigger", opcode.GameServerEventTrigger, payload)
	return decoded(&r, EventTrigger{EventID: r.ReadInt32(), Active: r.byteFlag()})
}
