package clientpackets

import (
	"fmt"

	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// Community board request opcodes.
const (
	OpcodeRequestBBSWrite  = opcode.GameClientRequestBBSWrite
	OpcodeRequestShowBoard = opcode.GameClientRequestShowBoard
)

// DecodeRequestShowBoard parses a raw RequestShowBoard payload (opcode byte
// included). Its one int field is read and ignored: the board always opens
// on the configured default page.
func DecodeRequestShowBoard(payload []byte) (struct{}, error) {
	r := newReader(payload)
	r.ReadInt32()
	if err := r.Err(); err != nil {
		return struct{}{}, fmt.Errorf("clientpackets: RequestShowBoard: %w", err)
	}
	return struct{}{}, nil
}

// EncodeRequestShowBoard writes the payload DecodeRequestShowBoard parses.
// The one field, which the decoder drops, is written as zero.
func EncodeRequestShowBoard(w *wire.Writer, _ struct{}) {
	w.WriteUint8(OpcodeRequestShowBoard)
	w.WriteInt32(0)
}

// RequestBBSWrite submits a board form: the page's URL and the five
// arguments its write button names.
type RequestBBSWrite struct {
	URL  string
	Args [5]string
}

// DecodeRequestBBSWrite parses a raw RequestBBSwrite payload (opcode byte
// included).
func DecodeRequestBBSWrite(payload []byte) (RequestBBSWrite, error) {
	r := newReader(payload)
	req := RequestBBSWrite{URL: r.ReadString()}
	for i := range req.Args {
		req.Args[i] = r.ReadString()
	}
	if err := r.Err(); err != nil {
		return RequestBBSWrite{}, fmt.Errorf("clientpackets: RequestBBSwrite: %w", err)
	}
	return req, nil
}

// EncodeRequestBBSWrite writes the payload DecodeRequestBBSWrite parses.
func EncodeRequestBBSWrite(w *wire.Writer, req RequestBBSWrite) {
	w.WriteUint8(OpcodeRequestBBSWrite)
	w.WriteString(req.URL)
	for _, arg := range req.Args {
		w.WriteString(arg)
	}
}
