package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/model/item"
	"github.com/fatal10110/acis_golang/shared/model/location"
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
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

// FrameGMViewCharacterInfo builds the game master's status view of the
// character s describes: UserInfo's character, combat and appearance fields
// under the character's own name and title, without the party, cubic,
// fishing and cursed weapon state.
func FrameGMViewCharacterInfo(s UserInfoSnapshot) wire.Frame {
	w := newWriter()
	layout.EncodeGMViewCharacterInfo(w, gmViewCharacterInfo(s))
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// gmViewCharacterInfo is the wire fields of the game master's view of s.
func gmViewCharacterInfo(s UserInfoSnapshot) layout.GMViewCharacterInfo {
	c := s.Player
	paperdoll := item.Paperdoll(s.Items)
	p := layout.GMViewCharacterInfo{
		At:            location.Location{X: c.X, Y: c.Y, Z: c.Z},
		Heading:       int32(c.Heading),
		ObjectID:      c.ObjectID,
		Name:          c.Name,
		Race:          int32(c.Race),
		Sex:           int32(c.Sex),
		ClassID:       int32(c.ClassID),
		Level:         int32(c.Level),
		Exp:           c.Exp,
		STR:           int32(c.STR),
		DEX:           int32(c.DEX),
		CON:           int32(c.CON),
		INT:           int32(c.INT),
		WIT:           int32(c.WIT),
		MEN:           int32(c.MEN),
		MaxHP:         statInt32(c.MaxHP),
		CurHP:         statInt32(c.CurrentHP),
		MaxMP:         statInt32(c.MaxMP),
		CurMP:         statInt32(c.CurrentMP),
		SP:            int32(c.SP),
		CurrentWeight: clampInt32(c.CurrentWeight),
		WeightLimit:   clampInt32(c.WeightLimit),

		PAtk:         statInt32(c.PAtk),
		PAtkSpd:      int32(c.PAtkSpd),
		PDef:         statInt32(c.PDef),
		Evasion:      int32(c.Evasion),
		Accuracy:     int32(c.Accuracy),
		CriticalRate: int32(c.CriticalRate),
		MAtk:         statInt32(c.MAtk),
		MAtkSpd:      int32(c.MAtkSpd),
		MDef:         statInt32(c.MDef),
		PvPFlag:      int32(c.PvPFlag),
		Karma:        int32(c.Karma),
		RunSpd:       int32(c.RunSpd),
		WalkSpd:      int32(c.WalkSpd),
		SwimSpd:      int32(c.SwimSpd),

		MoveMultiplier:   float64(c.MoveMultiplier),
		AtkSpdMultiplier: float64(c.AtkSpdMultiplier),
		CollisionRadius:  c.CollisionRadius,
		CollisionHeight:  c.CollisionHeight,

		HairStyle:           int32(c.HairStyle),
		HairColor:           int32(c.HairColor),
		Face:                int32(c.Face),
		IsGM:                s.IsGM,
		Title:               c.Title,
		ClanID:              c.ClanID,
		ClanCrestID:         s.Clan.CrestID,
		AllyID:              s.Clan.AllyID,
		MountType:           uint8(c.MountType),
		OperateType:         uint8(c.OperateType),
		CanCrystallize:      c.CanCrystallize,
		PKKills:             int32(c.PKKills),
		PvPKills:            int32(c.PvPKills),
		RecommendationsLeft: uint16(c.RecommendationsLeft),
		RecommendationsHave: uint16(c.RecommendationsHave),
		MaxCP:               statInt32(c.MaxCP),
		CurCP:               statInt32(c.CurrentCP),
		Running:             c.Running,
		PledgeClass:         int32(c.PledgeClass),
		Noble:               c.Noble,
		Hero:                c.Hero,
		NameColor:           c.NameColor,
		TitleColor:          c.TitleColor,
	}
	for i, pos := range paperdollWriteOrder {
		p.PaperdollObjectIDs[i] = paperdoll[pos].ObjectID
		p.PaperdollTemplateIDs[i] = paperdoll[pos].TemplateID
	}
	if c.Flying {
		p.FlyRunSpd, p.FlyWalkSpd = p.RunSpd, p.WalkSpd
	}
	return p
}

// FrameGMViewSkillInfo builds the game master's view of player's skills.
func FrameGMViewSkillInfo(player string, skills []SkillListEntry) wire.Frame {
	w := newWriter()
	layout.EncodeGMViewSkillInfo(w, layout.GMViewSkillInfo{Name: player, Skills: skills})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameGMViewQuestList builds the game master's view of player's quest log.
func FrameGMViewQuestList(player string, quests []QuestListEntry) wire.Frame {
	if _, err := wire.Uint16Count(len(quests)); err != nil {
		return wire.InvalidFrame(err)
	}
	w := newWriter()
	layout.EncodeGMViewQuestList(w, layout.GMViewQuestList{Name: player, Quests: quests})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameGMViewWarehouseWithdrawList builds the game master's view of a
// warehouse: owner names the player, or the leader of the clan, it belongs
// to. An item whose template is unknown is left out.
func FrameGMViewWarehouseWithdrawList(owner string, adena int32, items []*item.Instance, templates *item.Table) (wire.Frame, error) {
	if _, err := wire.Uint16Count(len(items)); err != nil {
		return wire.Frame{}, err
	}
	w := newWriter()
	countOffset := layout.EncodeGMViewWarehouseWithdrawListHead(w, owner, adena)
	var listed int
	var row layout.GMViewWarehouseItem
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
		fillGMViewWarehouseItem(&row, &st, tmpl)
		layout.EncodeGMViewWarehouseItem(w, &row)
	}
	w.PatchUint16(countOffset, uint16(listed))
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter), nil
}

// fillGMViewWarehouseItem sets row to the warehouse row of the item st.
func fillGMViewWarehouseItem(row *layout.GMViewWarehouseItem, st *item.InstanceState, tmpl *item.Template) {
	category, subCategory := tmpl.Category()
	*row = layout.GMViewWarehouseItem{
		Category:    uint16(category),
		ObjectID:    st.ObjectID,
		ItemID:      st.TemplateID,
		Count:       int32(st.Count),
		SubCategory: uint16(subCategory),
		CustomType1: uint16(st.CustomType1),
		Equipable:   tmpl.Equipable(),
	}
	if !row.Equipable {
		return
	}
	row.BodyPart = int32(tmpl.Slot)
	row.Enchant = uint16(st.EnchantLevel)
	if weapon := tmpl.Weapon; weapon != nil {
		row.SoulshotCount = uint16(weapon.SoulshotCount)
		row.SpiritshotCount = uint16(weapon.SpiritshotCount)
		if aug := st.Augmentation; aug != nil {
			row.Augmentation = aug.Attributes
		}
	}
}
