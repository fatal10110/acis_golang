package serverpackets

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/playerinfo"
	"github.com/fatal10110/acis_golang/shared/model/item"
	"github.com/fatal10110/acis_golang/shared/model/skill"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeCharInfo is the wire opcode for a visible player other than self.
const OpcodeCharInfo = opcode.GameServerCharInfo

var charInfoPaperdollOrder = [...]int{16, 6, 7, 8, 9, 10, 11, 12, 13, 7, 15, 14}

// CharInfoSnapshot is everything CharInfo needs for one visible player.
type CharInfoSnapshot struct {
	Player playerinfo.Char
	Items  []*item.Instance
	// Clan is the player's clan as others see it; Leader and Privileges are
	// not shown.
	Clan ClanFields
	// Hidden tells the viewer to draw the player invisible: it is invisible
	// and the viewer is no game master.
	Hidden bool
	// Revealed shows an invisible player to a viewer who is a game
	// master: drawn in stealth under the title "Invisible".
	Revealed bool
	// HeroAura shows the hero aura on a player who is no hero: a game
	// master while GMHeroAura is set.
	HeroAura bool
	// SpawnProtectedTeam shows the player in the blue team (teamBlue) in
	// place of its duel team: spawn protection is active and a protection
	// window is configured.
	SpawnProtectedTeam bool
}

// FrameCharInfo builds a CharInfo packet for a visible player.
func FrameCharInfo(s CharInfoSnapshot) wire.Frame {
	w := newFrameWriter(OpcodeCharInfo)
	if err := writeCharInfo(w, s); err != nil {
		releaseFrameWriter(w)
		return wire.InvalidFrame(err)
	}
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

func writeCharInfo(w *wire.Writer, s CharInfoSnapshot) error {
	c := s.Player
	paperdoll := item.Paperdoll(s.Items)

	w.WriteInt32(int32(c.X))
	w.WriteInt32(int32(c.Y))
	w.WriteInt32(int32(c.Z))
	w.WriteInt32(c.BoatObjectID)
	w.WriteInt32(c.ObjectID)
	w.WriteString(c.Name)
	w.WriteInt32(int32(c.Race))
	w.WriteInt32(int32(c.Sex))
	w.WriteInt32(int32(c.VisibleClassID))

	for _, pos := range charInfoPaperdollOrder {
		w.WriteInt32(paperdoll[pos].TemplateID)
	}

	for i := 0; i < 4; i++ {
		w.WriteUint16(0)
	}
	w.WriteInt32(paperdoll[rhandPaperdollIndex].AugmentationID)
	for i := 0; i < 12; i++ {
		w.WriteUint16(0)
	}
	w.WriteInt32(paperdoll[lhandPaperdollIndex].AugmentationID)
	for i := 0; i < 4; i++ {
		w.WriteUint16(0)
	}

	w.WriteInt32(int32(c.PvPFlag))
	w.WriteInt32(int32(c.Karma))
	w.WriteInt32(int32(c.MAtkSpd))
	w.WriteInt32(int32(c.PAtkSpd))
	w.WriteInt32(int32(c.PvPFlag))
	w.WriteInt32(int32(c.Karma))

	runSpd := int32(c.RunSpd)
	walkSpd := int32(c.WalkSpd)
	swimSpd := int32(c.SwimSpd)
	w.WriteInt32(runSpd)
	w.WriteInt32(walkSpd)
	w.WriteInt32(swimSpd)
	w.WriteInt32(swimSpd)
	w.WriteInt32(runSpd)
	w.WriteInt32(walkSpd)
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
	title := c.Title
	abnormal := int32(c.AbnormalEffect)
	if s.Revealed {
		title = invisibleTitle
		abnormal |= int32(skill.AbnormalStealth)
	}
	w.WriteString(title)
	w.WriteInt32(c.ClanID)
	w.WriteInt32(s.Clan.CrestID)
	w.WriteInt32(s.Clan.AllyID)
	w.WriteInt32(s.Clan.AllyCrestID)
	w.WriteInt32(0) // relation flags
	w.WriteUint8(boolUint8(c.Standing))
	w.WriteUint8(boolUint8(c.Running))
	w.WriteUint8(boolUint8(c.InCombat))
	w.WriteUint8(boolUint8(c.AlikeDead))
	w.WriteUint8(boolUint8(s.Hidden))
	w.WriteUint8(uint8(c.MountType))
	w.WriteUint8(uint8(c.OperateType))
	if err := writeCubicIDs(w, c.CubicIDs); err != nil {
		return err
	}
	w.WriteUint8(boolUint8(c.PartyRoom > 0))
	w.WriteInt32(abnormal)
	w.WriteUint8(uint8(c.RecommendationsLeft))
	w.WriteUint16(uint16(c.RecommendationsHave))
	w.WriteInt32(int32(c.ClassID))
	w.WriteInt32(statInt32(c.MaxCP))
	w.WriteInt32(statInt32(c.CurrentCP))
	w.WriteUint8(uint8(enchantEffect(c.MountType, paperdoll)))
	if s.SpawnProtectedTeam {
		w.WriteUint8(teamBlue)
	} else {
		w.WriteUint8(uint8(c.DuelTeam))
	}
	w.WriteInt32(s.Clan.CrestLargeID)
	w.WriteUint8(boolUint8(c.Noble))
	w.WriteUint8(boolUint8(c.Hero || s.HeroAura))
	w.WriteUint8(boolUint8(c.Fishing))
	w.WriteInt32(int32(c.BaitX))
	w.WriteInt32(int32(c.BaitY))
	w.WriteInt32(int32(c.BaitZ))
	w.WriteInt32(c.NameColor)
	w.WriteInt32(int32(c.Heading))
	w.WriteInt32(int32(c.PledgeClass))
	w.WriteInt32(s.Clan.PledgeType)
	w.WriteInt32(c.TitleColor)
	w.WriteInt32(c.CursedWeaponStage)
	return nil
}

// invisibleTitle is the title a game master sees on an invisible player.
const invisibleTitle = "Invisible"

// enchantEffect is the enchant glow the client draws on a player: its weapon's
// enchant level up to maxDisplayedEnchant, none while mounted.
func enchantEffect(mountType int32, paperdoll [item.PaperdollSlots]item.PaperdollEntry) int {
	if mountType != 0 {
		return 0
	}
	return min(paperdoll[rhandPaperdollIndex].EnchantLevel, maxDisplayedEnchant)
}

func boolUint8(v bool) uint8 {
	return wire.BoolByte(v)
}
