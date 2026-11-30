package player

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/event"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/item"
	modelskill "github.com/fatal10110/acis_golang/internal/gameserver/model/skill"
)

// SummonCreature is the SUMMON_CREATURE skill handler's entry point
// (handler/skill/summon.go's creatureSummonRuntime): only a pet-collar-item
// cast reaches here, so a non-*item.Instance item is a silent no-op, as is
// a missing item or one with no summon data.
func (c *Character) SummonCreature(_ modelskill.Definition, itemArg any) {
	inst, ok := itemArg.(*item.Instance)
	if !ok {
		return
	}
	c.emit(event.PetSummonRequested{ControlItem: inst})
}

// SummonServitor is the non-cubic SUMMON skill handler's entry point.
func (c *Character) SummonServitor(def modelskill.Definition) {
	c.emit(event.ServitorSummonRequested{Skill: def})
}

// SummonSlot is a player's summon slot as one read sees it. The slot is
// empty, restoring (a pet collar's cast already hit and the pet's saved row
// is still being read), holding a summon in the world, or taken by a mount.
//
// Each gate asks only for the states it refuses on. Restoring stands in for
// the casting state held across the row read, so it is never part of Out:
// the gates that answer SUMMON_ONLY_ONE or read the summon in the world must
// keep seeing an empty slot until the pet lands.
type SummonSlot struct {
	restoring bool
	out       bool
	mounted   bool
}

// Restoring reports whether a pet's saved row is still being read for a
// summon cast that already hit.
func (s SummonSlot) Restoring() bool { return s.restoring }

// Out reports whether a pet or servitor of the player is in the world, alive
// or dead.
func (s SummonSlot) Out() bool { return s.out }

// Mounted reports whether the player rides a strider or wyvern.
func (s SummonSlot) Mounted() bool { return s.mounted }

// SummonSlot returns c's summon slot as it stands now.
func (c *Character) SummonSlot() SummonSlot {
	if c == nil {
		return SummonSlot{}
	}
	slot := SummonSlot{restoring: c.summonRestoring.Load(), mounted: c.MountType() != 0}
	if c.world != nil {
		_, slot.out = c.world.Summon(c.ObjectID())
	}
	return slot
}

// BeginSummonRestore marks c's summon slot restoring while a summon cast
// reads its pet's saved row; EndSummonRestore ends it on every exit from
// that read, whether a pet was built or not.
//
// A read on the caster's own queue would need no such state: the caster
// would stay casting across it, and a summon item refuses a casting player
// before it reaches the summon-slot check. The read leaves the queue, the
// hold that stands in for the casting state has a ceiling, and crowd control
// or death can end the cast early, so the cast can be over while the pet is
// still inbound. Restoring keeps the slot closed for the rest of the read:
// every summon item and a servitor cast treat it as the casting state it
// stands in for.
func (c *Character) BeginSummonRestore() { c.summonRestoring.Store(true) }

// EndSummonRestore ends the restoring state BeginSummonRestore set.
func (c *Character) EndSummonRestore() { c.summonRestoring.Store(false) }

// ControlItemInUse reports whether objectID is the control item of c's
// summon in the world, alive or dead, or of the mount c rides. Such an item
// is bound to a pet that is out: it may not leave c's inventory by trade,
// drop, destroy, sale, deposit, parcel or a hand-over to the pet itself.
func (c *Character) ControlItemInUse(objectID int32) bool {
	if objectID == 0 {
		return false
	}
	mount, pet := c.ControlItemsInUse()
	return objectID == mount || objectID == pet
}

// ControlItemsInUse returns the control items ControlItemInUse reports as
// they stand now: its mount's and that of the pet it has out, each 0 when
// there is none.
func (c *Character) ControlItemsInUse() (mount, pet int32) {
	if c == nil {
		return 0, 0
	}
	mount = c.MountObjectID()
	if c.world == nil {
		return mount, 0
	}
	obj, ok := c.world.Summon(c.ObjectID())
	if !ok {
		return mount, 0
	}
	if controlled, ok := obj.(controlledSummon); ok {
		pet = controlled.ControlItemID()
	}
	return mount, pet
}

// controlledSummon is a summon called up by an item: a pet.
type controlledSummon interface {
	ControlItemID() int32
}
