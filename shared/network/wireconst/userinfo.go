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
