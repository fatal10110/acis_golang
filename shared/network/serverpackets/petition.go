package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// EncodePetitionVote writes a PetitionVote payload, which opens the
// petitioner's feedback window.
func EncodePetitionVote(w *wire.Writer) {
	w.WriteUint8(opcode.GameServerPetitionVote)
}

// DecodePetitionVote parses a PetitionVote payload.
func DecodePetitionVote(payload []byte) error {
	return decodeBare("PetitionVote", opcode.GameServerPetitionVote, payload)
}
