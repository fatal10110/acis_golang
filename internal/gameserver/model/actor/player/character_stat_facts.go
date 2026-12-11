package player

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/model/itemcontainer"
	"github.com/fatal10110/acis_golang/shared/model/item"
	"github.com/fatal10110/acis_golang/shared/skill/creaturestat"
	"github.com/fatal10110/acis_golang/shared/skill/funcs"
	"github.com/fatal10110/acis_golang/shared/skill/stat"
)

// characterStatActor is a player as its stat finals and chain read it. It
// holds one pointer, so passing it as an interface allocates nothing.
type characterStatActor struct {
	c *Character
}

var _ creaturestat.PlayerFacts = characterStatActor{}

func (a characterStatActor) attribute(s stat.Stat) int {
	return creaturestat.PlayerAttribute(a.c.statChain(), a, s)
}

func (a characterStatActor) STR() int { return a.attribute(stat.StatSTR) }
func (a characterStatActor) CON() int { return a.attribute(stat.StatCON) }
func (a characterStatActor) DEX() int { return a.attribute(stat.StatDEX) }
func (a characterStatActor) INT() int { return a.attribute(stat.StatINT) }
func (a characterStatActor) WIT() int { return a.attribute(stat.StatWIT) }
func (a characterStatActor) MEN() int { return a.attribute(stat.StatMEN) }

func (a characterStatActor) Level() int { return creaturestat.PlayerLevel(a.c.Level()) }

func (a characterStatActor) LevelMod() float64 { return creaturestat.PlayerLevelMod(a.c.Level()) }

func (a characterStatActor) CharacterLevel() int { return a.c.Level() }

func (a characterStatActor) IsSummon() bool { return false }

func (a characterStatActor) IsMageClass() bool { return ClassMage(a.c.ClassID()) }

func (a characterStatActor) HennaBonus(s stat.Stat) float64 { return hennaBonusFor(a.c, s) }

func (a characterStatActor) Template() (creaturestat.PlayerTemplate, bool) {
	t := a.c.template()
	if t == nil {
		return creaturestat.PlayerTemplate{}, false
	}
	return creaturestat.PlayerTemplate{
		STR: t.STR, CON: t.CON, DEX: t.DEX, INT: t.INT, WIT: t.WIT, MEN: t.MEN,
		PAtk: t.PAtk, PDef: t.PDef, MAtk: t.MAtk, MDef: t.MDef,
		RunSpeed: int(t.RunSpeed), WalkSpeed: int(t.WalkSpeed), SwimSpeed: t.SwimSpeed,
		HPRegen: t.HPRegenTable, MPRegen: t.MPRegenTable, CPRegen: t.CPRegenTable,
	}, true
}

// Mount is false on foot, and when the ridden mount has no pet data for the
// level it was mounted at.
func (a characterStatActor) Mount() (creaturestat.PlayerMount, bool) {
	c := a.c
	c.stateMu.RLock()
	mountType, mountLevel := c.mountType, c.mountLevel
	c.stateMu.RUnlock()
	if mountType == 0 {
		return creaturestat.PlayerMount{}, false
	}
	f := &c.mountFeed
	f.mu.Lock()
	data, found, hungry := f.data, f.found, f.hungryLocked()
	f.mu.Unlock()
	if !found {
		return creaturestat.PlayerMount{}, false
	}
	kind := creaturestat.PlayerMountOther
	switch mountType {
	case MountTypeStrider:
		kind = creaturestat.PlayerMountStrider
	case MountTypeWyvern:
		kind = creaturestat.PlayerMountWyvern
	}
	return creaturestat.PlayerMount{
		Kind: kind, Level: mountLevel, Hungry: hungry,
		RunSpeed: data.RunSpeed, FlySpeed: data.FlySpeed, SwimSpeed: data.SwimSpeed,
		AtkSpd: data.AtkSpd, PAtk: data.PAtk, MAtk: data.MAtk,
	}, true
}

func (a characterStatActor) Weapon() *item.Template { return a.c.activeWeapon().tmpl }

func (a characterStatActor) WeaponGradePenalty() bool { return a.c.WeaponGradePenalty() }

func (a characterStatActor) ArmorGradePenalty() int { return a.c.ArmorGradePenalty() }

func (a characterStatActor) SwampMoveBonus() int32 { return a.c.swampMoveBonus.Load() }

func (a characterStatActor) WeightSpeedMultiplier() float64 {
	return a.c.weightPenaltySpeedMultiplier()
}

func (a characterStatActor) HasEquipped(slotMask int) bool {
	return creaturestat.PlayerHasEquipped(a, slotMask)
}

func (a characterStatActor) Wears(slot int) bool {
	var paperdoll int
	switch slot {
	case funcs.SlotLFinger:
		paperdoll = itemcontainer.LFinger
	case funcs.SlotRFinger:
		paperdoll = itemcontainer.RFinger
	case funcs.SlotLEar:
		paperdoll = itemcontainer.LEar
	case funcs.SlotREar:
		paperdoll = itemcontainer.REar
	case funcs.SlotNeck:
		paperdoll = itemcontainer.Neck
	case funcs.SlotHead:
		paperdoll = itemcontainer.Head
	case funcs.SlotChest:
		paperdoll = itemcontainer.Chest
	case funcs.SlotLegs:
		paperdoll = itemcontainer.Legs
	case funcs.SlotGloves:
		paperdoll = itemcontainer.Gloves
	case funcs.SlotFeet:
		paperdoll = itemcontainer.Feet
	default:
		return false
	}
	return a.c.inventory != nil && a.c.inventory.ItemAt(paperdoll) != nil
}

func (a characterStatActor) ChestItem() *item.Template { return a.wornTemplate(itemcontainer.Chest) }

func (a characterStatActor) HasWeaponEquipped() bool {
	return creaturestat.PlayerHasWeapon(a.wornTemplate(itemcontainer.RHand))
}

// wornTemplate is the template of the item in paperdoll, nil for an empty
// slot or an unknown item.
func (a characterStatActor) wornTemplate(paperdoll int) *item.Template {
	if a.c.inventory == nil {
		return nil
	}
	inst := a.c.inventory.ItemAt(paperdoll)
	if inst == nil {
		return nil
	}
	tmpl, ok := a.c.inventory.Templates().Get(inst.TemplateID)
	if !ok {
		return nil
	}
	return tmpl
}
