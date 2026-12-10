package serverpackets

import (
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

const (
	// OpcodeRevive is the wire opcode for Revive.
	OpcodeRevive = opcode.GameServerRevive
	// OpcodeRestartResponse is the wire opcode for RestartResponse.
	OpcodeRestartResponse = opcode.GameServerRestartResponse
	// OpcodeLeaveWorld is the wire opcode for LeaveWorld.
	OpcodeLeaveWorld = opcode.GameServerLeaveWorld
)

// FrameRevive builds the object revive packet.
func FrameRevive(objectID int32) wire.Frame {
	w := newWriter()
	layout.EncodeRevive(w, layout.Revive{ObjectID: objectID})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameRestartResponse builds a RestartResponse packet as an owned frame.
func FrameRestartResponse(ok bool) wire.Frame {
	w := newFrameWriter(OpcodeRestartResponse)
	if ok {
		w.WriteInt32(1)
	} else {
		w.WriteInt32(0)
	}
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameLeaveWorld builds the static LeaveWorld packet as an owned frame.
func FrameLeaveWorld() wire.Frame {
	w := newWriter()
	layout.EncodeLeaveWorld(w)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
