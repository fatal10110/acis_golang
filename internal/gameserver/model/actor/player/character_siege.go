package player

import "github.com/fatal10110/acis_golang/shared/network/wireconst"

// The siege states: what a player's UserInfo and relations show of the
// side its clan fights on in a siege under way.
const (
	SiegeStateNone     = int32(wireconst.SiegeStateNone)
	SiegeStateAttacker = int32(wireconst.SiegeStateAttacker)
	SiegeStateDefender = int32(wireconst.SiegeStateDefender)
)

// SiegeState is the character's siege state.
func (c *Character) SiegeState() int32 { return c.siegeState.Load() }

// SetSiegeState sets the character's siege state. It sends nothing by
// itself: the caller resends the UserInfo and the relations.
func (c *Character) SetSiegeState(s int32) { c.siegeState.Store(s) }
