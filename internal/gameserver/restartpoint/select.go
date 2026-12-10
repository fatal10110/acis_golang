// Package restartpoint decides which restart point a dead player's request
// resolves to and whether the player may use it. Where that point lies is the
// caller's to resolve.
package restartpoint

import "github.com/fatal10110/acis_golang/internal/gameserver/model/admin"

// Type is a restart-point request type, as the death window numbers it. Any
// other value asks for the town restart.
type Type int32

// The restart points a request may name besides the town.
const (
	ClanHall Type = 1
	Castle   Type = 2
	SiegeHQ  Type = 3
	// Fixed restarts the player where it fell.
	Fixed Type = 4
	Jail  Type = 27
)

// Select is the restart type a request for asked resolves as, for a player
// under rights, and whether the player may use it. A jailed player always
// restarts in the jail and a festival participant where it fell, whatever it
// asked for. Only a game master or a festival participant may restart where it
// fell, and only a jailed player in the jail. A clan hall, castle or siege
// headquarters restart further depends on what the player's clan holds, which
// the caller resolves.
func Select(rights admin.AccessLevel, jailed, festivalParticipant bool, asked Type) (Type, bool) {
	t := asked
	switch {
	case jailed:
		t = Jail
	case festivalParticipant:
		t = Fixed
	}
	switch t {
	case Fixed:
		return t, rights.IsGM || festivalParticipant
	case Jail:
		return t, jailed
	}
	return t, true
}
