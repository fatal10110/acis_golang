package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeCharCreateFail is the wire opcode for CharCreateFail, reporting why
// a character creation attempt was rejected.
const OpcodeCharCreateFail = opcode.GameServerCharCreateFail

// CharCreateFailReason is a client-facing character-creation rejection
// reason.
type CharCreateFailReason = wireconst.CharCreateFailReason

const (
	CharCreateFailReasonCreationFailed      = wireconst.CharCreateFailReasonCreationFailed
	CharCreateFailReasonTooManyCharacters   = wireconst.CharCreateFailReasonTooManyCharacters
	CharCreateFailReasonNameAlreadyExists   = wireconst.CharCreateFailReasonNameAlreadyExists
	CharCreateFailReason16EngChars          = wireconst.CharCreateFailReason16EngChars
	CharCreateFailReasonIncorrectName       = wireconst.CharCreateFailReasonIncorrectName
	CharCreateFailReasonCreateNotAllowed    = wireconst.CharCreateFailReasonCreateNotAllowed
	CharCreateFailReasonChooseAnotherServer = wireconst.CharCreateFailReasonChooseAnotherServer
)

// FrameCharCreateFail builds the CharCreateFail packet as an owned frame.
func FrameCharCreateFail(reason CharCreateFailReason) wire.Frame {
	w := newFrameWriter(OpcodeCharCreateFail)
	w.WriteInt32(int32(reason))
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
