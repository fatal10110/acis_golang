package serverpackets

import "github.com/fatal10110/acis_golang/shared/opcode"

// OpcodePlayOk is the wire opcode for PlayOk, sent after a client selects a
// game server it may play on.
const OpcodePlayOk = opcode.LoginServerPlayOk

// EncodePlayOk builds the PlayOk packet, carrying the session key half the
// client presents to the chosen game server at EnterWorld.
func EncodePlayOk(sessionKey1, sessionKey2 int32) []byte {
	w := newWriter(OpcodePlayOk)
	w.WriteInt32(sessionKey1)
	w.WriteInt32(sessionKey2)
	return w.Bytes()
}
