package clientpackets

import (
	"fmt"

	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeRequestCharacterCreate is the wire opcode for RequestCharacterCreate,
// valid once a client is authenticated.
const OpcodeRequestCharacterCreate = opcode.GameClientRequestCharacterCreate

// RequestCharacterCreate carries a new character's profession choice and
// appearance. Every field is exactly what the client sent, unvalidated:
// checking it against actual bounds and building a character from it is the
// roster's job, not this decoder's.
type RequestCharacterCreate struct {
	Name string
	Race int32
	// Sex is the low byte of the client's 32-bit field, sign included: the
	// value is truncated on read, so 0x100 reads as 0 and 0xff as -1.
	Sex                        int8
	ClassID                    int32
	HairStyle, HairColor, Face byte
}

// DecodeRequestCharacterCreate parses a raw RequestCharacterCreate payload
// (opcode byte included). Six stat fields the client sends between the
// profession choice and the appearance fields are read and discarded: this
// server derives a new character's stats from its profession template, not
// from client-supplied numbers.
func DecodeRequestCharacterCreate(payload []byte) (RequestCharacterCreate, error) {
	r := newReader(payload)

	req := RequestCharacterCreate{
		Name:    r.ReadString(),
		Race:    r.ReadInt32(),
		Sex:     int8(r.ReadInt32()),
		ClassID: r.ReadInt32(),
	}
	for i := 0; i < 6; i++ {
		r.ReadInt32()
	}
	req.HairStyle = byte(r.ReadInt32())
	req.HairColor = byte(r.ReadInt32())
	req.Face = byte(r.ReadInt32())

	if err := r.Err(); err != nil {
		return RequestCharacterCreate{}, fmt.Errorf("clientpackets: RequestCharacterCreate: %w", err)
	}
	return req, nil
}

// EncodeRequestCharacterCreate writes the payload
// DecodeRequestCharacterCreate parses.
// The six stat fields, which the decoder drops, are written as zero.
func EncodeRequestCharacterCreate(w *wire.Writer, req RequestCharacterCreate) {
	w.WriteUint8(OpcodeRequestCharacterCreate)
	w.WriteString(req.Name)
	writeInt32s(w, req.Race, int32(req.Sex), req.ClassID)
	writeInt32s(w, 0, 0, 0, 0, 0, 0) // stats
	writeInt32s(w, int32(req.HairStyle), int32(req.HairColor), int32(req.Face))
}
