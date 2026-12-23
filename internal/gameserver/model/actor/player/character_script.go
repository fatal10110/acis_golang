package player

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/event"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/itemcontainer"
	"github.com/fatal10110/acis_golang/shared/model/item"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
)

// GiveScriptItems adds count units of itemID to c's inventory the way a
// script hands items over, with no slot or weight check: a stackable joins
// the held stack or starts one, and a non-stackable arrives as count
// instances, or as one unless multiple is set. A positive enchant is set on
// the instance added last. The chat line names count as asked for. nextID
// allocates each new instance's object id. A count below one, an unknown
// item and a character leaving the world get nothing.
func (c *Character) GiveScriptItems(itemID int32, count, enchant int, multiple bool, nextID func() (int32, error)) {
	c.addScriptItems(itemID, count, enchant, multiple, nextID, event.ObtainGiven)
}

// AddScriptItems is GiveScriptItems with no enchant, whose chat line reads
// as items picked up rather than earned.
func (c *Character) AddScriptItems(itemID int32, count int, multiple bool, nextID func() (int32, error)) {
	c.addScriptItems(itemID, count, 0, multiple, nextID, event.ObtainCreated)
}

func (c *Character) addScriptItems(itemID int32, count, enchant int, multiple bool, nextID func() (int32, error), notice event.ObtainNotice) {
	if count <= 0 || c.inventory == nil {
		return
	}
	c.whileAttached(func() { c.createScriptItems(itemID, count, enchant, multiple, nextID, notice) })
}

func (c *Character) createScriptItems(itemID int32, count, enchant int, multiple bool, nextID func() (int32, error), notice event.ObtainNotice) {
	tmpl, ok := c.inventory.Templates().Get(itemID)
	if !ok {
		return
	}
	instances := 1
	if !tmpl.Stackable && multiple {
		instances = count
	}
	var last *item.Instance
	for i := range instances {
		var inst *item.Instance
		var err error
		if enchant > 0 && !tmpl.Stackable && i == instances-1 {
			// The enchanted instance is created carrying its level.
			inst, err = c.inventory.AddMarked(itemID, itemcontainer.Marks{Enchant: enchant}, nextID)
		} else {
			inst, err = c.inventory.AddCreated(itemID, count, nextID)
		}
		if err != nil {
			c.log.Error().Err(err).Int32("item_id", itemID).Msg("allocate script item id")
		}
		if inst == nil {
			break
		}
		last = inst
	}
	if last == nil {
		return
	}
	// A stack may already be held, so its level is set on it.
	if enchant > 0 && tmpl.Stackable {
		c.inventory.SetEnchantLevel(last, enchant)
	}
	c.emit(event.ItemObtained{ItemID: itemID, Count: count, Notice: notice})
}

// TakeScriptItems removes count units of itemID from c's inventory the way
// a script takes items, each removal named in chat. A negative count, or
// one above what c holds of a stackable, takes the whole stack; a
// non-stackable loses count instances, all of them for a negative count. A
// worn instance is taken off first. An unknown item, one c does not hold
// and a character leaving the world lose nothing.
func (c *Character) TakeScriptItems(itemID int32, count int) {
	if c.inventory == nil {
		return
	}
	c.whileAttached(func() { c.takeScriptItems(itemID, count, false) })
}

// TakeHeldScriptItems takes count units of itemID as TakeScriptItems does,
// but only when c holds that many: short of count, or for a count of zero,
// it takes and says nothing. A negative count takes them all. It returns
// how many units left the inventory, so a script pays and grants only for
// those: units moved away between a script's count and this take are not
// taken and not reported.
func (c *Character) TakeHeldScriptItems(itemID int32, count int) int {
	if c.inventory == nil || count == 0 {
		return 0
	}
	taken := 0
	c.whileAttached(func() { taken = c.takeScriptItems(itemID, count, true) })
	return taken
}

// takeScriptItems takes count units of itemID and returns how many it took.
// With held, a count above what c holds takes nothing instead of all.
func (c *Character) takeScriptItems(itemID int32, count int, held bool) int {
	tmpl, ok := c.inventory.Templates().Get(itemID)
	if !ok {
		return 0
	}
	if !tmpl.Stackable {
		insts := c.inventory.ItemsByTemplateID(itemID)
		if held && count > len(insts) {
			return 0
		}
		removed, total := 0, 0
		for _, inst := range insts {
			if count >= 0 && removed == count {
				break
			}
			c.unequipForTake(inst)
			units := inst.CountValue()
			taken := c.inventory.DestroyItem(inst, units) != nil
			c.emit(event.ItemsTaken{ItemID: itemID, Count: units, Short: !taken})
			removed++
			if taken {
				total += units
			}
		}
		return total
	}
	inst := c.inventory.ItemByTemplateID(itemID)
	if inst == nil {
		return 0
	}
	if units := inst.CountValue(); count < 0 || count > units {
		if held && count > units {
			return 0
		}
		count = units
	}
	c.unequipForTake(inst)
	if count == 0 {
		// Nothing goes, yet any item but adena is still named.
		if itemID != item.AdenaID {
			c.emit(event.ItemsTaken{ItemID: itemID})
		}
		return 0
	}
	taken := c.inventory.DestroyItem(inst, count) != nil
	c.emit(event.ItemsTaken{ItemID: itemID, Count: count, Short: !taken})
	if !taken {
		return 0
	}
	return count
}

