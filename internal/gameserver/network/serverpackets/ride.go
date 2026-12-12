package serverpackets

import (
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

const OpcodeRide = opcode.GameServerRide

// FrameRide builds the mount transition packet for a player mounting the
// npcID template, whose ride type is mountType.
func FrameRide(objectID, mountType, npcID int32) wire.Frame {
	return frameRide(objectID, true, mountType, npcID)
}

// FrameDismount builds the dismount transition packet for a player.
func FrameDismount(objectID int32) wire.Frame {
	return frameRide(objectID, false, 0, 0)
}

// frameRide builds the Ride packet: mount or dismount, the ride type and the
// ride class, npcID + 1000000.
func frameRide(objectID int32, mounted bool, mountType, npcID int32) wire.Frame {
	w := newWriter()
	layout.EncodeRide(w, layout.Ride{ObjectID: objectID, Mounted: mounted, MountType: mountType, TemplateID: npcID + 1_000_000})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
