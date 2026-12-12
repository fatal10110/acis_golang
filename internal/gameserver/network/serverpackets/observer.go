package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/model/location"
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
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
	w := newWriter()
	layout.EncodeObserverStart(w, layout.ObserverStart{At: at, Yaw: int32(yaw), Pitch: int32(pitch)})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameObserverEnd builds the ObserverEnd packet: the position the
// observer returns to.
func FrameObserverEnd(to location.Location) wire.Frame {
	w := newWriter()
	layout.EncodeObserverEnd(w, layout.ObserverEnd{To: to})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
