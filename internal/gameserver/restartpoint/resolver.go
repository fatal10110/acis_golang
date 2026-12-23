package restartpoint

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/clan"
	"github.com/fatal10110/acis_golang/internal/gameserver/clanhall"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/admin"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/residence"
	castledata "github.com/fatal10110/acis_golang/internal/gameserver/model/residence/castle"
	hallmodel "github.com/fatal10110/acis_golang/internal/gameserver/model/residence/clanhall"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/restart"
	"github.com/fatal10110/acis_golang/internal/gameserver/sevensigns"
	"github.com/fatal10110/acis_golang/internal/gameserver/siege"
	"github.com/fatal10110/acis_golang/shared/commons/rnd"
	"github.com/fatal10110/acis_golang/shared/model/location"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
)

// JailPoint is where a jailed player is held.
var JailPoint = location.Location{X: -114356, Y: -249645, Z: -2984}

// Outcome is how a restart resolved.
type Outcome uint8

const (
	// Resolved names a destination to revive the player at.
	Resolved Outcome = iota
	// Refused is a restart the player may not use: nothing happens and the
	// player stays dead.
	Refused
	// NoPoint is the town fallback finding no restart point at all.
	NoPoint
)

// Resolver finds the point a restart, a recall or a teleport to town sends a
// player to. It only reads: each lookup sees the player and the world as they
// stand, so the caller runs it on the player's queue. Every field but Clans may
// be nil, for a world without that part.
type Resolver struct {
	Clans         *clan.Service
	Restarts      *restart.Table
	HallData      *hallmodel.Table
	HallFunctions *clanhall.Functions
	Halls         *clanhall.Halls
	CastleData    *castledata.Table
	Sieges        *siege.Engine
	SevenSigns    *sevensigns.State
}

// Resolve returns where a restart of kind sends the dead c.
//
// The castle restart during a siege at c's position follows its clan's side:
// an owner or defender restarts at a castle, an attacker in town, and any
// other clan may not use it. Without a siege it needs the clan to own a castle.
// The siege headquarters restart lands at the clan's headquarters
// (headquarters), else in town.
//
// kind is a type Select already granted c. Only a restart forces the jail;
// every other teleport to town (Town) still sends a jailed player to the
// nearest town.
func (r Resolver) Resolve(c *player.Character, kind Type) (location.Location, Outcome) {
	switch kind {
	case ClanHall:
		hallID := c.ClanHallID()
		if hallID == 0 {
			return location.Location{}, Refused
		}
		if at, ok := r.hallOwnerSpawn(hallID); ok {
			return at, Resolved
		}
	case Castle:
		if s, ok := r.siegeAt(c); ok {
			switch s.Side(c.ClanID()) {
			case siege.SideOwner, siege.SideDefender:
			case siege.SideAttacker:
				return r.resolveTown(c)
			default:
				return location.Location{}, Refused
			}
		} else if c.ClanCastleID() == 0 {
			return location.Location{}, Refused
		}
		if castleID := r.ownCastle(c); castleID != 0 {
			if at, ok := r.castleOwnerSpawn(castleID); ok {
				return at, Resolved
			}
		}
	case SiegeHQ:
		if at, ok := r.headquarters(c); ok {
			return at, Resolved
		}
	case Fixed:
		return c.CurrentLocation(), Resolved
	case Jail:
		return JailPoint, Resolved
	}
	return r.resolveTown(c)
}

// resolveTown is Town as a restart outcome.
func (r Resolver) resolveTown(c *player.Character) (location.Location, Outcome) {
	at, ok := r.Town(c)
	if !ok {
		return location.Location{}, NoPoint
	}
	return at, Resolved
}

