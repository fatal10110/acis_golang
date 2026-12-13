package serverpackets

import (
	"time"

	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeConfirmDlg is the wire opcode for ConfirmDlg.
const OpcodeConfirmDlg = opcode.GameServerConfirmDlg

// ConfirmDlgSummonFriendRequest is system message
// S1_WISHES_TO_SUMMON_YOU_FROM_S2_DO_YOU_ACCEPT, the messageId skill
// 1403's summon-confirm dialog carries and the id DlgAnswer's response
// echoes back.
const ConfirmDlgSummonFriendRequest = wireconst.ConfirmDlgSummonFriendRequest

// ConfirmDlgResurrectionRequest is system message RESSURECTION_REQUEST_BY_S1,
// the resurrection offer's messageId.
const ConfirmDlgResurrectionRequest = wireconst.ConfirmDlgResurrectionRequest

// ConfirmDlgRestoreRequest is system message DO_YOU_WANT_TO_BE_RESTORED,
// whose answer is handled as a resurrection offer's.
const ConfirmDlgRestoreRequest = wireconst.ConfirmDlgRestoreRequest

// ConfirmDlgEngageRequest is the wedding manager's marriage request
// dialog, a message id the client shows its one text parameter for.
const ConfirmDlgEngageRequest = wireconst.ConfirmDlgEngageRequest

// ConfirmDlgOpenGate and ConfirmDlgCloseGate are system messages
// WOULD_YOU_LIKE_TO_OPEN_THE_GATE and WOULD_YOU_LIKE_TO_CLOSE_THE_GATE, the
// questions a clan hall door asks its owners.
const (
	ConfirmDlgOpenGate  = wireconst.ConfirmDlgOpenGate
	ConfirmDlgCloseGate = wireconst.ConfirmDlgCloseGate
)

const (
	confirmDlgTypeText     = wireconst.SystemMessageParamText
	confirmDlgTypeZoneName = wireconst.SystemMessageParamZoneName
)

// FrameConfirmDlgSummonFriendRequest builds skill 1403's summon-confirm
// dialog: messageId, the caster's name (TYPE_TEXT), the caster's position
// (TYPE_ZONE_NAME), the client-UI countdown, and the caster's object id for
// DlgAnswer's requesterId echo.
func FrameConfirmDlgSummonFriendRequest(casterName string, casterID int32, x, y, z int32, timeout time.Duration) wire.Frame {
	return frameConfirmDlg(layout.ConfirmDlg{
		ID: ConfirmDlgSummonFriendRequest,
		Params: []layout.SystemMessageParam{
			{Type: confirmDlgTypeText, Text: casterName},
			{Type: confirmDlgTypeZoneName, X: x, Y: y, Z: z},
		},
		Time:        int32(timeout / time.Millisecond),
		RequesterID: casterID,
	})
}

// FrameConfirmDlgResurrectionRequest builds the resurrection offer: the
// message id and the reviver's name as its single TYPE_TEXT parameter, with
// no countdown or requester id.
func FrameConfirmDlgResurrectionRequest(reviverName string) wire.Frame {
	return frameConfirmDlg(layout.ConfirmDlg{
		ID:     ConfirmDlgResurrectionRequest,
		Params: []layout.SystemMessageParam{{Type: confirmDlgTypeText, Text: reviverName}},
	})
}

// FrameConfirmDlgEngageRequest builds the marriage request dialog: the
// message id and text as its single TYPE_TEXT parameter, with no countdown
// or requester id.
func FrameConfirmDlgEngageRequest(text string) wire.Frame {
	return frameConfirmDlg(layout.ConfirmDlg{
		ID:     ConfirmDlgEngageRequest,
		Params: []layout.SystemMessageParam{{Type: confirmDlgTypeText, Text: text}},
	})
}

// FrameConfirmDlgGate builds a clan hall door's question, whether to open
// it (open set) or close it: the message id with no parameter, countdown or
// requester id.
func FrameConfirmDlgGate(open bool) wire.Frame {
	id := ConfirmDlgCloseGate
	if open {
		id = ConfirmDlgOpenGate
	}
	return frameConfirmDlg(layout.ConfirmDlg{ID: id})
}

func frameConfirmDlg(p layout.ConfirmDlg) wire.Frame {
	w := newWriter()
	layout.EncodeConfirmDlg(w, p)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
