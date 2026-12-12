package serverpackets

import (
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// EnchantSkillEntry is one row in the enchantable skill list.
type EnchantSkillEntry = layout.EnchantSkillEntry

// EnchantSkillRequirement is one material requirement for a skill enchant
// attempt.
type EnchantSkillRequirement = layout.EnchantSkillRequirement

// EnchantSkillInfo contains the cost, chance, and materials for one skill
// enchant level.
type EnchantSkillInfo = layout.ExEnchantSkillInfo

// FrameExEnchantSkillList builds the skill-enchant list packet.
func FrameExEnchantSkillList(skills []EnchantSkillEntry) wire.Frame {
	w := newWriter()
	layout.EncodeExEnchantSkillList(w, layout.ExEnchantSkillList{Skills: skills})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameExEnchantSkillInfo builds the skill-enchant detail packet.
func FrameExEnchantSkillInfo(info EnchantSkillInfo) wire.Frame {
	w := newWriter()
	layout.EncodeExEnchantSkillInfo(w, info)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