// Town returns where a restart, recall or other teleport to town sends c,
// jailed or not, past the residence branches: during a siege in progress at c's
// position, while Dawn holds the Seal of Strife in seal validation, a random
// spawn of the besieged castle, a CHAOTIC one for a player with karma and an
// OTHER one otherwise; else the restart point the hall siege whose battlefield
// is on at c's position keeps for c's clan; else c's nearest town restart
// point. A castle listing no such spawn falls through to the hall siege's
// point. It reports false when no restart point is loaded.
func (r Resolver) Town(c *player.Character) (location.Location, bool) {
	if s, ok := r.siegeAt(c); ok && r.dawnHoldsStrife() {
		kind := residence.SpawnOther
		if c.Karma() > 0 {
			kind = residence.SpawnChaotic
		}
		if castle, ok := r.CastleData.Get(s.Castle().ID); ok {
			if at, ok := randomSpawn(castle.Spawns, kind); ok {
				return at, true
			}
		}
	}
	pos := c.CurrentLocation()
	if at, ok := r.Halls.ClanRestartPointAt(pos.X, pos.Y, pos.Z, c.ClanID()); ok {
		return at, true
	}
	if r.Restarts == nil {
		return location.Location{}, false
	}
	return r.Restarts.NearestLocation(c.CurrentLocation(), c.ActiveClassRace(), c.Race, c.Karma())
}

// Recall returns where a recall skill sends c: a castle recall to a random
// OWNER spawn of the castle c's clan owns, or of the castle besieged at c's
// position when its clan owns or defends it; a clan hall recall to one of the
// hall c's clan owns; any other recall, or one finding no such residence, to
// town (Town). It reports false for a residence with no OWNER spawn.
func (r Resolver) Recall(c *player.Character, dest modelskill.RecallType) (location.Location, bool) {
	switch dest {
	case modelskill.RecallCastle:
		if castleID := r.ownCastle(c); castleID != 0 {
			return r.castleOwnerSpawn(castleID)
		}
	case modelskill.RecallClanHall:
		if hallID := c.ClanHallID(); hallID != 0 {
			return r.hallOwnerSpawn(hallID)
		}
	}
	return r.Town(c)
}

// AwaitsRespawn reports whether c's restart waits out the siege attacker
// respawn delay: its clan attacks the siege in progress at its position.
func (r Resolver) AwaitsRespawn(c *player.Character) bool {
	clanID := c.ClanID()
	if clanID == 0 {
		return false
	}
	at := c.CurrentLocation()
	return r.Sieges.AttackerAt(clanID, at.X, at.Y, at.Z)
}

// RestoredExp is the percentage of the experience its last death took that a
// restart of kind gives back to c: the level of the restore-exp function its
// clan's hall rents, for a clan hall restart only, 0 for none.
func (r Resolver) RestoredExp(c *player.Character, kind Type) int {
	if kind != ClanHall {
		return 0
	}
	hallID := c.ClanHallID()
	if hallID == 0 {
		return 0
	}
	return r.HallFunctions.Level(hallID, hallmodel.FuncRestoreExp)
}

// Choices are the restarts a death window offers besides the town.
type Choices struct{ ClanHall, Castle, SiegeHQ, Fixed bool }

// Offered returns the restart choices the death window of c, under rights,
// offers: the clan hall and castle restarts while c's clan owns one, the castle
// restart also while it owns or defends the siege in progress at c's position,
// the siege headquarters restart while its clan holds a headquarters and
// attacks the siege fought there (offersHeadquarters), and the fixed restart
// for an access level allowed it.
func (r Resolver) Offered(c *player.Character, rights admin.AccessLevel) Choices {
	return Choices{
		ClanHall: c.ClanHallID() != 0,
		Castle:   r.ownCastle(c) != 0,
		SiegeHQ:  r.offersHeadquarters(c),
		Fixed:    rights.AllowFixedRes,
	}
}

// offersHeadquarters reports whether the death window of c offers the siege
// headquarters restart: its clan holds a headquarters and attacks the castle
// siege in progress at c's position or, with none there, the clan hall siege
// fought there. A headquarters standing on no siege in progress is ignored.
func (r Resolver) offersHeadquarters(c *player.Character) bool {
	if _, ok := r.clanHeadquarters(c); !ok {
		return false
	}
	clanID := c.ClanID()
	if s, ok := r.siegeAt(c); ok {
		return s.Side(clanID) == siege.SideAttacker
	}
	at := c.CurrentLocation()
	if hs, ok := r.Halls.ActiveSiegeAt(at.X, at.Y, at.Z); ok {
		return hs.Registered(clanID)
	}
	return false
}

