package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeLoginFail is the wire opcode for LoginFail, sent when login
// authentication is rejected.
const OpcodeLoginFail = opcode.LoginServerLoginFail

// LoginFailReason is the reason code sent in a LoginFail packet.
type LoginFailReason int32

// LoginFail reasons, in the order the client's string table expects.
const (
	LoginFailSystemError       LoginFailReason = 0x01
	LoginFailPasswordWrong     LoginFailReason = 0x02
	LoginFailUserOrPassWrong   LoginFailReason = 0x03
	LoginFailAccessFailed      LoginFailReason = 0x04
	LoginFailAccountInUse      LoginFailReason = 0x07
	LoginFailServerOverloaded  LoginFailReason = 0x0f
	LoginFailServerMaintenance LoginFailReason = 0x10
	LoginFailTempPassExpired   LoginFailReason = 0x11
	LoginFailDualBox           LoginFailReason = 0x23
)

const loginFailSize = 1 + 4

// LoginFail rejects a login.
type LoginFail struct {
	Reason LoginFailReason
}

// EncodeLoginFail appends the LoginFail payload to w.
func EncodeLoginFail(w *wire.Writer, v LoginFail) {
	w.WriteUint8(OpcodeLoginFail)
	w.WriteInt32(int32(v.Reason))
}

// DecodeLoginFail reads a LoginFail payload.
func DecodeLoginFail(payload []byte) (LoginFail, error) {
	r := newReader("LoginFail", OpcodeLoginFail, payload)
	return decoded(&r, LoginFail{Reason: LoginFailReason(r.ReadInt32())})
}
