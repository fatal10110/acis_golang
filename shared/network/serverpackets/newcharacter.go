package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// The fixed values the wire puts before and after each base stat.
const (
	baseStatHead = 0x46
	baseStatTail = 0x0a
)

// CreationClass is one profession row of the character-creation screen: the
// race of its line, its id and its base stats.
type CreationClass struct {
	Race, ClassID                int32
	STR, DEX, CON, INT, WIT, MEN int32
}

// creationClassSize is the wire size of a row.
const creationClassSize = 80

// NewCharacterSuccess lists the professions the character-creation screen
// offers.
type NewCharacterSuccess struct {
	Classes []CreationClass
}

// EncodeNewCharacterSuccess writes a NewCharacterSuccess payload.
func EncodeNewCharacterSuccess(w *wire.Writer, p NewCharacterSuccess) {
	EncodeNewCharacterSuccessHead(w, len(p.Classes))
	for _, c := range p.Classes {
		EncodeCreationClass(w, c)
	}
}

// EncodeNewCharacterSuccessHead writes what precedes the rows of a
// NewCharacterSuccess payload of the given row count.
func EncodeNewCharacterSuccessHead(w *wire.Writer, rows int) {
	w.WriteUint8(opcode.GameServerNewCharacterSuccess)
	w.WriteInt32(int32(rows))
}

// EncodeCreationClass writes one NewCharacterSuccess row.
func EncodeCreationClass(w *wire.Writer, c CreationClass) {
	w.WriteInt32(c.Race)
	w.WriteInt32(c.ClassID)
	for _, stat := range [...]int32{c.STR, c.DEX, c.CON, c.INT, c.WIT, c.MEN} {
		w.WriteInt32(baseStatHead)
		w.WriteInt32(stat)
		w.WriteInt32(baseStatTail)
	}
}

// DecodeNewCharacterSuccess parses a NewCharacterSuccess payload.
func DecodeNewCharacterSuccess(payload []byte) (NewCharacterSuccess, error) {
	r := newReader("NewCharacterSuccess", opcode.GameServerNewCharacterSuccess, payload)
	stat := func() int32 {
		r.fixed(baseStatHead)
		v := r.ReadInt32()
		r.fixed(baseStatTail)
		return v
	}
	return decoded(&r, NewCharacterSuccess{Classes: rows(&r, creationClassSize, func() CreationClass {
		return CreationClass{
			Race: r.ReadInt32(), ClassID: r.ReadInt32(),
			STR: stat(), DEX: stat(), CON: stat(), INT: stat(), WIT: stat(), MEN: stat(),
		}
	})})
}
