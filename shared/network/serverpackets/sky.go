package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// EncodeSunRise writes a SunRise payload, which turns the client's sky to
// day.
func EncodeSunRise(w *wire.Writer) {
	w.WriteUint8(opcode.GameServerSunRise)
}

// DecodeSunRise parses a SunRise payload.
func DecodeSunRise(payload []byte) error {
	return decodeBare("SunRise", opcode.GameServerSunRise, payload)
}

// EncodeSunSet writes a SunSet payload, which turns the client's sky to
// night.
func EncodeSunSet(w *wire.Writer) {
	w.WriteUint8(opcode.GameServerSunSet)
}

// DecodeSunSet parses a SunSet payload.
func DecodeSunSet(payload []byte) error {
	return decodeBare("SunSet", opcode.GameServerSunSet, payload)
}

// ExRedSky tints the client's sky red for Duration seconds.
type ExRedSky struct {
	Duration int32
}

// EncodeExRedSky writes an ExRedSky payload.
func EncodeExRedSky(w *wire.Writer, p ExRedSky) {
	writeExtended(w, opcode.GameServerExRedSky)
	w.WriteInt32(p.Duration)
}

// DecodeExRedSky parses an ExRedSky payload.
func DecodeExRedSky(payload []byte) (ExRedSky, error) {
	r := newExtendedReader("ExRedSky", opcode.GameServerExRedSky, payload)
	return decoded(&r, ExRedSky{Duration: r.ReadInt32()})
}
