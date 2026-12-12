package player

import (
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
)

// WyvernNPCID is the wyvern a rider flies.
const WyvernNPCID int32 = 12621

const wyvernNPCID = WyvernNPCID

// Mount types: a strider is ridden, a wyvern flown.
const (
	MountTypeStrider = wireconst.MountTypeStrider
	MountTypeWyvern  = wireconst.MountTypeWyvern
)

// MountTypeOf is the mount type of the mount NPC npcID, or 0 for an NPC
// that is neither a strider nor a wyvern.
func MountTypeOf(npcID int32) int32 {
	switch npcID {
	case 12526, 12527, 12528: // Wind, Star and Twilight Strider
		return MountTypeStrider
	case wyvernNPCID:
		return MountTypeWyvern
	}
	return 0
}

// Mount records the active mount, at the character's level, and the pet
// data of the mount at that level; controlItemID is the collar calling it,
// 0 for a mount no collar called. StartMountFeed starts feeding it. A
// wyvern flies and gives its rider Wyvern Breath for as long as it is
// ridden; the skill is not stored.
func (c *Character) Mount(npcID, controlItemID int32) bool {
	return c.mount(npcID, controlItemID, c.Level())
}

// MountPet records riding the pet npcID of level petLevel, called by its
// collar controlItemID: the mount takes the pet's level, not the rider's,
// for its pet data row and the level gap to its rider.
// StartPetMountFeed starts feeding it.
func (c *Character) MountPet(npcID, controlItemID int32, petLevel int) bool {
	return c.mount(npcID, controlItemID, petLevel)
}

func (c *Character) mount(npcID, controlItemID int32, level int) bool {
	if npcID <= 0 || controlItemID < 0 {
		return false
	}
	c.stateMu.Lock()
	c.initStateLocked()
	if c.mountNPCID == npcID && c.mountObjectID == controlItemID {
		c.stateMu.Unlock()
		return false
	}
	c.mountNPCID = npcID
	c.mountObjectID = controlItemID
	c.mountLevel = level
	c.mountType = MountTypeOf(npcID)
	c.flying = c.mountType == MountTypeWyvern
	flying := c.flying
	c.stateMu.Unlock()
	if flying {
		c.SetSkillLevel(int(modelskill.WyvernBreathSkillID), 1)
	}
	c.loadMountFeed(npcID, level)
	c.refreshMoveSpeed()
	return true
}

func (c *Character) MountType() int32 {
	c.stateMu.RLock()
	defer c.stateMu.RUnlock()
	return c.mountType
}

func (c *Character) MountNPCID() int32 {
	c.stateMu.RLock()
	defer c.stateMu.RUnlock()
	return c.mountNPCID
}

// MountLevel is the level of the ridden mount, 0 on foot.
func (c *Character) MountLevel() int {
	c.stateMu.RLock()
	defer c.stateMu.RUnlock()
	return c.mountLevel
}

func (c *Character) MountObjectID() int32 {
	c.stateMu.RLock()
	defer c.stateMu.RUnlock()
	return c.mountObjectID
}

// MountEats reports whether the ridden mount eats food item templateID.
func (c *Character) MountEats(templateID int32) bool {
	if templateID == 0 || !c.Mounted() {
		return false
	}
	f := &c.mountFeed
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.data.Food1 == templateID || f.data.Food2 == templateID
}

// Mounted reports whether this character currently rides a mount; the
// summon-friend summoner check gates on it.
func (c *Character) Mounted() bool {
	return c.MountNPCID() != 0
}

// mountBody returns the active mount's collision footprint, or false when
// not mounted or when no mount lookup is attached (e.g. in tests).
func (c *Character) mountBody() (radius, height float64, ok bool) {
	c.stateMu.RLock()
	npcID, mounts := c.mountNPCID, c.mounts
	c.stateMu.RUnlock()
	if npcID == 0 || mounts == nil {
		return 0, 0, false
	}
	return mounts.CollisionBody(npcID)
}
