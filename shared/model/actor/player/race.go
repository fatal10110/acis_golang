// Package player holds what the server and a client both know about a
// player character.
package player

import (
	"fmt"

	"github.com/fatal10110/acis_golang/shared/network/wireconst"
)

// Race identifies a player character's playable race. Every profession id
// belongs to exactly one race, shared by the whole profession line (a class
// and all of its upgrades).
type Race int

// The playable races.
const (
	RaceHuman   Race = wireconst.RaceHuman
	RaceElf     Race = wireconst.RaceElf
	RaceDarkElf Race = wireconst.RaceDarkElf
	RaceOrc     Race = wireconst.RaceOrc
	RaceDwarf   Race = wireconst.RaceDwarf
)

// String returns the client-facing race name.
func (r Race) String() string {
	switch r {
	case RaceHuman:
		return "Human"
	case RaceElf:
		return "Elf"
	case RaceDarkElf:
		return "DarkElf"
	case RaceOrc:
		return "Orc"
	case RaceDwarf:
		return "Dwarf"
	default:
		return fmt.Sprintf("Race(%d)", int(r))
	}
}

// BreathMultiplier returns the race-specific underwater-breath duration and
// drowning-damage multiplier.
func (r Race) BreathMultiplier() float64 {
	switch r {
	case RaceElf, RaceDarkElf:
		return 1.5
	case RaceOrc:
		return 0.9
	case RaceDwarf:
		return 0.8
	default:
		return 1
	}
}
