package zone

import "fmt"

// Class is the broad actor family a zone occupant belongs to. Zones use it
// to decide which of their rules apply to a given occupant.
type Class uint8

// Occupant families, from least to most player-like.
const (
	// ClassOther covers doors, static objects and anything not listed below.
	ClassOther Class = iota
	// ClassNPC covers world NPCs and monsters.
	ClassNPC
	// ClassSummon covers player-owned summons and pets.
	ClassSummon
	// ClassPlayer covers player characters.
	ClassPlayer
)

// String names the class.
func (c Class) String() string {
	switch c {
	case ClassOther:
		return "Other"
	case ClassNPC:
		return "NPC"
	case ClassSummon:
		return "Summon"
	case ClassPlayer:
		return "Player"
	default:
		return fmt.Sprintf("Class(%d)", uint8(c))
	}
}

// Playable reports whether the class is directly player-controlled or
// player-owned.
func (c Class) Playable() bool { return c == ClassSummon || c == ClassPlayer }
