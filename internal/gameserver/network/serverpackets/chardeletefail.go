package serverpackets

import (
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeCharDeleteFail is the wire opcode for CharDeleteFail, reporting why
// a character deletion request was rejected.
const OpcodeCharDeleteFail = opcode.GameServerCharDeleteFail

// CharDeleteFailReason is a client-facing character-deletion rejection
// reason. The values start at 1, matching the client contract; there is no
// 0 reason.
type CharDeleteFailReason = wireconst.CharDeleteFailReason

const (
	CharDeleteFailReasonDeletionFailed         = wireconst.CharDeleteFailReasonDeletionFailed
	CharDeleteFailReasonClanMemberMayNotDelete = wireconst.CharDeleteFailReasonClanMemberMayNotDelete
	CharDeleteFailReasonClanLeaderMayNotDelete = wireconst.CharDeleteFailReasonClanLeaderMayNotDelete
)

// FrameCharDeleteFail builds the CharDeleteFail packet as an owned frame.
func FrameCharDeleteFail(reason CharDeleteFailReason) wire.Frame {
	w := newWriter()
	layout.EncodeCharDeleteFail(w, layout.CharDeleteFail{Reason: reason})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
