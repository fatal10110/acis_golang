package zone

import "fmt"

// Type says which kind of zone a definition is. The data file a zone is
// declared in decides it.
type Type uint8

// The zone types.
const (
	TypeArena Type = iota + 1
	TypeBoss
	TypeCastleTeleport
	TypeCastle
	TypeClanHall
	TypeDamage
	TypeDerbyTrack
	TypeEffect
	TypeFishing
	TypeHQ
	TypeJail
	TypeMotherTree
	TypeNoLanding
	TypeNoRestart
	TypeNoStore
	TypeNoSummonFriend
	TypeOlympiadStadium
	TypePeace
	TypePrayer
	TypeScript
	TypeSiege
	TypeSwamp
	TypeTown
	TypeWater
)

// typeNames holds each type's data file base name.
var typeNames = [...]string{
	TypeArena:           "ArenaZone",
	TypeBoss:            "BossZone",
	TypeCastleTeleport:  "CastleTeleportZone",
	TypeCastle:          "CastleZone",
	TypeClanHall:        "ClanHallZone",
	TypeDamage:          "DamageZone",
	TypeDerbyTrack:      "DerbyTrackZone",
	TypeEffect:          "EffectZone",
	TypeFishing:         "FishingZone",
	TypeHQ:              "HqZone",
	TypeJail:            "JailZone",
	TypeMotherTree:      "MotherTreeZone",
	TypeNoLanding:       "NoLandingZone",
	TypeNoRestart:       "NoRestartZone",
	TypeNoStore:         "NoStoreZone",
	TypeNoSummonFriend:  "NoSummonFriendZone",
	TypeOlympiadStadium: "OlympiadStadiumZone",
	TypePeace:           "PeaceZone",
	TypePrayer:          "PrayerZone",
	TypeScript:          "ScriptZone",
	TypeSiege:           "SiegeZone",
	TypeSwamp:           "SwampZone",
	TypeTown:            "TownZone",
	TypeWater:           "WaterZone",
}

// ParseType maps a zone data file's base name onto the type its entries
// declare.
func ParseType(name string) (Type, bool) {
	for t, n := range typeNames {
		if n != "" && n == name {
			return Type(t), true
		}
	}
	return 0, false
}

// String names the type as its data file does.
func (t Type) String() string {
	if int(t) < len(typeNames) && typeNames[t] != "" {
		return typeNames[t]
	}
	return fmt.Sprintf("Type(%d)", uint8(t))
}

// HasSpawns reports whether zones of the type carry spawn points. The
// others may hold stale spawn elements in their files, which mean nothing.
func (t Type) HasSpawns() bool { return t == TypeOlympiadStadium }

// Definition is one zone as its data file declares it.
type Definition struct {
	Type Type
	// ID is explicit from data, or assigned at load time.
	ID int
	// Form is the zone's geometric footprint.
	Form Form
	// Settings are the type's settings, nil for a type that takes none.
	Settings Settings
	// Spawns are the zone's spawn points; empty unless Type.HasSpawns.
	Spawns Spawns
}

// Index holds zone definitions by the world regions they touch.
type Index = Grid[*Definition]
