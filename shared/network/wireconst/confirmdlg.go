package wireconst

// ConfirmDlgSummonFriendRequest is system message
// S1_WISHES_TO_SUMMON_YOU_FROM_S2_DO_YOU_ACCEPT, the messageId skill
// 1403's summon-confirm dialog carries and the id DlgAnswer's response
// echoes back.
const ConfirmDlgSummonFriendRequest int32 = 1842

// ConfirmDlgResurrectionRequest is system message RESSURECTION_REQUEST_BY_S1,
// the resurrection offer's messageId.
const ConfirmDlgResurrectionRequest int32 = 1510

// ConfirmDlgRestoreRequest is system message DO_YOU_WANT_TO_BE_RESTORED,
// whose answer is handled as a resurrection offer's.
const ConfirmDlgRestoreRequest int32 = 332

// ConfirmDlgEngageRequest is the wedding manager's marriage request
// dialog, a message id the client shows its one text parameter for.
const ConfirmDlgEngageRequest int32 = 1983

// ConfirmDlgOpenGate and ConfirmDlgCloseGate are system messages
// WOULD_YOU_LIKE_TO_OPEN_THE_GATE and WOULD_YOU_LIKE_TO_CLOSE_THE_GATE, the
// questions a clan hall door asks its owners.
const (
	ConfirmDlgOpenGate  int32 = 1140
	ConfirmDlgCloseGate int32 = 1141
)
