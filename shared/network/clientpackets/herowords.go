package clientpackets

import (
	"fmt"

	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeRequestWriteHeroWords is the extended sub-opcode of
// RequestWriteHeroWords.
const OpcodeRequestWriteHeroWords = opcode.GameClientRequestWriteHeroWords

// RequestWriteHeroWords sets the requester's hero message.
type RequestWriteHeroWords struct {
	Message string
}

// DecodeRequestWriteHeroWords parses a raw RequestWriteHeroWords payload
// (extended opcode included).
func DecodeRequestWriteHeroWords(payload []byte) (RequestWriteHeroWords, error) {
	r, err := newExtendedReader(payload, "RequestWriteHeroWords", OpcodeRequestWriteHeroWords, 2)
	if err != nil {
		return RequestWriteHeroWords{}, err
	}
	req := RequestWriteHeroWords{Message: r.ReadString()}
	if err := r.Err(); err != nil {
		return RequestWriteHeroWords{}, fmt.Errorf("clientpackets: RequestWriteHeroWords: %w", err)
	}
	return req, nil
}

// EncodeRequestWriteHeroWords writes the payload
// DecodeRequestWriteHeroWords parses.
func EncodeRequestWriteHeroWords(w *wire.Writer, req RequestWriteHeroWords) {
	writeExtended(w, OpcodeRequestWriteHeroWords)
	w.WriteString(req.Message)
}
