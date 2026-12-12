package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// ExRegenMax updates the client's heal-over-time regen gauge.
type ExRegenMax struct {
	Count  int32
	Period int32
	// HPRegen is the value the gauge takes, as the wire carries it.
	HPRegen float64
}

// EncodeExRegenMax writes an ExRegenMax payload.
func EncodeExRegenMax(w *wire.Writer, p ExRegenMax) {
	writeExtended(w, opcode.GameServerExRegenMax)
	w.WriteInt32(1)
	w.WriteInt32(p.Count)
	w.WriteInt32(p.Period)
	w.WriteFloat64(p.HPRegen)
}

// DecodeExRegenMax parses an ExRegenMax payload.
func DecodeExRegenMax(payload []byte) (ExRegenMax, error) {
	r := newExtendedReader("ExRegenMax", opcode.GameServerExRegenMax, payload)
	r.fixed(1)
	return decoded(&r, ExRegenMax{Count: r.ReadInt32(), Period: r.ReadInt32(), HPRegen: r.ReadFloat64()})
}
