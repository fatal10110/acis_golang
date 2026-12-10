package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeAuthLoginFail is the wire opcode for AuthLoginFail, sent to refuse
// a client's presented session keys; the connection is closed right after.
const OpcodeAuthLoginFail = opcode.GameServerAuthLoginFail

// LoginFailReason is the reason code sent in an AuthLoginFail packet.
type LoginFailReason int32

// LoginFailSystemErrorTryLater is sent when the login server rejects a
// client's presented session keys as invalid.
const LoginFailSystemErrorTryLater LoginFailReason = 0x01

// FrameAuthLoginFail builds the AuthLoginFail packet as an owned frame.
func FrameAuthLoginFail(reason LoginFailReason) wire.Frame {
	w := newFrameWriter(OpcodeAuthLoginFail)
	writeAuthLoginFail(w, reason)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

func writeAuthLoginFail(w *wire.Writer, reason LoginFailReason) {
	w.WriteInt32(int32(reason))
}
