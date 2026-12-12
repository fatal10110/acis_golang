package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeAccountKicked is the wire opcode for AccountKicked, sent to
// force-disconnect a client already logged in elsewhere or under sanction.
const OpcodeAccountKicked = opcode.LoginServerAccountKicked

// AccountKickedReason is the reason code sent in an AccountKicked packet.
type AccountKickedReason int32

// AccountKicked reasons.
const (
	AccountKickedDataStealer        AccountKickedReason = 0x01
	AccountKickedGenericViolation   AccountKickedReason = 0x08
	AccountKickedSevenDaysSuspended AccountKickedReason = 0x10
	AccountKickedPermanentlyBanned  AccountKickedReason = 0x20
)

const accountKickedSize = 1 + 4

// AccountKicked disconnects an account.
type AccountKicked struct {
	Reason AccountKickedReason
}

// EncodeAccountKicked appends the AccountKicked payload to w.
func EncodeAccountKicked(w *wire.Writer, v AccountKicked) {
	w.WriteUint8(OpcodeAccountKicked)
	w.WriteInt32(int32(v.Reason))
}

// DecodeAccountKicked reads an AccountKicked payload.
func DecodeAccountKicked(payload []byte) (AccountKicked, error) {
	r := newReader("AccountKicked", OpcodeAccountKicked, payload)
	return decoded(&r, AccountKicked{Reason: AccountKickedReason(r.ReadInt32())})
}
