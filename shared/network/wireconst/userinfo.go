package wireconst

// TeamBlue is the blue team's wire id, the team byte shown while spawn
// protection holds.
const TeamBlue = 1

// UserInfo's relation bits: a clan leader's, then a siege attacker's and a
// siege defender's.
const (
	UserInfoRelationClanLeader    = 0x40
	UserInfoRelationSiegeAttacker = 0x180
	UserInfoRelationSiegeDefender = 0x80
)

// DuelTeam is the team colour a duelling player shows.
type DuelTeam int32

// Duel teams. The blue team is the one TeamBlue names.
const (
	DuelTeamNone DuelTeam = 0
	DuelTeamBlue DuelTeam = TeamBlue
	DuelTeamRed  DuelTeam = 2
)

// A character's race, as UserInfo, CharInfo and the selection screen number
// it.
const (
	RaceHuman   = 0
	RaceElf     = 1
	RaceDarkElf = 2
	RaceOrc     = 3
	RaceDwarf   = 4
)

// A character's sex.
const (
	SexMale   = 0
	SexFemale = 1
	SexEtc    = 2
)

// What a player's private store is doing: the operate byte.
const (
	OperateNone              = 0
	OperateSell              = 1
	OperateSellManage        = 2
	OperateBuy               = 3
	OperateBuyManage         = 4
	OperateManufacture       = 5
	OperateManufactureManage = 6
	OperatePackageSell       = 8
)
