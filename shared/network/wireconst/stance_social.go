package wireconst

// WaitType is the animation mode used by ChangeWaitType.
type WaitType int32

const (
	WaitSitting        WaitType = 0
	WaitStanding       WaitType = 1
	WaitFakeDeathStart WaitType = 2
	WaitFakeDeathStop  WaitType = 3
)
