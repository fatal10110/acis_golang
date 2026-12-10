package clientpackets

import (
	"fmt"

	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeRequestGiveNickName is the wire opcode for RequestGiveNickName.
const OpcodeRequestGiveNickName = opcode.GameClientRequestGiveNickName

// RequestGiveNickName gives the player named Name the title Title: a noble
// may title itself, a clan member with the title privilege any member of
// its clan.
type RequestGiveNickName struct {
	Name  string
	Title string
}

// DecodeRequestGiveNickName parses a raw RequestGiveNickName payload
// (opcode byte included).
func DecodeRequestGiveNickName(payload []byte) (RequestGiveNickName, error) {
	r := newReader(payload)
	req := RequestGiveNickName{Name: r.ReadString(), Title: r.ReadString()}
	if err := r.Err(); err != nil {
		return RequestGiveNickName{}, fmt.Errorf("clientpackets: RequestGiveNickName: %w", err)
	}
	return req, nil
}

// EncodeRequestGiveNickName writes the payload
// DecodeRequestGiveNickName parses.
func EncodeRequestGiveNickName(w *wire.Writer, req RequestGiveNickName) {
	w.WriteUint8(OpcodeRequestGiveNickName)
	w.WriteString(req.Name)
	w.WriteString(req.Title)
}
