package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// ShowMiniMap opens a map, drawn for a Seven Signs period.
type ShowMiniMap struct {
	MapID  int32
	Period int32
}

// EncodeShowMiniMap writes a ShowMiniMap payload.
func EncodeShowMiniMap(w *wire.Writer, p ShowMiniMap) {
	w.WriteUint8(opcode.GameServerShowMiniMap)
	w.WriteInt32(p.MapID)
	w.WriteInt32(p.Period)
}

// DecodeShowMiniMap parses a ShowMiniMap payload.
func DecodeShowMiniMap(payload []byte) (ShowMiniMap, error) {
	r := newReader("ShowMiniMap", opcode.GameServerShowMiniMap, payload)
	return decoded(&r, ShowMiniMap{MapID: r.ReadInt32(), Period: r.ReadInt32()})
}

// ShowCalculator opens a calculator.
type ShowCalculator struct {
	CalculatorID int32
}

// EncodeShowCalculator writes a ShowCalculator payload.
func EncodeShowCalculator(w *wire.Writer, p ShowCalculator) {
	w.WriteUint8(opcode.GameServerShowCalculator)
	w.WriteInt32(p.CalculatorID)
}

// DecodeShowCalculator parses a ShowCalculator payload.
func DecodeShowCalculator(payload []byte) (ShowCalculator, error) {
	r := newReader("ShowCalculator", opcode.GameServerShowCalculator, payload)
	return decoded(&r, ShowCalculator{CalculatorID: r.ReadInt32()})
}

// ShowXMasSeal opens an item's seal window.
type ShowXMasSeal struct {
	ItemID int32
}

// EncodeShowXMasSeal writes a ShowXMasSeal payload.
func EncodeShowXMasSeal(w *wire.Writer, p ShowXMasSeal) {
	w.WriteUint8(opcode.GameServerShowXMasSeal)
	w.WriteInt32(p.ItemID)
}

// DecodeShowXMasSeal parses a ShowXMasSeal payload.
func DecodeShowXMasSeal(payload []byte) (ShowXMasSeal, error) {
	r := newReader("ShowXMasSeal", opcode.GameServerShowXMasSeal, payload)
	return decoded(&r, ShowXMasSeal{ItemID: r.ReadInt32()})
}

// Dice plays a die throw landing at a point.
type Dice struct {
	ObjectID int32
	ItemID   int32
	Number   int32
	At       location.Location
}

// EncodeDice writes a Dice payload.
func EncodeDice(w *wire.Writer, p Dice) {
	w.WriteUint8(opcode.GameServerDice)
	w.WriteInt32(p.ObjectID)
	w.WriteInt32(p.ItemID)
	w.WriteInt32(p.Number)
	writeLocation(w, p.At)
}

// DecodeDice parses a Dice payload.
func DecodeDice(payload []byte) (Dice, error) {
	r := newReader("Dice", opcode.GameServerDice, payload)
	return decoded(&r, Dice{ObjectID: r.ReadInt32(), ItemID: r.ReadInt32(), Number: r.ReadInt32(), At: r.location()})
}
