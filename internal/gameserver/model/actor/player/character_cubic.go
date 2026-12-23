package player

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/cubic"
	"github.com/fatal10110/acis_golang/internal/gameserver/task"
)

// cubicMasterySkillID is Cubic Mastery, the skill that raises how many
// cubics a player can hold active at once beyond the default of one.
const cubicMasterySkillID = 143

// cubicMaxSlots is the mastery level driving c's cubic cap: a cubic list
// is full once it holds more than this many cubics.
func (c *Character) cubicMaxSlots() int {
	return c.SkillLevel(cubicMasterySkillID)
}

// SetCubicHost wires what c's cubics act through, called once by the network
// layer when it attaches c, before c is published into the world.
func (c *Character) SetCubicHost(h cubic.Host) { c.cubics.SetHost(h) }

// AddOrRefreshCubic admits the cubic g describes to c's active cubics,
// recording whether another player granted it, or restarts the lifetime of an
// already-active one. added reports whether it was newly admitted, which
// changes the character info clients see.
func (c *Character) AddOrRefreshCubic(g cubic.Grant, givenByOther bool) (added bool) {
	return c.cubics.Grant(g, givenByOther, c.cubicMaxSlots())
}

// RemoveCubics ends every cubic of c, telling no one, and reports whether
// there was any.
func (c *Character) RemoveCubics() bool { return c.cubics.RemoveAll() }

// RemoveCubicsGivenByOthers ends every cubic another player gave c, telling
// no one, and reports whether there was any.
func (c *Character) RemoveCubicsGivenByOthers() bool { return c.cubics.RemoveGivenByOthers() }

// HaltCubics stops the timers of c's cubics and keeps the cubics, as c leaves
// the world. A teleport does not call it: every cubic runs on across one.
func (c *Character) HaltCubics() { c.cubics.Halt() }

// Cubics returns c's active cubics for combat stance, whose every refresh
// starts the idle ones.
func (c *Character) Cubics() []task.AttackStanceCubic {
	active := c.cubics.Active()
	out := make([]task.AttackStanceCubic, len(active))
	for i, a := range active {
		out[i] = a
	}
	return out
}

// CubicIDs returns the ids of c's currently active cubics, in grant order,
// for packet serialization.
func (c *Character) CubicIDs() []int { return c.cubics.IDs() }
