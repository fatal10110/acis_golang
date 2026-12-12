package serverpackets

import (
	"math"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/playerinfo"
	"github.com/fatal10110/acis_golang/shared/model/item"
	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/fatal10110/acis_golang/shared/model/skill"
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

func clampInt32(value int) int32 {
	if value > math.MaxInt32 {
		return math.MaxInt32
	}
	if value < math.MinInt32 {
		return math.MinInt32
	}
	return int32(value)
}

// statInt32 narrows a live stat value to its wire int the way the client
// status fields expect: truncated toward zero, saturating at the int32 range,
// and 0 for NaN.
func statInt32(value float64) int32 {
	switch {
	case value != value:
		return 0
	case value >= math.MaxInt32:
		return math.MaxInt32
	case value <= math.MinInt32:
		return math.MinInt32
	}
	return int32(value)
}

// OpcodeUserInfo is the wire opcode for UserInfo, the full self-status
// packet sent on world entry and after any change to a character's own
// visible state.
const OpcodeUserInfo = opcode.GameServerUserInfo

// mountNpcIdOffset is added to a mounted character's mount npc id so the
// client can distinguish the mount field's id space from regular npc ids;
// an unmounted character reports 0.
const mountNpcIdOffset = 1000000

// teamBlue is the blue team's wire id, the team byte shown while spawn
// protection holds.
const teamBlue = wireconst.TeamBlue

// UserInfoSnapshot is everything UserInfo needs about one character at the
// moment of encoding. Player holds the character's live values read when
// the snapshot is filled, so gear, buffs, level and passives all reach the
// status window.
type UserInfoSnapshot struct {
	Player playerinfo.User
	Items  []*item.Instance
	// IsGM is the accessLevels.xml isGM flag for the character's access
	// level, not merely AccessLevel > 0.
	IsGM bool
	// SpawnProtectedTeam reports the team byte the client sees while spawn
	// protection is active: the blue team (teamBlue) when spawn protection
	// is enabled and currently held, the character's duel team otherwise.
	SpawnProtectedTeam bool
	// Clan is the character's clan as the status window shows it; zero
	// when clanless.
	Clan ClanFields
	// HeroAura shows the hero aura on a character that is no hero: a game
	// master while GMHeroAura is set.
	HeroAura bool
}

// ClanFields is the clan part of a player's UserInfo and CharInfo.
type ClanFields struct {
	CrestID      int32
	CrestLargeID int32
	AllyID       int32
	AllyCrestID  int32
	// Leader sets the clan-leader relation bit in UserInfo.
	Leader bool
	// Privileges is the member's privilege mask, UserInfo only.
	Privileges int32
	PledgeType int32
}

// UserInfo's relation bits: a clan leader's, then a siege attacker's and a
// siege defender's.
const (
	clanLeaderRelation    = wireconst.UserInfoRelationClanLeader
	siegeAttackerRelation = wireconst.UserInfoRelationSiegeAttacker
	siegeDefenderRelation = wireconst.UserInfoRelationSiegeDefender
)

// userInfoRelation is UserInfo's relation field: the clan leader bit and
// the bits of the siege side.
func userInfoRelation(leader bool, u playerinfo.User) int32 {
	var relation int32
	if leader {
		relation = clanLeaderRelation
	}
	switch {
	case u.SiegeAttacker:
		relation |= siegeAttackerRelation
	case u.SiegeDefender:
		relation |= siegeDefenderRelation
	}
	return relation
}

// FrameUserInfo builds the UserInfo packet for s as an owned frame.
func FrameUserInfo(s UserInfoSnapshot) wire.Frame {
	if _, err := wire.Uint16Count(len(s.Player.CubicIDs)); err != nil {
		return wire.InvalidFrame(err)
	}
	w := newWriter()
	var p layout.UserInfo
	fillUserInfo(&p, &s)
	layout.EncodeUserInfo(w, &p)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// fillUserInfo sets p, which is zero, to the wire fields of s. It assigns in
// place, one field at a time: the packet is large and built often, and a
// composite literal would copy it.
func fillUserInfo(p *layout.UserInfo, s *UserInfoSnapshot) {
	u := s.Player
	paperdoll := item.Paperdoll(s.Items)
	p.At = location.Location{X: u.X, Y: u.Y, Z: u.Z}
	p.Heading = int32(u.Heading)
	p.ObjectID = u.ObjectID
	p.Name = u.Name
	p.Race = int32(u.Race)
	p.Sex = int32(u.Sex)
	p.VisibleClassID = int32(u.VisibleClassID)
	p.Level = int32(u.Level)
	p.Exp = u.Exp
	p.STR = int32(u.STR)
	p.DEX = int32(u.DEX)
	p.CON = int32(u.CON)
	p.INT = int32(u.INT)
	p.WIT = int32(u.WIT)
	p.MEN = int32(u.MEN)
	p.MaxHP = statInt32(u.MaxHP)
	p.CurHP = statInt32(u.CurrentHP)
	p.MaxMP = statInt32(u.MaxMP)
	p.CurMP = statInt32(u.CurrentMP)
	p.SP = int32(u.SP)
	p.CurrentWeight = clampInt32(u.CurrentWeight)
	p.WeightLimit = clampInt32(u.WeightLimit)

	p.RightHandAugmentation = paperdoll[rhandPaperdollIndex].AugmentationID
	p.LeftHandAugmentation = paperdoll[lhandPaperdollIndex].AugmentationID

	p.PAtk = statInt32(u.PAtk)
	p.PAtkSpd = int32(u.PAtkSpd)
	p.PDef = statInt32(u.PDef)
	p.Evasion = int32(u.Evasion)
	p.Accuracy = int32(u.Accuracy)
	p.CriticalRate = int32(u.CriticalRate)
	p.MAtk = statInt32(u.MAtk)
	p.MAtkSpd = int32(u.MAtkSpd)
	p.MDef = statInt32(u.MDef)
	p.PvPFlag = int32(u.PvPFlag)
	p.Karma = int32(u.Karma)
	p.RunSpd = int32(u.RunSpd)
	p.WalkSpd = int32(u.WalkSpd)
	p.SwimSpd = int32(u.SwimSpd)

	p.MoveMultiplier = float64(u.MoveMultiplier)
	p.AtkSpdMultiplier = float64(u.AtkSpdMultiplier)
	p.CollisionRadius = u.CollisionRadius
	p.CollisionHeight = u.CollisionHeight

	p.HairStyle = int32(u.HairStyle)
	p.HairColor = int32(u.HairColor)
	p.Face = int32(u.Face)
	p.IsGM = s.IsGM
	p.Title = u.Title
	p.ClanID = u.ClanID
	p.ClanCrestID = s.Clan.CrestID
	p.AllyID = s.Clan.AllyID
	p.AllyCrestID = s.Clan.AllyCrestID
	p.Relation = userInfoRelation(s.Clan.Leader, u)
	p.MountType = uint8(u.MountType)
	p.OperateType = uint8(u.OperateType)
	p.CanCrystallize = u.CanCrystallize
	p.PKKills = int32(u.PKKills)
	p.PvPKills = int32(u.PvPKills)
	p.CubicIDs = u.CubicIDs
	p.PartyRoom = u.PartyRoom > 0
	p.AbnormalEffect = int32(u.AbnormalEffect)
	p.ClanPrivileges = s.Clan.Privileges
	p.RecommendationsLeft = uint16(u.RecommendationsLeft)
	p.RecommendationsHave = uint16(u.RecommendationsHave)
	p.InventoryLimit = uint16(u.InventoryLimit)
	p.ClassID = int32(u.ClassID)
	p.MaxCP = statInt32(u.MaxCP)
	p.CurCP = statInt32(u.CurrentCP)
	p.EnchantEffect = uint8(enchantEffect(u.MountType, paperdoll))
	p.Team = uint8(u.DuelTeam)
	p.ClanCrestLargeID = s.Clan.CrestLargeID
	p.Noble = u.Noble
	p.Hero = u.Hero || s.HeroAura
	p.Fishing = u.Fishing
	p.Bait = location.Location{X: u.BaitX, Y: u.BaitY, Z: u.BaitZ}
	p.NameColor = u.NameColor
	p.Running = u.Running
	p.PledgeClass = int32(u.PledgeClass)
	p.PledgeType = s.Clan.PledgeType
	p.TitleColor = u.TitleColor
	p.CursedWeaponStage = u.CursedWeaponStage
	for i, pos := range paperdollWriteOrder {
		p.PaperdollObjectIDs[i] = paperdoll[pos].ObjectID
		p.PaperdollTemplateIDs[i] = paperdoll[pos].TemplateID
	}
	if u.Morphed {
		p.Name, p.Title = u.MorphName, polymorphTitle
	}
	if u.Flying {
		p.FlyRunSpd, p.FlyWalkSpd = p.RunSpd, p.WalkSpd
	}
	if s.IsGM && u.Invisible {
		// An invisible game master sees itself drawn in stealth.
		p.AbnormalEffect |= int32(skill.AbnormalStealth)
	}
	if u.MountNPCID > 0 {
		p.MountNPCID = u.MountNPCID + mountNpcIdOffset
	}
	if s.SpawnProtectedTeam {
		p.Team = teamBlue
	}
}
