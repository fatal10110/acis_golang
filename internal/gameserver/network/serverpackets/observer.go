package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

const (
	// OpcodeObserverStart puts the client in observer mode at a
	// viewpoint.
	OpcodeObserverStart = opcode.GameServerObserverStart
	// OpcodeObserverEnd takes the client out of observer mode, back to
	// the position it left.
	OpcodeObserverEnd = opcode.GameServerObserverEnd
)

// System messages of the broadcasting towers' viewpoints.
const (
	// SystemMessageOnlyViewSiege: a castle viewpoint is only open during
	// that castle's siege.
	SystemMessageOnlyViewSiege = wireconst.SystemMessageOnlyViewSiege
	// SystemMessageNoObserveWithPet: a castle viewpoint refuses a player
	// with a summon out.
	SystemMessageNoObserveWithPet = wireconst.SystemMessageNoObserveWithPet
	// SystemMessageCannotObserveInCombat: no viewpoint takes a player in
	// combat.
	SystemMessageCannotObserveInCombat = wireconst.SystemMessageCannotObserveInCombat
)

// FrameObserverStart builds the ObserverStart packet: the viewpoint's
// position, then its camera yaw and pitch.
func FrameObserverStart(at location.Location, yaw, pitch int) wire.Frame {
	w := newFrameWriter(OpcodeObserverStart)
	w.WriteInt32(int32(at.X))
	w.WriteInt32(int32(at.Y))
	w.WriteInt32(int32(at.Z))
	w.WriteInt32(int32(yaw))
	w.WriteInt32(int32(pitch))
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameObserverEnd builds the ObserverEnd packet: the position the
// observer returns to.
func FrameObserverEnd(to location.Location) wire.Frame {
	w := newFrameWriter(OpcodeObserverEnd)
	w.WriteInt32(int32(to.X))
	w.WriteInt32(int32(to.Y))
	w.WriteInt32(int32(to.Z))
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
