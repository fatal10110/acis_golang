package zone

import (
	"time"

	"github.com/fatal10110/acis_golang/shared/model/location"
)

// Settings are what one zone's data file sets beyond its footprint. It is
// one of the settings types of this package, by value; which one follows
// from the definition's Type.
type Settings interface{ isSettings() }

// MotherTreeSettings are a TypeMotherTree zone's.
type MotherTreeSettings struct {
	// EnterMessage and LeaveMessage are system message ids announced on
	// crossing; 0 means silent.
	EnterMessage int
	LeaveMessage int
	// HPBonus and MPBonus are flat regeneration bonuses granted inside.
	HPBonus int
	MPBonus int
	// AffectedRace limits the zone to one race ordinal; -1 affects all.
	AffectedRace int
}

// DefaultMotherTree is silent, affects every race and grants 1 HP and 1 MP.
func DefaultMotherTree() MotherTreeSettings {
	return MotherTreeSettings{HPBonus: 1, MPBonus: 1, AffectedRace: -1}
}

// TownSettings are a TypeTown zone's.
type TownSettings struct {
	// TownID is the town's map id.
	TownID int
	// CastleID links the town to the castle collecting its taxes; 0 for
	// castle-free towns.
	CastleID int
	// Peaceful reports whether the town suspends hostilities (the data
	// default; special event towns may disable it).
	Peaceful bool
}

// DefaultTown is a peaceful town with no town or castle link.
func DefaultTown() TownSettings { return TownSettings{Peaceful: true} }

// ResidenceSettings are a TypeCastle, TypeClanHall or TypeSiege zone's.
type ResidenceSettings struct {
	// ResidenceID is the castle or clan hall the zone belongs to; -1 for
	// a battlefield not tied to one.
	ResidenceID int
}

// DefaultSiege is a battlefield not tied to a residence. The other
// residence zones default to the zero value.
func DefaultSiege() ResidenceSettings { return ResidenceSettings{ResidenceID: -1} }

// CastleTeleportSettings are a TypeCastleTeleport zone's.
type CastleTeleportSettings struct {
	// CastleID is the castle this room belongs to.
	CastleID int
	// Exit box: occupants flushed from the room land on a random (x, y)
	// within these bounds at ExitZ.
	ExitMinX, ExitMaxX int
	ExitMinY, ExitMaxY int
	ExitZ              int
}

// TrapSettings tie a damage or swamp zone to a castle defense device.
type TrapSettings struct {
	// CastleID links the trap to a castle; 0 means unlinked (always live).
	CastleID int
	// EventID is the client map effect the trap shows while armed; 0
	// means none. A player whose surroundings stop including a region the
	// trap touches has the effect turned off, armed or not; one whose
	// surroundings come to include it has it turned on only while armed.
	EventID int
}

// DamagePulse is what a damage trap deals and when.
type DamagePulse struct {
	// HPDamage is the raw damage per pulse.
	HPDamage int
	// InitialDelay and ReuseDelay time the damage pulse.
	InitialDelay time.Duration
	ReuseDelay   time.Duration
}

// DamageSettings are a TypeDamage zone's.
type DamageSettings struct {
	TrapSettings
	DamagePulse
}

// DefaultDamage is an unlinked trap dealing 200 HP every 5 seconds after a
// 1 second delay.
func DefaultDamage() DamageSettings {
	return DamageSettings{DamagePulse: DamagePulse{HPDamage: 200, InitialDelay: time.Second, ReuseDelay: 5 * time.Second}}
}

// SwampSettings are a TypeSwamp zone's.
type SwampSettings struct {
	TrapSettings
	// MoveBonus is the movement speed adjustment applied inside, in
	// percent (negative slows).
	MoveBonus int
}

// DefaultSwamp is an unlinked swamp slowing movement by 50 percent.
func DefaultSwamp() SwampSettings { return SwampSettings{MoveBonus: -50} }

// EffectSettings are a TypeEffect zone's.
type EffectSettings struct {
	// Skills lists the effects applied by each pulse.
	Skills []SkillRef
	// Chance is the percent chance, rolled per occupant per pulse, that
	// the skills land.
	Chance int
	// InitialDelay and ReuseDelay time the effect pulse.
	InitialDelay time.Duration
	ReuseDelay   time.Duration
	// Target picks which occupant families the pulse touches.
	Target TargetScope
	// DefaultStatus reports whether the pulse applies its effects when the
	// zone is loaded.
	DefaultStatus bool
}

// DefaultEffect is enabled, with no skills, a 100 percent chance and a 30
// second pulse starting at once, aimed at players.
func DefaultEffect() EffectSettings {
	return EffectSettings{Chance: 100, ReuseDelay: 30 * time.Second, Target: ScopePlayer, DefaultStatus: true}
}

// BossSettings are a TypeBoss zone's. The zero value is the default.
type BossSettings struct {
	// InvadeWindow is how long a permitted player may (re-)enter; zero
	// disables all entry policing.
	InvadeWindow time.Duration
	// OustLoc is where rejected players land; a zero coordinate selects
	// the player's town respawn instead.
	OustLoc location.Location
}

func (MotherTreeSettings) isSettings()     {}
func (TownSettings) isSettings()           {}
func (ResidenceSettings) isSettings()      {}
func (CastleTeleportSettings) isSettings() {}
func (DamageSettings) isSettings()         {}
func (SwampSettings) isSettings()          {}
func (EffectSettings) isSettings()         {}
func (BossSettings) isSettings()           {}
