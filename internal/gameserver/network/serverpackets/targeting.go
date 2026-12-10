package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/model/location"
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

const (
	// OpcodeStatusUpdate is the wire opcode for StatusUpdate.
	OpcodeStatusUpdate = opcode.GameServerStatusUpdate
	// OpcodeTargetSelected is the wire opcode broadcast when a player selects a target.
	OpcodeTargetSelected = opcode.GameServerTargetSelected
	// OpcodeTargetUnselected is the wire opcode broadcast when a player clears target.
	OpcodeTargetUnselected = opcode.GameServerTargetUnselected
	// OpcodeMyTargetSelected is the wire opcode sent to the selecting player.
	OpcodeMyTargetSelected = opcode.GameServerMyTargetSelected
)

// StatusType is the numeric id used by StatusUpdate attributes.
type StatusType = wireconst.StatusType

const (
	StatusCurrentHP   = wireconst.StatusCurrentHP
	StatusMaxHP       = wireconst.StatusMaxHP
	StatusCurrentMP   = wireconst.StatusCurrentMP
	StatusMaxMP       = wireconst.StatusMaxMP
	StatusSP          = wireconst.StatusSP
	StatusCurrentLoad = wireconst.StatusCurrentLoad
	StatusMaxLoad     = wireconst.StatusMaxLoad
	StatusAttackSpeed = wireconst.StatusAttackSpeed
	StatusCastSpeed   = wireconst.StatusCastSpeed
	StatusKarma       = wireconst.StatusKarma
	StatusCurrentCP   = wireconst.StatusCurrentCP
	StatusMaxCP       = wireconst.StatusMaxCP
)

// StatusAttribute is one type/value pair in a StatusUpdate packet.
type StatusAttribute = layout.StatusAttribute

// FrameMyTargetSelected builds the selecting client's target confirmation.
func FrameMyTargetSelected(objectID int32, color int) wire.Frame {
	w := newWriter()
	layout.EncodeMyTargetSelected(w, layout.MyTargetSelected{ObjectID: objectID, Color: int16(color)})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameTargetSelected builds the observer broadcast for a selected target.
func FrameTargetSelected(objectID, targetID int32, at location.Location) wire.Frame {
	w := newWriter()
	layout.EncodeTargetSelected(w, layout.TargetSelected{ObjectID: objectID, TargetID: targetID, At: at})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameTargetUnselected builds the observer broadcast for a cleared target.
func FrameTargetUnselected(objectID int32, at location.Location) wire.Frame {
	w := newWriter()
	layout.EncodeTargetUnselected(w, layout.TargetUnselected{ObjectID: objectID, At: at})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameStatusUpdate builds a StatusUpdate packet for one object.
func FrameStatusUpdate(objectID int32, attrs []StatusAttribute) wire.Frame {
	w := newWriter()
	layout.EncodeStatusUpdate(w, layout.StatusUpdate{ObjectID: objectID, Attributes: attrs})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