// ReduceScriptAdena takes count adena from c for a script, and reports
// whether it did. Short of count, c is told so and keeps its adena; a
// payment the inventory refuses fails silently; a count below one is paid
// at once. A character leaving the world pays nothing and reports false.
func (c *Character) ReduceScriptAdena(count int) bool {
	if c.inventory == nil {
		return false
	}
	paid := false
	c.whileAttached(func() { paid = c.reduceScriptAdena(count) })
	return paid
}

func (c *Character) reduceScriptAdena(count int) bool {
	if count > c.inventory.Adena() {
		c.emit(event.ItemsTaken{ItemID: item.AdenaID, Short: true})
		return false
	}
	paid, ok := c.inventory.PayAdena(count)
	if paid != nil {
		c.emit(event.ItemsTaken{ItemID: item.AdenaID, Count: count})
	}
	return ok
}

// unequipForTake takes inst off when c wears it.
func (c *Character) unequipForTake(inst *item.Instance) {
	if inst.Equipped() {
		c.emit(event.UnequipRequested{ObjectID: inst.ObjectID})
	}
}

// DestroyScriptItems destroys count units of itemID, from the first
// instance of it c holds, with no chat line, and reports whether it did. An
// instance holding fewer units and a character leaving the world lose
// nothing.
func (c *Character) DestroyScriptItems(itemID int32, count int) bool {
	if c.inventory == nil {
		return false
	}
	destroyed := false
	c.whileAttached(func() {
		inst := c.inventory.ItemByTemplateID(itemID)
		destroyed = inst != nil && inst.CountValue() >= count && c.inventory.DestroyItem(inst, count) != nil
	})
	return destroyed
}

// DestroyScriptItemsNotify is DestroyScriptItems naming the outcome in chat:
// what disappeared, or that c holds too few. Adena is paid as
// ReduceScriptAdena pays it.
func (c *Character) DestroyScriptItemsNotify(itemID int32, count int) bool {
	if c.inventory == nil {
		return false
	}
	destroyed := false
	c.whileAttached(func() {
		if itemID == item.AdenaID {
			destroyed = c.reduceScriptAdena(count)
			return
		}
		inst := c.inventory.ItemByTemplateID(itemID)
		destroyed = inst != nil && inst.CountValue() >= count && c.inventory.DestroyItem(inst, count) != nil
		c.emit(event.ItemsTaken{ItemID: itemID, Count: count, Short: !destroyed})
	})
	return destroyed
}

// HoldsItem reports whether c's inventory holds the item instance
// objectID.
func (c *Character) HoldsItem(objectID int32) bool {
	return c.inventory != nil && c.inventory.ItemByObjectID(objectID) != nil
}

// NotifySystemMessage shows c the system message id, which takes no
// parameter.
func (c *Character) NotifySystemMessage(id int) {
	c.emit(event.SystemMessageShown{ID: id})
}

// NotifySound plays the sound file for c alone.
func (c *Character) NotifySound(file string) {
	c.emit(event.SoundPlayed{File: file})
}

// PartyMembers returns the characters of c's party, in party order, nil
// when c is in none.
func (c *Character) PartyMembers() []*Character {
	if c.social == nil {
		return nil
	}
	return c.social.PartyMembers(c.ObjectID())
}

// Channel returns the command channel c's party is in: its leader and its
// parties in the order they joined, each party's characters in party
// order. ok is false when c is in none.
func (c *Character) Channel() (leader *Character, parties [][]*Character, ok bool) {
	if c.social == nil {
		return nil, nil, false
	}
	return c.social.Channel(c.ObjectID())
}

// OnlineClanLeader returns the leader of c's clan when that leader is in
// the world.
func (c *Character) OnlineClanLeader() (*Character, bool) {
	clanID := c.ClanID()
	if clanID == 0 || c.social == nil || c.world == nil {
		return nil, false
	}
	obj, ok := c.world.Player(c.social.ClanLeaderID(clanID))
	if !ok {
		return nil, false
	}
	h, ok := obj.(CharacterHolder)
	if !ok {
		return nil, false
	}
	return h.PlayerCharacter(), true
}

// CallSkill makes c use ref on the creature targetID, as a script does: the
// cast animation shows and the skill's effects land, with no cast time,
// cost, reuse or target check. Asked from a task of c's own queue
// (OnOwnQueue), the cast runs inside the call; from any other, on c's queue
// once the calling task is done.
func (c *Character) CallSkill(targetID int32, ref modelskill.Ref) {
	c.emit(event.SkillCalled{TargetID: targetID, Skill: ref, OwnQueue: c.OnOwnQueue()})
}
