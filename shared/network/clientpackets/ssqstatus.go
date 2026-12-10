package clientpackets

import (
	"fmt"

	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeRequestSSQStatus asks for one page of the Record of Seven Signs.
const OpcodeRequestSSQStatus = opcode.GameClientRequestSSQStatus

// RequestSSQStatus is the Record of Seven Signs page the client asks for.
type RequestSSQStatus struct {
	Page byte
}

// DecodeRequestSSQStatus parses a raw RequestSSQStatus payload (opcode byte
// included).
func DecodeRequestSSQStatus(payload []byte) (RequestSSQStatus, error) {
	r := newReader(payload)
	req := RequestSSQStatus{Page: r.ReadUint8()}
	if err := r.Err(); err != nil {
		return RequestSSQStatus{}, fmt.Errorf("clientpackets: RequestSSQStatus: %w", err)
	}
	return req, nil
}

// EncodeRequestSSQStatus writes the payload DecodeRequestSSQStatus parses.
func EncodeRequestSSQStatus(w *wire.Writer, req RequestSSQStatus) {
	w.WriteUint8(OpcodeRequestSSQStatus)
	w.WriteUint8(req.Page)
}
