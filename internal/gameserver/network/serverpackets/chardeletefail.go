package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeCharDeleteFail is the wire opcode for CharDeleteFail, reporting why
// a character deletion request was rejected.
const OpcodeCharDeleteFail = opcode.GameServerCharDeleteFail

// CharDeleteFailReason is a client-facing character-deletion rejection
// reason. The values start at 1, matching the client contract; there is no
// 0 reason.
type CharDeleteFailReason int32

const (
	CharDeleteFailReasonDeletionFailed CharDeleteFailReason = iota + 1
	CharDeleteFailReasonClanMemberMayNotDelete
	CharDeleteFailReasonClanLeaderMayNotDelete
)

// FrameCharDeleteFail builds the CharDeleteFail packet as an owned frame.
func FrameCharDeleteFail(reason CharDeleteFailReason) wire.Frame {
	w := newFrameWriter(OpcodeCharDeleteFail)
	w.WriteInt32(int32(reason))
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
