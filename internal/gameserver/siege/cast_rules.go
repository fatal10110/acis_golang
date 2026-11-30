package siege

import "github.com/fatal10110/acis_golang/internal/gameserver/model/location"

// CastRefusal is why a siege rule refuses a player's cast of a siege skill.
type CastRefusal uint8

const (
	// CastAllowed refuses nothing.
	CastAllowed CastRefusal = iota
	// CastCannotBeUsed: the skill cannot be used here, by this player or
	// now (S1_CANNOT_BE_USED, naming the skill).
	CastCannotBeUsed
	// CastInvalidTarget: the target is not one the skill acts on.
	CastInvalidTarget
	// CastTooFar: the player stands too far from its target.
	CastTooFar
)

// EngraveRange is how close, in 3D, a player must stand to the artifact it
// engraves.
const EngraveRange = 200

// EngraveSite is what the castle check of a take-castle cast reads of the
// player casting it and its target.
type EngraveSite struct {
	X, Y, Z int
	ClanID  int32
	// Artifact reports the target is a holy artifact; ArtifactNpcID is its
	// template and ArtifactX/Y/Z where it stands.
	Artifact                        bool
	ArtifactNpcID                   int
	ArtifactX, ArtifactY, ArtifactZ int
	// OnArtifactGround reports the player stands where artifacts are
	// engraved.
	OnArtifactGround bool
}

// CheckEngrave runs the castle check of a take-castle cast and returns the
// siege of the castle the cast would take: the castle whose battlefield the
// player stands on. In this order it refuses CastCannotBeUsed when the
// player stands on no castle's battlefield, CastInvalidTarget when the
// target is not one of that castle's holy artifacts, CastCannotBeUsed when
// the siege is not being fought, CastTooFar when the player stands
// EngraveRange or farther from the artifact, and CastCannotBeUsed when it
// is off artifact ground or its clan does not attack.
func (e *Engine) CheckEngrave(site EngraveSite) (*Siege, CastRefusal) {
	s, ok := e.At(site.X, site.Y, site.Z)
	switch {
	case !ok:
		return nil, CastCannotBeUsed
	case !site.Artifact || !s.Castle().ArtifactNPC(site.ArtifactNpcID):
		return nil, CastInvalidTarget
	case !s.InProgress():
		return nil, CastCannotBeUsed
	case !location.In3DRadius(site.X, site.Y, site.Z, site.ArtifactX, site.ArtifactY, site.ArtifactZ, EngraveRange):
		return nil, CastTooFar
	case !site.OnArtifactGround, !s.CheckSides(site.ClanID, SideAttacker):
		return nil, CastCannotBeUsed
	}
	return s, CastAllowed
}

// AssaultSite is what the siege check of a strider siege assault reads of
// the player casting it.
type AssaultSite struct {
	X, Y, Z int
	ClanID  int32
	// Riding reports the player rides a strider; Door that its target is a
	// door.
	Riding, Door bool
}

// CheckAssault runs the siege check of a strider siege assault. In this
// order it refuses CastCannotBeUsed when the player does not ride a
// strider, CastInvalidTarget when the target is not a door, and
// CastCannotBeUsed when its clan does not attack the siege in progress
// where it stands.
func (e *Engine) CheckAssault(site AssaultSite) CastRefusal {
	switch {
	case !site.Riding:
		return CastCannotBeUsed
	case !site.Door:
		return CastInvalidTarget
	case !e.AttackerAt(site.ClanID, site.X, site.Y, site.Z):
		return CastCannotBeUsed
	}
	return CastAllowed
}

// ResurrectRefusal is why a player may not cast a resurrection on a siege
// battlefield.
type ResurrectRefusal uint8

const (
	// ResurrectAllowed refuses nothing.
	ResurrectAllowed ResurrectRefusal = iota
	// ResurrectDuringSiege: the player has no clan, or its clan is on no
	// side of the siege (CANNOT_BE_RESURRECTED_DURING_SIEGE).
	ResurrectDuringSiege
	// ResurrectTowerDestroyed: the owner or a defender, with no life control
	// tower of the castle standing (TOWER_DESTROYED_NO_RESURRECTION).
	ResurrectTowerDestroyed
	// ResurrectNoBaseCamp: an attacker whose clan holds no headquarters on
	// a siege in progress (NO_RESURRECTION_WITHOUT_BASE_CAMP).
	ResurrectNoBaseCamp
)

// ResurrectSite is what the siege resurrection check reads of the player
// casting one.
type ResurrectSite struct {
	X, Y, Z int
	ClanID  int32
	// InClan reports the player belongs to a clan.
	InClan bool
	// BaseCamp reports the player's clan holds a headquarters standing on
	// a siege in progress; asked only of an attacker.
	BaseCamp func() bool
}

// CheckResurrect returns why the player at site may not cast a
// resurrection while it stands on the battlefield of a siege in progress:
// ResurrectDuringSiege without a clan or for a clan on no side (a pending
// defender included), ResurrectTowerDestroyed for the owner or a defender
// once no life control tower of the castle stands, and ResurrectNoBaseCamp
// for an attacker without a base camp.
func (e *Engine) CheckResurrect(site ResurrectSite) ResurrectRefusal {
	s, ok := e.ActiveAt(site.X, site.Y, site.Z)
	if !ok {
		return ResurrectAllowed
	}
	if !site.InClan {
		return ResurrectDuringSiege
	}
	switch s.Side(site.ClanID) {
	case SideOwner, SideDefender:
		if s.AliveLifeTowers() == 0 {
			return ResurrectTowerDestroyed
		}
	case SideAttacker:
		if site.BaseCamp == nil || !site.BaseCamp() {
			return ResurrectNoBaseCamp
		}
	default:
		return ResurrectDuringSiege
	}
	return ResurrectAllowed
}
