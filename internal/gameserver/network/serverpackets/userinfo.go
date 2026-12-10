package serverpackets

import (
	"math"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/playerinfo"
	"github.com/fatal10110/acis_golang/shared/model/item"
	"github.com/fatal10110/acis_golang/shared/model/skill"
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

// userInfoBonusSlots is the bonus-slot field every character reports: a
// character always holds a weapon, its class's fists when the right hand is
// empty, so the field never takes its no-weapon value.
const userInfoBonusSlots = 40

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
	w := newFrameWriter(OpcodeUserInfo)
	if err := writeUserInfo(w, s); err != nil {
		releaseFrameWriter(w)
		return wire.InvalidFrame(err)
	}
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

func writeUserInfo(w *wire.Writer, s UserInfoSnapshot) error {
	u := s.Player
	paperdoll := item.Paperdoll(s.Items)

	w.WriteInt32(int32(u.X))
	w.WriteInt32(int32(u.Y))
	w.WriteInt32(int32(u.Z))
	w.WriteInt32(int32(u.Heading))
	w.WriteInt32(u.ObjectID)
	if u.Morphed {
		w.WriteString(u.MorphName)
	} else {
		w.WriteString(u.Name)
	}
	w.WriteInt32(int32(u.Race))
	w.WriteInt32(int32(u.Sex))
	w.WriteInt32(int32(u.VisibleClassID))
	w.WriteInt32(int32(u.Level))
	w.WriteInt64(u.Exp)
	w.WriteInt32(int32(u.STR))
	w.WriteInt32(int32(u.DEX))
	w.WriteInt32(int32(u.CON))
	w.WriteInt32(int32(u.INT))
	w.WriteInt32(int32(u.WIT))
	w.WriteInt32(int32(u.MEN))
	w.WriteInt32(statInt32(u.MaxHP))
	w.WriteInt32(statInt32(u.CurrentHP))
	w.WriteInt32(statInt32(u.MaxMP))
	w.WriteInt32(statInt32(u.CurrentMP))
	w.WriteInt32(int32(u.SP))
	w.WriteInt32(clampInt32(u.CurrentWeight))
	w.WriteInt32(clampInt32(u.WeightLimit))
	w.WriteInt32(userInfoBonusSlots)

	for _, pos := range paperdollWriteOrder {
		w.WriteInt32(paperdoll[pos].ObjectID)
	}
	for _, pos := range paperdollWriteOrder {
		w.WriteInt32(paperdoll[pos].TemplateID)
	}

	// Per-slot augmentation option pairs: always empty except the two
	// weapon-hand slots, since only a weapon can be augmented.
	for i := 0; i < 14; i++ {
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

	attackSpeed := int32(u.PAtkSpd)
	w.WriteInt32(statInt32(u.PAtk))
	w.WriteInt32(attackSpeed)
	w.WriteInt32(statInt32(u.PDef))
	w.WriteInt32(int32(u.Evasion))
	w.WriteInt32(int32(u.Accuracy))
	w.WriteInt32(int32(u.CriticalRate))
	w.WriteInt32(statInt32(u.MAtk))
	w.WriteInt32(int32(u.MAtkSpd))
	w.WriteInt32(attackSpeed)
	w.WriteInt32(statInt32(u.MDef))
	w.WriteInt32(int32(u.PvPFlag))
	w.WriteInt32(int32(u.Karma))

	runSpd := int32(u.RunSpd)
	walkSpd := int32(u.WalkSpd)
	swimSpd := int32(u.SwimSpd)
	w.WriteInt32(runSpd)
	w.WriteInt32(walkSpd)
	w.WriteInt32(swimSpd)
	w.WriteInt32(swimSpd)
	w.WriteInt32(0)
	w.WriteInt32(0)
	if u.Flying {
		w.WriteInt32(runSpd)
		w.WriteInt32(walkSpd)
	} else {
		w.WriteInt32(0)
		w.WriteInt32(0)
	}

	w.WriteFloat64(float64(u.MoveMultiplier))
	w.WriteFloat64(float64(u.AtkSpdMultiplier))
	w.WriteFloat64(u.CollisionRadius)
	w.WriteFloat64(u.CollisionHeight)

	w.WriteInt32(int32(u.HairStyle))
	w.WriteInt32(int32(u.HairColor))
	w.WriteInt32(int32(u.Face))
	w.WriteInt32(boolInt32(s.IsGM))

	if u.Morphed {
		w.WriteString(polymorphTitle)
	} else {
		w.WriteString(u.Title)
	}

	w.WriteInt32(u.ClanID)
	w.WriteInt32(s.Clan.CrestID)
	w.WriteInt32(s.Clan.AllyID)
	w.WriteInt32(s.Clan.AllyCrestID)
	w.WriteInt32(userInfoRelation(s.Clan.Leader, u))
	w.WriteUint8(uint8(u.MountType))
	w.WriteUint8(uint8(u.OperateType))
	w.WriteUint8(boolUint8(u.CanCrystallize))

	w.WriteInt32(int32(u.PKKills))
	w.WriteInt32(int32(u.PvPKills))

	if err := writeCubicIDs(w, u.CubicIDs); err != nil {
		return err
	}

	w.WriteUint8(boolUint8(u.PartyRoom > 0))
	abnormal := int32(u.AbnormalEffect)
	if s.IsGM && u.Invisible {
		// An invisible game master sees itself drawn in stealth.
		abnormal |= int32(skill.AbnormalStealth)
	}
	w.WriteInt32(abnormal)
	w.WriteUint8(0)
	w.WriteInt32(s.Clan.Privileges)
	w.WriteUint16(uint16(u.RecommendationsLeft))
	w.WriteUint16(uint16(u.RecommendationsHave))
	if u.MountNPCID > 0 {
		w.WriteInt32(u.MountNPCID + mountNpcIdOffset)
	} else {
		w.WriteInt32(0)
	}
	w.WriteUint16(uint16(u.InventoryLimit))
	w.WriteInt32(int32(u.ClassID))
	w.WriteInt32(0)
	w.WriteInt32(statInt32(u.MaxCP))
	w.WriteInt32(statInt32(u.CurrentCP))
	w.WriteUint8(uint8(enchantEffect(u.MountType, paperdoll)))
	if s.SpawnProtectedTeam {
		w.WriteUint8(teamBlue)
	} else {
		w.WriteUint8(uint8(u.DuelTeam))
	}
	w.WriteInt32(s.Clan.CrestLargeID)
	w.WriteUint8(boolUint8(u.Noble))
	w.WriteUint8(boolUint8(u.Hero || s.HeroAura))
	w.WriteUint8(boolUint8(u.Fishing))
	w.WriteInt32(int32(u.BaitX))
	w.WriteInt32(int32(u.BaitY))
	w.WriteInt32(int32(u.BaitZ))
	w.WriteInt32(u.NameColor)
	w.WriteUint8(boolUint8(u.Running))
	w.WriteInt32(int32(u.PledgeClass))
	w.WriteInt32(s.Clan.PledgeType)
	w.WriteInt32(u.TitleColor)
	w.WriteInt32(u.CursedWeaponStage)
	return nil
}

// writeCubicIDs writes a player's active cubics: their count, then each id.
func writeCubicIDs(w *wire.Writer, ids []int) error {
	count, err := wire.Uint16Count(len(ids))
	if err != nil {
		return err
	}
	w.WriteUint16(count)
	for _, id := range ids {
		w.WriteUint16(uint16(id))
	}
	return nil
}
