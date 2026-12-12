package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeLoginOk is the wire opcode for LoginOk, sent after a successful
// login authentication.
const OpcodeLoginOk = opcode.LoginServerLoginOk

const (
	loginOkFixed   = 0x000003ea
	loginOkPadding = 16
	loginOkSize    = 1 + 8*4 + loginOkPadding
)

// LoginOk carries the session key half the client presents back in
// RequestServerList/RequestServerLogin.
type LoginOk struct {
	SessionKey1 int32
	SessionKey2 int32
}

// EncodeLoginOk appends the LoginOk payload to w.
func EncodeLoginOk(w *wire.Writer, v LoginOk) {
	w.WriteUint8(OpcodeLoginOk)
	w.WriteInt32(v.SessionKey1)
	w.WriteInt32(v.SessionKey2)
	w.WriteInt32(0)
	w.WriteInt32(0)
	w.WriteInt32(loginOkFixed)
	w.WriteInt32(0)
	w.WriteInt32(0)
	w.WriteInt32(0)
	w.WriteBytes(make([]byte, loginOkPadding))
}

// DecodeLoginOk reads a LoginOk payload.
func DecodeLoginOk(payload []byte) (LoginOk, error) {
	r := newReader("LoginOk", OpcodeLoginOk, payload)
	p := LoginOk{SessionKey1: r.ReadInt32(), SessionKey2: r.ReadInt32()}
	r.fixed(0)
	r.fixed(0)
	r.fixed(loginOkFixed)
	r.fixed(0)
	r.fixed(0)
	r.fixed(0)
	r.zeros(loginOkPadding)
	return decoded(&r, p)
}
