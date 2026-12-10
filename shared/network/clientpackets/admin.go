package clientpackets

import (
	"fmt"

	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

const (
	// OpcodeSendBypassBuildCmd carries an administrator command typed in
	// chat as "//command".
	OpcodeSendBypassBuildCmd = opcode.GameClientSendBypassBuildCmd
	// OpcodeRequestGmList asks for the online game masters (/gmlist).
	OpcodeRequestGmList = opcode.GameClientRequestGmList
)

// SendBypassBuildCmd is an administrator command typed in chat, without its
// "//" and as the client sent it.
type SendBypassBuildCmd struct {
	Command string
}

// DecodeSendBypassBuildCmd parses a raw SendBypassBuildCmd payload (opcode
// byte included).
func DecodeSendBypassBuildCmd(payload []byte) (SendBypassBuildCmd, error) {
	r := newReader(payload)
	req := SendBypassBuildCmd{Command: r.ReadString()}
	if err := r.Err(); err != nil {
		return SendBypassBuildCmd{}, fmt.Errorf("clientpackets: SendBypassBuildCmd: %w", err)
	}
	return req, nil
}

// EncodeSendBypassBuildCmd writes the payload
// DecodeSendBypassBuildCmd parses.
func EncodeSendBypassBuildCmd(w *wire.Writer, req SendBypassBuildCmd) {
	w.WriteUint8(OpcodeSendBypassBuildCmd)
	w.WriteString(req.Command)
}
