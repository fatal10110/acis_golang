package clientpackets

import (
	"fmt"

	"github.com/fatal10110/acis_golang/shared/wire"
)

// RequestChangePetName asks the server to assign an active pet's custom
// name.
type RequestChangePetName struct {
	Name string
}

// DecodeRequestChangePetName parses a raw RequestChangePetName payload
// (opcode byte included).
func DecodeRequestChangePetName(payload []byte) (RequestChangePetName, error) {
	r := newReader(payload)
	req := RequestChangePetName{Name: r.ReadString()}
	if err := r.Err(); err != nil {
		return RequestChangePetName{}, fmt.Errorf("clientpackets: RequestChangePetName: %w", err)
	}
	return req, nil
}

// EncodeRequestChangePetName writes the payload
// DecodeRequestChangePetName parses.
func EncodeRequestChangePetName(w *wire.Writer, req RequestChangePetName) {
	w.WriteUint8(OpcodeRequestChangePetName)
	w.WriteString(req.Name)
}
