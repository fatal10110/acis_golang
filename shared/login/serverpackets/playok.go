package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodePlayOk is the wire opcode for PlayOk, sent after a client selects a
// game server it may play on.
const OpcodePlayOk = opcode.LoginServerPlayOk

const playOkSize = 1 + 2*4

// PlayOk carries the session key half the client presents to the chosen game
// server at EnterWorld.
type PlayOk struct {
	SessionKey1 int32
	SessionKey2 int32
}

// EncodePlayOk appends the PlayOk payload to w.
func EncodePlayOk(w *wire.Writer, v PlayOk) {
	w.WriteUint8(OpcodePlayOk)
	w.WriteInt32(v.SessionKey1)
	w.WriteInt32(v.SessionKey2)
}

// DecodePlayOk reads a PlayOk payload.
func DecodePlayOk(payload []byte) (PlayOk, error) {
	r := newReader("PlayOk", OpcodePlayOk, payload)
	return decoded(&r, PlayOk{SessionKey1: r.ReadInt32(), SessionKey2: r.ReadInt32()})
}
