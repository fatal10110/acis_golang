package clientpackets

import (
	"fmt"

	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeCharacterRestore is the wire opcode for CharacterRestore, valid once
// a client is authenticated.
const OpcodeCharacterRestore = opcode.GameClientCharacterRestore

const characterRestoreSize = 4

// CharacterRestore asks to clear a scheduled deletion for the character in
// the given character-list slot.
type CharacterRestore struct {
	Slot int32
}

// DecodeCharacterRestore parses a raw CharacterRestore payload (opcode byte
// included).
func DecodeCharacterRestore(payload []byte) (CharacterRestore, error) {
	r := newReader(payload)
	if r.Remaining() < characterRestoreSize {
		return CharacterRestore{}, fmt.Errorf("clientpackets: CharacterRestore: need %d bytes, got %d: %w", characterRestoreSize, r.Remaining(), wire.ErrShortPacket)
	}
	return CharacterRestore{Slot: r.ReadInt32()}, nil
}

// EncodeCharacterRestore writes the payload DecodeCharacterRestore parses.
func EncodeCharacterRestore(w *wire.Writer, req CharacterRestore) {
	w.WriteUint8(OpcodeCharacterRestore)
	w.WriteInt32(req.Slot)
}
