package serverpackets

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/model/door"
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

const (
	// OpcodeDoorInfo is the wire opcode for DoorInfo, the initial door state.
	OpcodeDoorInfo = opcode.GameServerDoorInfo
	// OpcodeDoorStatusUpdate is the wire opcode for a door state update.
	OpcodeDoorStatusUpdate = opcode.GameServerDoorStatusUpdate
	// OpcodeStaticObjectInfo is the wire opcode for StaticObjectInfo.
	OpcodeStaticObjectInfo = opcode.GameServerStaticObjectInfo
	// OpcodeChairSit is the wire opcode for ChairSit.
	OpcodeChairSit = opcode.GameServerChairSit
	// OpcodeShowTownMap is the wire opcode for ShowTownMap.
	OpcodeShowTownMap = opcode.GameServerShowTownMap
)

type doorPacketObject interface {
	ObjectID() int32
	DoorID() int
	Opened() bool
	MaxHP() int
	HP() int
	Damage() int
}

type staticPacketObject interface {
	ObjectID() int32
	StaticObjectID() int
}

// FrameDoorInfo builds the initial door info packet.
func FrameDoorInfo(d doorPacketObject, showHP bool) wire.Frame {
	w := newWriter()
	layout.EncodeDoorInfo(w, layout.DoorInfo{
		ObjectID: d.ObjectID(),
		DoorID:   int32(d.DoorID()),
		ShowHP:   showHP,
		Closed:   !d.Opened(),
		MaxHP:    int32(d.MaxHP()),
		HP:       int32(d.HP()),
	})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// DoorFrameBuilder implements door.FrameBuilder over this package's frame
// constructors, so the domain door package never touches wire encoding.
type DoorFrameBuilder struct{}

// StatusUpdate builds d's current-state status update frame.
func (DoorFrameBuilder) StatusUpdate(d *door.Object, showHP bool) wire.Frame {
	return FrameDoorStatusUpdate(d, showHP)
}

// FrameDoorStatusUpdate builds a door state update packet.
func FrameDoorStatusUpdate(d doorPacketObject, showHP bool) wire.Frame {
	w := newWriter()
	layout.EncodeDoorStatusUpdate(w, layout.DoorStatusUpdate{
		ObjectID: d.ObjectID(),
		Closed:   !d.Opened(),
		Damage:   int32(d.Damage()),
		ShowHP:   showHP,
		DoorID:   int32(d.DoorID()),
		MaxHP:    int32(d.MaxHP()),
		HP:       int32(d.HP()),
	})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameStaticObjectInfo builds the static object info packet.
func FrameStaticObjectInfo(obj staticPacketObject) wire.Frame {
	w := newWriter()
	layout.EncodeStaticObjectInfo(w, layout.StaticObjectInfo{StaticObjectID: int32(obj.StaticObjectID()), ObjectID: obj.ObjectID()})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameChairSit builds the static-object chair sit packet.
func FrameChairSit(playerID int32, staticID int) wire.Frame {
	w := newWriter()
	layout.EncodeChairSit(w, layout.ChairSit{PlayerID: playerID, StaticObjectID: int32(staticID)})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameShowTownMap builds a town map packet.
func FrameShowTownMap(texture string, x, y int) wire.Frame {
	w := newWriter()
	layout.EncodeShowTownMap(w, layout.ShowTownMap{Texture: texture, X: int32(x), Y: int32(y)})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
