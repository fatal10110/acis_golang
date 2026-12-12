package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// DoorInfo is a door as a player first sees it. ShowHP shows its HP bar.
type DoorInfo struct {
	ObjectID  int32
	DoorID    int32
	ShowHP    bool
	Closed    bool
	MaxHP, HP int32
}

// EncodeDoorInfo writes a DoorInfo payload.
func EncodeDoorInfo(w *wire.Writer, p DoorInfo) {
	w.WriteUint8(opcode.GameServerDoorInfo)
	w.WriteInt32(p.ObjectID)
	w.WriteInt32(p.DoorID)
	writeFlag(w, p.ShowHP)
	w.WriteInt32(1)
	writeFlag(w, p.Closed)
	w.WriteInt32(p.MaxHP)
	w.WriteInt32(p.HP)
	w.WriteInt32(0)
	w.WriteInt32(0)
}

// DecodeDoorInfo parses a DoorInfo payload.
func DecodeDoorInfo(payload []byte) (DoorInfo, error) {
	r := newReader("DoorInfo", opcode.GameServerDoorInfo, payload)
	p := DoorInfo{ObjectID: r.ReadInt32(), DoorID: r.ReadInt32(), ShowHP: r.flag()}
	r.fixed(1)
	p.Closed = r.flag()
	p.MaxHP, p.HP = r.ReadInt32(), r.ReadInt32()
	r.fixed(0)
	r.fixed(0)
	return decoded(&r, p)
}

// DoorStatusUpdate is a door's new state. Damage is the damage look the
// client draws it with.
type DoorStatusUpdate struct {
	ObjectID  int32
	Closed    bool
	Damage    int32
	ShowHP    bool
	DoorID    int32
	MaxHP, HP int32
}

// EncodeDoorStatusUpdate writes a DoorStatusUpdate payload.
func EncodeDoorStatusUpdate(w *wire.Writer, p DoorStatusUpdate) {
	w.WriteUint8(opcode.GameServerDoorStatusUpdate)
	w.WriteInt32(p.ObjectID)
	writeFlag(w, p.Closed)
	w.WriteInt32(p.Damage)
	writeFlag(w, p.ShowHP)
	w.WriteInt32(p.DoorID)
	w.WriteInt32(p.MaxHP)
	w.WriteInt32(p.HP)
}

// DecodeDoorStatusUpdate parses a DoorStatusUpdate payload.
func DecodeDoorStatusUpdate(payload []byte) (DoorStatusUpdate, error) {
	r := newReader("DoorStatusUpdate", opcode.GameServerDoorStatusUpdate, payload)
	return decoded(&r, DoorStatusUpdate{
		ObjectID: r.ReadInt32(), Closed: r.flag(), Damage: r.ReadInt32(), ShowHP: r.flag(),
		DoorID: r.ReadInt32(), MaxHP: r.ReadInt32(), HP: r.ReadInt32(),
	})
}

// StaticObjectInfo names a static object: its id in the static object table
// and its object id.
type StaticObjectInfo struct {
	StaticObjectID int32
	ObjectID       int32
}

// EncodeStaticObjectInfo writes a StaticObjectInfo payload.
func EncodeStaticObjectInfo(w *wire.Writer, p StaticObjectInfo) {
	w.WriteUint8(opcode.GameServerStaticObjectInfo)
	w.WriteInt32(p.StaticObjectID)
	w.WriteInt32(p.ObjectID)
}

// DecodeStaticObjectInfo parses a StaticObjectInfo payload.
func DecodeStaticObjectInfo(payload []byte) (StaticObjectInfo, error) {
	r := newReader("StaticObjectInfo", opcode.GameServerStaticObjectInfo, payload)
	return decoded(&r, StaticObjectInfo{StaticObjectID: r.ReadInt32(), ObjectID: r.ReadInt32()})
}

// ChairSit seats a player on a static object.
type ChairSit struct {
	PlayerID       int32
	StaticObjectID int32
}

// EncodeChairSit writes a ChairSit payload.
func EncodeChairSit(w *wire.Writer, p ChairSit) {
	w.WriteUint8(opcode.GameServerChairSit)
	w.WriteInt32(p.PlayerID)
	w.WriteInt32(p.StaticObjectID)
}

// DecodeChairSit parses a ChairSit payload.
func DecodeChairSit(payload []byte) (ChairSit, error) {
	r := newReader("ChairSit", opcode.GameServerChairSit, payload)
	return decoded(&r, ChairSit{PlayerID: r.ReadInt32(), StaticObjectID: r.ReadInt32()})
}

// ShowTownMap opens a town map at the position it marks.
type ShowTownMap struct {
	Texture string
	X, Y    int32
}

// EncodeShowTownMap writes a ShowTownMap payload.
func EncodeShowTownMap(w *wire.Writer, p ShowTownMap) {
	w.WriteUint8(opcode.GameServerShowTownMap)
	w.WriteString(p.Texture)
	w.WriteInt32(p.X)
	w.WriteInt32(p.Y)
}

// DecodeShowTownMap parses a ShowTownMap payload.
func DecodeShowTownMap(payload []byte) (ShowTownMap, error) {
	r := newReader("ShowTownMap", opcode.GameServerShowTownMap, payload)
	return decoded(&r, ShowTownMap{Texture: r.ReadString(), X: r.ReadInt32(), Y: r.ReadInt32()})
}
