package wireconst

// PvPFlagState is the PvP flag a player shows.
type PvPFlagState uint8

// PvP flag states.
const (
	PvPFlagNone PvPFlagState = iota
	PvPFlagOn
	PvPFlagBlinking
)
