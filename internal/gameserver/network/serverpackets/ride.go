package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

const OpcodeRide = opcode.GameServerRide

// FrameRide builds the mount transition packet for a player mounting the
// npcID template, whose ride type is mountType.
func FrameRide(objectID, mountType, npcID int32) wire.Frame {
	return frameRide(objectID, 1, mountType, npcID)
}

// FrameDismount builds the dismount transition packet for a player.
func FrameDismount(objectID int32) wire.Frame {
	return frameRide(objectID, 0, 0, 0)
}

// frameRide writes the Ride packet: the action (1 mount, 0 dismount), the
// ride type and the ride class, npcID + 1000000.
func frameRide(objectID, action, mountType, npcID int32) wire.Frame {
	w := newFrameWriter(OpcodeRide)
	w.WriteInt32(objectID)
	w.WriteInt32(action)
	w.WriteInt32(mountType)
	w.WriteInt32(npcID + 1_000_000)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
