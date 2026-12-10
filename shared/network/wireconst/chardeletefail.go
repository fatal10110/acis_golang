package wireconst

// CharDeleteFailReason is a client-facing character-deletion rejection
// reason. The values start at 1, matching the client contract; there is no
// 0 reason.
type CharDeleteFailReason int32

const (
	CharDeleteFailReasonDeletionFailed CharDeleteFailReason = iota + 1
	CharDeleteFailReasonClanMemberMayNotDelete
	CharDeleteFailReasonClanLeaderMayNotDelete
)
