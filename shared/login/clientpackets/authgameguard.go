package clientpackets

import (
	"fmt"

	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeAuthGameGuard is the wire opcode for AuthGameGuard, sent by the
// client immediately after connecting.
const OpcodeAuthGameGuard = opcode.LoginClientAuthGameGuard

const authGameGuardSize = 20

// AuthGameGuard answers the (no-op) GameGuard challenge with the session id
// the server assigned at connect.
type AuthGameGuard struct {
	SessionID int32
	Data1     int32
	Data2     int32
	Data3     int32
	Data4     int32
}

// DecodeAuthGameGuard parses a raw AuthGameGuard payload (opcode byte
// included).
func DecodeAuthGameGuard(payload []byte) (AuthGameGuard, error) {
	r := newReader(payload)
	if r.Remaining() < authGameGuardSize {
		return AuthGameGuard{}, fmt.Errorf("clientpackets: AuthGameGuard: need %d bytes, got %d", authGameGuardSize, r.Remaining())
	}
	return AuthGameGuard{
		SessionID: r.ReadInt32(),
		Data1:     r.ReadInt32(),
		Data2:     r.ReadInt32(),
		Data3:     r.ReadInt32(),
		Data4:     r.ReadInt32(),
	}, nil
}

// EncodeAuthGameGuard appends an AuthGameGuard payload to w.
func EncodeAuthGameGuard(w *wire.Writer, v AuthGameGuard) {
	w.WriteUint8(OpcodeAuthGameGuard)
	w.WriteInt32(v.SessionID)
	w.WriteInt32(v.Data1)
	w.WriteInt32(v.Data2)
	w.WriteInt32(v.Data3)
	w.WriteInt32(v.Data4)
}
