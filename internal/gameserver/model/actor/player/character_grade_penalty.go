package player

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/event"
	"github.com/fatal10110/acis_golang/shared/model/item"
	"github.com/fatal10110/acis_golang/shared/skill/creaturestat"
)

const (
	expertiseSkillID    = creaturestat.PlayerExpertiseSkillID
	gradePenaltySkillID = 4267
)

// RefreshExpertisePenalty recalculates the equipped-item grade penalty. It
// runs from several queues: penaltyMu holds from the scan to the penalty
// skill, so an older scan never lands after a newer one.
func (c *Character) RefreshExpertisePenalty() {
	if c == nil || c.Inventory() == nil {
		return
	}
	if !c.refreshExpertisePenalty() {
		return
	}
	c.emit(event.GradePenaltyChanged{})
}

// refreshExpertisePenalty is RefreshExpertisePenalty without the change
// event, reporting whether the penalty changed.
func (c *Character) refreshExpertisePenalty() bool {
	c.penaltyMu.Lock()
	defer c.penaltyMu.Unlock()
	expertise := c.SkillLevel(expertiseSkillID)
	var worn []*item.Template
	for _, inst := range c.Inventory().PaperdollItems() {
		if tmpl, ok := c.Inventory().Templates().Get(inst.TemplateID); ok {
			worn = append(worn, tmpl)
		}
	}
	weaponPenalty, armorPenalty := creaturestat.PlayerGradePenalty(expertise, worn)

	c.stateMu.Lock()
	changed := c.weaponGradePenalty != weaponPenalty || c.armorGradePenalty != armorPenalty
	if changed {
		c.weaponGradePenalty = weaponPenalty
		c.armorGradePenalty = armorPenalty
	}
	c.stateMu.Unlock()
	if !changed {
		return false
	}
	c.refreshMoveSpeed()
	if weaponPenalty || armorPenalty > 0 {
		c.SetSkillLevel(gradePenaltySkillID, 1)
	} else {
		c.SetSkillLevel(gradePenaltySkillID, 0)
	}
	return true
}

// WeaponGradePenalty reports whether an equipped weapon exceeds Expertise.
func (c *Character) WeaponGradePenalty() bool {
	c.stateMu.RLock()
	defer c.stateMu.RUnlock()
	return c.weaponGradePenalty
}

// ArmorGradePenalty reports the capped count of over-grade armor pieces.
func (c *Character) ArmorGradePenalty() int {
	c.stateMu.RLock()
	defer c.stateMu.RUnlock()
	return c.armorGradePenalty
}

// WeaponSkillsAllowed reports whether Expertise permits a weapon's item skills.
func (c *Character) WeaponSkillsAllowed(crystal item.CrystalType) bool {
	return c.SkillLevel(expertiseSkillID) >= int(crystal)
}
