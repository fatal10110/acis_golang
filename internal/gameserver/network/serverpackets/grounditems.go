package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/model/location"
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

const (
	// OpcodeSpawnItem is the wire opcode for a ground item entering sight.
	OpcodeSpawnItem = opcode.GameServerSpawnItem
	// OpcodeDropItem is the wire opcode for the animated item drop packet.
	OpcodeDropItem = opcode.GameServerDropItem
	// OpcodeGetItem is the wire opcode for the animated item pickup packet.
	OpcodeGetItem = opcode.GameServerGetItem
)

type groundItemPacketObject interface {
	ObjectID() int32
	ItemID() int32
	Count() int
	Stackable() bool
	Position() (int, int, int)
}

// FrameSpawnItem builds the static ground-item spawn packet.
func FrameSpawnItem(ground groundItemPacketObject) wire.Frame {
	x, y, z := ground.Position()
	w := newWriter()
	layout.EncodeSpawnItem(w, layout.SpawnItem{
		ObjectID:  ground.ObjectID(),
		ItemID:    ground.ItemID(),
		At:        location.Location{X: x, Y: y, Z: z},
		Stackable: ground.Stackable(),
		Count:     int32(ground.Count()),
	})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameDropItem builds the animated item drop packet.
func FrameDropItem(ground groundItemPacketObject, dropperID int32) wire.Frame {
	x, y, z := ground.Position()
	w := newWriter()
	layout.EncodeDropItem(w, layout.DropItem{
		DropperID: dropperID,
		ObjectID:  ground.ObjectID(),
		ItemID:    ground.ItemID(),
		At:        location.Location{X: x, Y: y, Z: z},
		Stackable: ground.Stackable(),
		Count:     int32(ground.Count()),
	})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameGetItem builds the animated item pickup packet.
func FrameGetItem(ground groundItemPacketObject, pickerID int32) wire.Frame {
	x, y, z := ground.Position()
	w := newWriter()
	layout.EncodeGetItem(w, layout.GetItem{PickerID: pickerID, ObjectID: ground.ObjectID(), At: location.Location{X: x, Y: y, Z: z}})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
