package serverpackets

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/playerinfo"
	"github.com/fatal10110/acis_golang/shared/model/item"
	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/fatal10110/acis_golang/shared/model/skill"
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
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
	if _, err := wire.Uint16Count(len(s.Player.CubicIDs)); err != nil {
		return wire.InvalidFrame(err)
	}
	w := newWriter()
	var p layout.CharInfo
	fillCharInfo(&p, &s)
	layout.EncodeCharInfo(w, &p)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// fillCharInfo sets p, which is zero, to the wire fields of s. It assigns in
// place, one field at a time: the packet is large and built often, and a
// composite literal would copy it.
func fillCharInfo(p *layout.CharInfo, s *CharInfoSnapshot) {
	c := s.Player
	paperdoll := item.Paperdoll(s.Items)
	p.At = location.Location{X: c.X, Y: c.Y, Z: c.Z}
	p.BoatObjectID = c.BoatObjectID
	p.ObjectID = c.ObjectID
	p.Name = c.Name
	p.Race = int32(c.Race)
	p.Sex = int32(c.Sex)
	p.VisibleClassID = int32(c.VisibleClassID)

	p.RightHandAugmentation = paperdoll[rhandPaperdollIndex].AugmentationID
	p.LeftHandAugmentation = paperdoll[lhandPaperdollIndex].AugmentationID

	p.PvPFlag = int32(c.PvPFlag)
	p.Karma = int32(c.Karma)
	p.MAtkSpd = int32(c.MAtkSpd)
	p.PAtkSpd = int32(c.PAtkSpd)
	p.RunSpd = int32(c.RunSpd)
	p.WalkSpd = int32(c.WalkSpd)
	p.SwimSpd = int32(c.SwimSpd)

	p.MoveMultiplier = float64(c.MoveMultiplier)
	p.AtkSpdMultiplier = float64(c.AtkSpdMultiplier)
	p.CollisionRadius = c.CollisionRadius
	p.CollisionHeight = c.CollisionHeight

	p.HairStyle = int32(c.HairStyle)
	p.HairColor = int32(c.HairColor)
	p.Face = int32(c.Face)
	p.Title = c.Title
	p.ClanID = c.ClanID
	p.ClanCrestID = s.Clan.CrestID
	p.AllyID = s.Clan.AllyID
	p.AllyCrestID = s.Clan.AllyCrestID
	p.Standing = c.Standing
	p.Running = c.Running
	p.InCombat = c.InCombat
	p.AlikeDead = c.AlikeDead
	p.Hidden = s.Hidden
	p.MountType = uint8(c.MountType)
	p.OperateType = uint8(c.OperateType)
	p.CubicIDs = c.CubicIDs
	p.PartyRoom = c.PartyRoom > 0
	p.AbnormalEffect = int32(c.AbnormalEffect)
	p.RecommendationsLeft = uint8(c.RecommendationsLeft)
	p.RecommendationsHave = uint16(c.RecommendationsHave)
	p.ClassID = int32(c.ClassID)
	p.MaxCP = statInt32(c.MaxCP)
	p.CurCP = statInt32(c.CurrentCP)
	p.EnchantEffect = uint8(enchantEffect(c.MountType, paperdoll))
	p.Team = uint8(c.DuelTeam)
	p.ClanCrestLargeID = s.Clan.CrestLargeID
	p.Noble = c.Noble
	p.Hero = c.Hero || s.HeroAura
	p.Fishing = c.Fishing
	p.Bait = location.Location{X: c.BaitX, Y: c.BaitY, Z: c.BaitZ}
	p.NameColor = c.NameColor
	p.Heading = int32(c.Heading)
	p.PledgeClass = int32(c.PledgeClass)
	p.PledgeType = s.Clan.PledgeType
	p.TitleColor = c.TitleColor
	p.CursedWeaponStage = c.CursedWeaponStage
	for i, pos := range charInfoPaperdollOrder {
		p.PaperdollTemplateIDs[i] = paperdoll[pos].TemplateID
	}
	if c.Flying {
		p.FlyRunSpd, p.FlyWalkSpd = p.RunSpd, p.WalkSpd
	}
	if s.Revealed {
		p.Title = invisibleTitle
		p.AbnormalEffect |= int32(skill.AbnormalStealth)
	}
	if s.SpawnProtectedTeam {
		p.Team = teamBlue
	}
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
