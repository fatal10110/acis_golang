package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// PledgeCrest is a clan crest image; no Data means there is none.
type PledgeCrest struct {
	CrestID int32
	Data    []byte
}

// EncodePledgeCrest writes a PledgeCrest payload.
func EncodePledgeCrest(w *wire.Writer, p PledgeCrest) {
	w.WriteUint8(opcode.GameServerPledgeCrest)
	w.WriteInt32(p.CrestID)
	w.WriteInt32(int32(len(p.Data)))
	w.WriteBytes(p.Data)
}

// DecodePledgeCrest parses a PledgeCrest payload.
func DecodePledgeCrest(payload []byte) (PledgeCrest, error) {
	r := newReader("PledgeCrest", opcode.GameServerPledgeCrest, payload)
	return decoded(&r, PledgeCrest{CrestID: r.ReadInt32(), Data: r.data()})
}

// AllyCrest is an alliance crest image.
type AllyCrest struct {
	CrestID int32
	Data    []byte
}

// EncodeAllyCrest writes a AllyCrest payload.
func EncodeAllyCrest(w *wire.Writer, p AllyCrest) {
	w.WriteUint8(opcode.GameServerAllyCrest)
	w.WriteInt32(p.CrestID)
	w.WriteInt32(int32(len(p.Data)))
	w.WriteBytes(p.Data)
}

// DecodeAllyCrest parses a AllyCrest payload.
func DecodeAllyCrest(payload []byte) (AllyCrest, error) {
	r := newReader("AllyCrest", opcode.GameServerAllyCrest, payload)
	return decoded(&r, AllyCrest{CrestID: r.ReadInt32(), Data: r.data()})
}

// ExPledgeCrestLarge is a large clan crest image.
type ExPledgeCrestLarge struct {
	CrestID int32
	Data    []byte
}

// EncodeExPledgeCrestLarge writes a ExPledgeCrestLarge payload.
func EncodeExPledgeCrestLarge(w *wire.Writer, p ExPledgeCrestLarge) {
	writeExtended(w, opcode.GameServerExPledgeCrestLarge)
	w.WriteInt32(0)
	w.WriteInt32(p.CrestID)
	w.WriteInt32(int32(len(p.Data)))
	w.WriteBytes(p.Data)
}

// DecodeExPledgeCrestLarge parses a ExPledgeCrestLarge payload.
func DecodeExPledgeCrestLarge(payload []byte) (ExPledgeCrestLarge, error) {
	r := newExtendedReader("ExPledgeCrestLarge", opcode.GameServerExPledgeCrestLarge, payload)
	r.fixed(0)
	return decoded(&r, ExPledgeCrestLarge{CrestID: r.ReadInt32(), Data: r.data()})
}
