package clanhall

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/clan"
	"github.com/fatal10110/acis_golang/internal/gameserver/siege"
)

// HeadquartersInSiege reports whether hq, the headquarters clanID holds,
// stands on the battlefield of a siege in progress it fights for: a castle
// siege of castles the clan attacks, else a clan hall siege, which the
// clan must attack when registered is set. Headquarters outside their own
// running siege are ignored (#5143).
func (hs *Halls) HeadquartersInSiege(castles *siege.Engine, clanID int32, hq clan.Headquarters, registered bool) bool {
	x, y, z := hq.Position()
	if s, ok := castles.ActiveAt(x, y, z); ok {
		return s.Side(clanID) == siege.SideAttacker
	}
	s, ok := hs.ActiveSiegeAt(x, y, z)
	return ok && (!registered || s.Registered(clanID))
}
