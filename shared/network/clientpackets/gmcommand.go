package clientpackets

import (
	"fmt"

	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeRequestGMCommand asks for a game master's view of a character, sent
// from the character window (Alt+G).
const OpcodeRequestGMCommand = opcode.GameClientRequestGMCommand

// RequestGMCommand names the player, or for a warehouse view also the clan,
// to show, and the view to show of it.
type RequestGMCommand struct {
	TargetName string
	Command    int32
}

// DecodeRequestGMCommand parses a raw RequestGMCommand payload (opcode byte
// included).
func DecodeRequestGMCommand(payload []byte) (RequestGMCommand, error) {
	r := newReader(payload)
	req := RequestGMCommand{TargetName: r.ReadString(), Command: r.ReadInt32()}
	if err := r.Err(); err != nil {
		return RequestGMCommand{}, fmt.Errorf("clientpackets: RequestGMCommand: %w", err)
	}
	return req, nil
}

// EncodeRequestGMCommand writes the payload DecodeRequestGMCommand parses.
func EncodeRequestGMCommand(w *wire.Writer, req RequestGMCommand) {
	w.WriteUint8(OpcodeRequestGMCommand)
	w.WriteString(req.TargetName)
	w.WriteInt32(req.Command)
}
