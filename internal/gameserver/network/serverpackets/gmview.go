package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/model/item"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// Opcodes of the game master's views of a character.
const (
	OpcodeGMViewCharacterInfo         = opcode.GameServerGMViewCharacterInfo
	OpcodeGMViewSkillInfo             = opcode.GameServerGMViewSkillInfo
	OpcodeGMViewQuestList             = opcode.GameServerGMViewQuestList
	OpcodeGMViewWarehouseWithdrawList = opcode.GameServerGMViewWarehouseWithdrawList
)

// gmViewBonusSlots is the bonus-slot word GMViewCharacterInfo writes, armed
// or not.
const gmViewBonusSlots = 0x28

// gmViewRunningMark follows the running flag in GMViewCharacterInfo: the
// low byte of 321.
const gmViewRunningMark = 321 & 0xff

// FrameGMViewCharacterInfo builds the game master's status view of the
// character s describes: UserInfo's character, combat and appearance fields
// under the character's own name and title, without the party, cubic,
// fishing and cursed weapon state.
func FrameGMViewCharacterInfo(s UserInfoSnapshot) wire.Frame {
	c := s.Player
	paperdoll := item.Paperdoll(s.Items)

	w := newFrameWriter(OpcodeGMViewCharacterInfo)
	w.WriteInt32(int32(c.X))
	w.WriteInt32(int32(c.Y))
	w.WriteInt32(int32(c.Z))
	w.WriteInt32(int32(c.Heading))
	w.WriteInt32(c.ObjectID)
	w.WriteString(c.Name)
	w.WriteInt32(int32(c.Race))
	w.WriteInt32(int32(c.Sex))
	w.WriteInt32(int32(c.ClassID))
	w.WriteInt32(int32(c.Level))
	w.WriteInt64(c.Exp)
	w.WriteInt32(int32(c.STR))
	w.WriteInt32(int32(c.DEX))
	w.WriteInt32(int32(c.CON))
	w.WriteInt32(int32(c.INT))
	w.WriteInt32(int32(c.WIT))
	w.WriteInt32(int32(c.MEN))
	w.WriteInt32(statInt32(c.MaxHP))
	w.WriteInt32(statInt32(c.CurrentHP))
	w.WriteInt32(statInt32(c.MaxMP))
	w.WriteInt32(statInt32(c.CurrentMP))
	w.WriteInt32(int32(c.SP))
	w.WriteInt32(clampInt32(c.CurrentWeight))
	w.WriteInt32(clampInt32(c.WeightLimit))
	w.WriteInt32(gmViewBonusSlots)
	for _, pos := range paperdollWriteOrder {
		w.WriteInt32(paperdoll[pos].ObjectID)
	}
	for _, pos := range paperdollWriteOrder {
		w.WriteInt32(paperdoll[pos].TemplateID)
	}
	for range 34 {
		w.WriteUint16(0)
	}

	attackSpeed := int32(c.PAtkSpd)
	w.WriteInt32(statInt32(c.PAtk))
	w.WriteInt32(attackSpeed)
	w.WriteInt32(statInt32(c.PDef))
	w.WriteInt32(int32(c.Evasion))
	w.WriteInt32(int32(c.Accuracy))
	w.WriteInt32(int32(c.CriticalRate))
	w.WriteInt32(statInt32(c.MAtk))
	w.WriteInt32(int32(c.MAtkSpd))
	w.WriteInt32(attackSpeed)
	w.WriteInt32(statInt32(c.MDef))
	w.WriteInt32(int32(c.PvPFlag))
	w.WriteInt32(int32(c.Karma))

	runSpd := int32(c.RunSpd)
	walkSpd := int32(c.WalkSpd)
	swimSpd := int32(c.SwimSpd)
	w.WriteInt32(runSpd)
	w.WriteInt32(walkSpd)
	w.WriteInt32(swimSpd)
	w.WriteInt32(swimSpd)
	w.WriteInt32(0)
	w.WriteInt32(0)
	if c.Flying {
		w.WriteInt32(runSpd)
		w.WriteInt32(walkSpd)
	} else {
		w.WriteInt32(0)
		w.WriteInt32(0)
	}
	w.WriteFloat64(float64(c.MoveMultiplier))
	w.WriteFloat64(float64(c.AtkSpdMultiplier))
	w.WriteFloat64(c.CollisionRadius)
	w.WriteFloat64(c.CollisionHeight)

	w.WriteInt32(int32(c.HairStyle))
	w.WriteInt32(int32(c.HairColor))
	w.WriteInt32(int32(c.Face))
	w.WriteInt32(boolInt32(s.IsGM))
	w.WriteString(c.Title)
	w.WriteInt32(c.ClanID)
	w.WriteInt32(s.Clan.CrestID)
	w.WriteInt32(s.Clan.AllyID)
	w.WriteUint8(uint8(c.MountType))
	w.WriteUint8(uint8(c.OperateType))
	w.WriteUint8(boolUint8(c.CanCrystallize))
	w.WriteInt32(int32(c.PKKills))
	w.WriteInt32(int32(c.PvPKills))
	w.WriteUint16(uint16(c.RecommendationsLeft))
	w.WriteUint16(uint16(c.RecommendationsHave))
	w.WriteInt32(int32(c.ClassID))
	w.WriteInt32(0)
	w.WriteInt32(statInt32(c.MaxCP))
	w.WriteInt32(statInt32(c.CurrentCP))
	w.WriteUint8(boolUint8(c.Running))
	w.WriteUint8(gmViewRunningMark)
	w.WriteInt32(int32(c.PledgeClass))
	w.WriteUint8(boolUint8(c.Noble))
	w.WriteUint8(boolUint8(c.Hero))
	w.WriteInt32(c.NameColor)
	w.WriteInt32(c.TitleColor)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameGMViewSkillInfo builds the game master's view of player's skills.
func FrameGMViewSkillInfo(player string, skills []SkillListEntry) wire.Frame {
	w := newFrameWriter(OpcodeGMViewSkillInfo)
	w.WriteString(player)
	writeSkillList(w, skills)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameGMViewQuestList builds the game master's view of player's quest log.
func FrameGMViewQuestList(player string, quests []QuestListEntry) wire.Frame {
	count, err := wire.Uint16Count(len(quests))
	if err != nil {
		return wire.InvalidFrame(err)
	}
	w := newFrameWriter(OpcodeGMViewQuestList)
	w.WriteString(player)
	w.WriteUint16(count)
	for _, q := range quests {
		w.WriteInt32(q.QuestID)
		w.WriteInt32(q.Flags)
	}
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameGMViewWarehouseWithdrawList builds the game master's view of a
// warehouse: owner names the player, or the leader of the clan, it belongs
// to. An item whose template is unknown is left out.
func FrameGMViewWarehouseWithdrawList(owner string, adena int32, items []*item.Instance, templates *item.Table) (wire.Frame, error) {
	w := newFrameWriter(OpcodeGMViewWarehouseWithdrawList)
	w.WriteString(owner)
	w.WriteInt32(adena)
	countOffset, err := reserveUint16Count(w, len(items))
	if err != nil {
		releaseFrameWriter(w)
		return wire.Frame{}, err
	}
	var listed int
	for _, inst := range items {
		if inst == nil {
			continue
		}
		st := inst.Snapshot()
		tmpl, ok := templates.Get(st.TemplateID)
		if !ok {
			continue
		}
		listed++
		category, subCategory := tmpl.Category()
		w.WriteUint16(uint16(category))
		w.WriteInt32(st.ObjectID)
		w.WriteInt32(st.TemplateID)
		w.WriteInt32(int32(st.Count))
		w.WriteUint16(uint16(subCategory))
		w.WriteUint16(uint16(st.CustomType1))
		if tmpl.Equipable() {
			w.WriteInt32(int32(tmpl.Slot))
			w.WriteUint16(uint16(st.EnchantLevel))
			if weapon := tmpl.Weapon; weapon != nil {
				w.WriteUint16(uint16(weapon.SoulshotCount))
				w.WriteUint16(uint16(weapon.SpiritshotCount))
			} else {
				w.WriteUint16(0)
				w.WriteUint16(0)
			}
			if aug := st.Augmentation; aug != nil && tmpl.Weapon != nil {
				w.WriteInt32(aug.Attributes & 0x0000ffff)
				w.WriteInt32(aug.Attributes >> 16)
			} else {
				w.WriteInt64(0)
			}
		}
		w.WriteInt32(0)
	}
	w.PatchUint16(countOffset, uint16(listed))
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter), nil
}

// writeSkillList writes the skill rows of a GM view of a character's skills.
func writeSkillList(w *wire.Writer, skills []SkillListEntry) {
	w.WriteInt32(int32(len(skills)))
	for _, s := range skills {
		w.WriteInt32(boolInt32(s.Passive))
		w.WriteInt32(s.Level)
		w.WriteInt32(s.ID)
		w.WriteUint8(byte(boolInt32(s.Disabled)))
	}
}
