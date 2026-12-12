package clientpackets

import (
	"fmt"

	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeRequestServerList is the wire opcode for RequestServerList, valid
// once the client has authenticated its login/password.
const OpcodeRequestServerList = opcode.LoginClientRequestServerList

const requestServerListSize = 8

// RequestServerList asks for the game server list, presenting back the
// session key halves the client received in LoginOk.
type RequestServerList struct {
	SessionKey1 int32
	SessionKey2 int32
}

// DecodeRequestServerList parses a raw RequestServerList payload (opcode
// byte included).
func DecodeRequestServerList(payload []byte) (RequestServerList, error) {
	r := newReader(payload)
	if r.Remaining() < requestServerListSize {
		return RequestServerList{}, fmt.Errorf("clientpackets: RequestServerList: need %d bytes, got %d", requestServerListSize, r.Remaining())
	}
	return RequestServerList{
		SessionKey1: r.ReadInt32(),
		SessionKey2: r.ReadInt32(),
	}, nil
}

// EncodeRequestServerList appends a RequestServerList payload to w.
func EncodeRequestServerList(w *wire.Writer, v RequestServerList) {
	w.WriteUint8(OpcodeRequestServerList)
	w.WriteInt32(v.SessionKey1)
	w.WriteInt32(v.SessionKey2)
}