// headquarters is where a siege headquarters restart of c lands: the
// headquarters of its clan when the clan attacks the castle siege in progress
// at c's position, else when a clan hall siege is fought there, whichever side
// the clan is on. A headquarters standing on no siege in progress is ignored.
// False sends the restart to town.
func (r Resolver) headquarters(c *player.Character) (location.Location, bool) {
	hq, ok := r.clanHeadquarters(c)
	if !ok {
		return location.Location{}, false
	}
	at := c.CurrentLocation()
	if s, ok := r.siegeAt(c); ok && s.Side(c.ClanID()) == siege.SideAttacker {
		return headquartersLocation(hq), true
	}
	if _, ok := r.Halls.ActiveSiegeAt(at.X, at.Y, at.Z); ok {
		return headquartersLocation(hq), true
	}
	return location.Location{}, false
}

// clanHeadquarters returns the siege headquarters c's clan holds on the
// battlefield of a siege in progress it fights for
// (clanhall.Halls.HeadquartersInSiege).
func (r Resolver) clanHeadquarters(c *player.Character) (clan.Headquarters, bool) {
	if c.ClanID() == 0 {
		return nil, false
	}
	cl, ok := r.Clans.ClanOf(c)
	if !ok {
		return nil, false
	}
	hq, ok := cl.Headquarters()
	if !ok || !r.Halls.HeadquartersInSiege(r.Sieges, c.ClanID(), hq, false) {
		return nil, false
	}
	return hq, true
}

// headquartersLocation is where headquarters hq stands.
func headquartersLocation(hq clan.Headquarters) location.Location {
	x, y, z := hq.Position()
	return location.Location{X: x, Y: y, Z: z}
}

// siegeAt returns the siege in progress at c's position.
func (r Resolver) siegeAt(c *player.Character) (*siege.Siege, bool) {
	at := c.CurrentLocation()
	return r.Sieges.ActiveAt(at.X, at.Y, at.Z)
}

// dawnHoldsStrife reports whether the Seven Signs are in seal validation with
// Dawn holding the Seal of Strife.
func (r Resolver) dawnHoldsStrife() bool {
	return r.SevenSigns != nil && r.SevenSigns.CurrentPeriod() == sevensigns.SealValidation &&
		r.SevenSigns.SealOwners()[sevensigns.Strife-sevensigns.Avarice] == sevensigns.Dawn
}

// ownCastle is the castle whose OWNER spawns a castle restart or recall of c
// lands at: its clan's own castle, else the castle besieged at c's position
// when its clan owns or defends it; 0 for none.
func (r Resolver) ownCastle(c *player.Character) int32 {
	if id := c.ClanCastleID(); id != 0 {
		return id
	}
	clanID := c.ClanID()
	if clanID == 0 {
		return 0
	}
	if s, ok := r.siegeAt(c); ok && s.CheckSides(clanID, siege.SideDefender, siege.SideOwner) {
		return int32(s.Castle().ID)
	}
	return 0
}

// hallOwnerSpawn is a random OWNER spawn of clan hall hallID, false when the
// hall data does not know the hall or lists none.
func (r Resolver) hallOwnerSpawn(hallID int32) (location.Location, bool) {
	hall, ok := r.HallData.Get(int(hallID))
	if !ok {
		return location.Location{}, false
	}
	return randomSpawn(hall.Spawns, residence.SpawnOwner)
}

// castleOwnerSpawn is a random OWNER spawn of castle castleID, false when the
// castle data does not know the castle or lists none.
func (r Resolver) castleOwnerSpawn(castleID int32) (location.Location, bool) {
	castle, ok := r.CastleData.Get(int(castleID))
	if !ok {
		return location.Location{}, false
	}
	return randomSpawn(castle.Spawns, residence.SpawnOwner)
}

// randomSpawn picks one of a residence's spawns of kind at random.
func randomSpawn(spawns map[residence.SpawnType][]location.Location, kind residence.SpawnType) (location.Location, bool) {
	list := spawns[kind]
	if len(list) == 0 {
		return location.Location{}, false
	}
	return list[rnd.Get(len(list))], true
}
