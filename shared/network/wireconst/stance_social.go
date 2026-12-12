package wireconst

// WaitType is the animation mode used by ChangeWaitType.
type WaitType int32

const (
	WaitSitting        WaitType = 0
	WaitStanding       WaitType = 1
	WaitFakeDeathStart WaitType = 2
	WaitFakeDeathStop  WaitType = 3
)

// SocialAction ids the server plays on its own.
const (
	SocialActionDuelBow            = 7
	SocialActionLevelUp            = 15
	SocialActionHero               = 16
	SocialActionCursedWeaponRankUp = 17
)
