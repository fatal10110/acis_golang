package clientpackets

import (
	"fmt"

	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeProtocolVersion is the wire opcode for SendProtocolVersion, valid
// right after a client connects, before authentication.
const OpcodeProtocolVersion = opcode.GameClientProtocolVersion

const protocolVersionSize = 4

// ProtocolVersion is the client's reported protocol revision.
type ProtocolVersion struct {
	Revision int32
}

// DecodeProtocolVersion parses a raw SendProtocolVersion payload (opcode
// byte included).
func DecodeProtocolVersion(payload []byte) (ProtocolVersion, error) {
	r := newReader(payload)
	if r.Remaining() < protocolVersionSize {
		return ProtocolVersion{}, fmt.Errorf("clientpackets: ProtocolVersion: need %d bytes, got %d: %w", protocolVersionSize, r.Remaining(), wire.ErrShortPacket)
	}
	return ProtocolVersion{Revision: r.ReadInt32()}, nil
}

// EncodeProtocolVersion writes the payload DecodeProtocolVersion parses.
func EncodeProtocolVersion(w *wire.Writer, req ProtocolVersion) {
	w.WriteUint8(OpcodeProtocolVersion)
	w.WriteInt32(req.Revision)
}
