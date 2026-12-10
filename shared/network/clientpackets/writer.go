package clientpackets

import "github.com/fatal10110/acis_golang/shared/wire"

// An Encode function appends one packet's payload, opcode included, to the
// writer it is given: what its Decode function takes. It checks nothing; a
// value its decoder refuses is written as it is.

// writeExtended starts an extended packet: the OpcodeExtended byte and the
// uint16 sub-opcode.
func writeExtended(w *wire.Writer, sub uint16) {
	w.WriteUint8(OpcodeExtended)
	w.WriteUint16(sub)
}

func writeInt32s(w *wire.Writer, values ...int32) {
	for _, v := range values {
		w.WriteInt32(v)
	}
}
