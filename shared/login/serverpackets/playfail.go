package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodePlayFail is the wire opcode for PlayFail, sent when a client may not
// play on the chosen game server.
const OpcodePlayFail = opcode.LoginServerPlayFail

// PlayFailReason is the reason code sent in a PlayFail packet.
type PlayFailReason byte

// PlayFail reasons. Reason3 and Reason4 carry no more specific meaning in
// the source than their numeric code.
const (
	PlayFailSystemError     PlayFailReason = 0x01
	PlayFailUserOrPassWrong PlayFailReason = 0x02
	PlayFailReason3         PlayFailReason = 0x03
	PlayFailReason4         PlayFailReason = 0x04
	PlayFailTooManyPlayers  PlayFailReason = 0x0f
)

const playFailSize = 1 + 1

// PlayFail rejects a server choice.
type PlayFail struct {
	Reason PlayFailReason
}

// EncodePlayFail appends the PlayFail payload to w.
func EncodePlayFail(w *wire.Writer, v PlayFail) {
	w.WriteUint8(OpcodePlayFail)
	w.WriteUint8(byte(v.Reason))
}

// DecodePlayFail reads a PlayFail payload.
func DecodePlayFail(payload []byte) (PlayFail, error) {
	r := newReader("PlayFail", OpcodePlayFail, payload)
	return decoded(&r, PlayFail{Reason: PlayFailReason(r.ReadUint8())})
}
