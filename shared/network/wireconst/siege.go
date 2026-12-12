package wireconst

// The defender list's side codes.
const (
	SiegeDefenderOwner    int32 = 1
	SiegeDefenderPending  int32 = 2
	SiegeDefenderApproved int32 = 3
)

// Siege system message parameter: the castle's name, from its id.
const SystemMessageParamCastleName = 5

// SystemMessageCannotPortVillageInSiege refuses a teleport to a destination
// tied to a castle whose siege is being fought.
const SystemMessageCannotPortVillageInSiege = 707

// SiegeState is the side of a siege a player shows in UserInfo and the
// relations.
type SiegeState int32

// Siege states.
const (
	SiegeStateNone     SiegeState = 0
	SiegeStateAttacker SiegeState = 1
	SiegeStateDefender SiegeState = 2
)
