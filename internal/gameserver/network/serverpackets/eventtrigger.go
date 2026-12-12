package serverpackets

import (
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeEventTrigger is the wire opcode for EventTrigger, which turns a
// client-side map effect on or off.
const OpcodeEventTrigger = opcode.GameServerEventTrigger

// FrameEventTrigger builds the EventTrigger packet for the map effect
// eventID as an owned frame.
func FrameEventTrigger(eventID int32, active bool) wire.Frame {
	w := newWriter()
	layout.EncodeEventTrigger(w, layout.EventTrigger{EventID: eventID, Active: active})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
