package npc

import sharednpc "github.com/fatal10110/acis_golang/shared/model/npc"

// The template types and their values live in shared/model/npc; these are
// them under the server's import path.
type (
	// Template is sharednpc.Template.
	Template = sharednpc.Template
	// Table is sharednpc.Table.
	Table = sharednpc.Table
	// PrivateEntry is sharednpc.PrivateEntry.
	PrivateEntry = sharednpc.PrivateEntry
	// PetData is sharednpc.PetData.
	PetData = sharednpc.PetData
	// PetLevelStats is sharednpc.PetLevelStats.
	PetLevelStats = sharednpc.PetLevelStats
	// TemplateSkills is sharednpc.TemplateSkills.
	TemplateSkills = sharednpc.TemplateSkills
	// AIParams is sharednpc.AIParams.
	AIParams = sharednpc.AIParams
	// Race is sharednpc.Race.
	Race = sharednpc.Race
	// SkillType is sharednpc.SkillType.
	SkillType = sharednpc.SkillType
	// InstanceKind is sharednpc.InstanceKind.
	InstanceKind = sharednpc.InstanceKind
)

// ErrNoTemplate is sharednpc.ErrNoTemplate.
var ErrNoTemplate = sharednpc.ErrNoTemplate

// NewTemplate is sharednpc.NewTemplate.
func NewTemplate(t Template, skills TemplateSkills) *Template {
	return sharednpc.NewTemplate(t, skills)
}

// NewTable is sharednpc.NewTable.
func NewTable(templates []*Template) *Table { return sharednpc.NewTable(templates) }

// ParseInstanceKind is sharednpc.ParseInstanceKind.
func ParseInstanceKind(name string) InstanceKind { return sharednpc.ParseInstanceKind(name) }

// ParseSkillType is sharednpc.ParseSkillType.
func ParseSkillType(name string) (SkillType, bool) { return sharednpc.ParseSkillType(name) }

// RaceBySecondarySkillID is sharednpc.RaceBySecondarySkillID.
func RaceBySecondarySkillID(skillID int) Race { return sharednpc.RaceBySecondarySkillID(skillID) }

// RaceByOrdinal is sharednpc.RaceByOrdinal.
func RaceByOrdinal(n int) (Race, bool) { return sharednpc.RaceByOrdinal(n) }

// RaceSkillID is sharednpc.RaceSkillID.
const RaceSkillID = sharednpc.RaceSkillID

// The races.
const (
	RaceDummy           = sharednpc.RaceDummy
	RaceUndead          = sharednpc.RaceUndead
	RaceMagicCreature   = sharednpc.RaceMagicCreature
	RaceBeast           = sharednpc.RaceBeast
	RaceAnimal          = sharednpc.RaceAnimal
	RacePlant           = sharednpc.RacePlant
	RaceHumanoid        = sharednpc.RaceHumanoid
	RaceSpirit          = sharednpc.RaceSpirit
	RaceAngel           = sharednpc.RaceAngel
	RaceDemon           = sharednpc.RaceDemon
	RaceDragon          = sharednpc.RaceDragon
	RaceGiant           = sharednpc.RaceGiant
	RaceBug             = sharednpc.RaceBug
	RaceFairy           = sharednpc.RaceFairy
	RaceHuman           = sharednpc.RaceHuman
	RaceElf             = sharednpc.RaceElf
	RaceDarkElf         = sharednpc.RaceDarkElf
	RaceOrc             = sharednpc.RaceOrc
	RaceDwarf           = sharednpc.RaceDwarf
	RaceOther           = sharednpc.RaceOther
	RaceNonLivingBeing  = sharednpc.RaceNonLivingBeing
	RaceSiegeWeapon     = sharednpc.RaceSiegeWeapon
	RaceDefendingArmy   = sharednpc.RaceDefendingArmy
	RaceMercenary       = sharednpc.RaceMercenary
	RaceUnknownCreature = sharednpc.RaceUnknownCreature
)

// The instance kinds.
const (
	KindUnknown               = sharednpc.KindUnknown
	KindAdventurer            = sharednpc.KindAdventurer
	KindAuctioneer            = sharednpc.KindAuctioneer
	KindBabyPet               = sharednpc.KindBabyPet
	KindCastleBlacksmith      = sharednpc.KindCastleBlacksmith
	KindCastleChamberlain     = sharednpc.KindCastleChamberlain
	KindCastleDoorman         = sharednpc.KindCastleDoorman
	KindCastleGatekeeper      = sharednpc.KindCastleGatekeeper
	KindCastleMagician        = sharednpc.KindCastleMagician
	KindCastleWarehouseKeeper = sharednpc.KindCastleWarehouseKeeper
	KindChest                 = sharednpc.KindChest
	KindChristmasTree         = sharednpc.KindChristmasTree
	KindClanHallDoorman       = sharednpc.KindClanHallDoorman
	KindClanHallManagerNpc    = sharednpc.KindClanHallManagerNpc
	KindClassMaster           = sharednpc.KindClassMaster
	KindCubic                 = sharednpc.KindCubic
	KindDawnPriest            = sharednpc.KindDawnPriest
	KindDerbyTrackManagerNpc  = sharednpc.KindDerbyTrackManagerNpc
	KindDoor                  = sharednpc.KindDoor
	KindDoorman               = sharednpc.KindDoorman
	KindDungeonGatekeeper     = sharednpc.KindDungeonGatekeeper
	KindDuskPriest            = sharednpc.KindDuskPriest
	KindEffectPoint           = sharednpc.KindEffectPoint
	KindFeedableBeast         = sharednpc.KindFeedableBeast
	KindFence                 = sharednpc.KindFence
	KindFestivalGuide         = sharednpc.KindFestivalGuide
	KindFestivalMonster       = sharednpc.KindFestivalMonster
	KindFisherman             = sharednpc.KindFisherman
	KindFlameTower            = sharednpc.KindFlameTower
	KindFolk                  = sharednpc.KindFolk
	KindFriendlyMonster       = sharednpc.KindFriendlyMonster
	KindGatekeeper            = sharednpc.KindGatekeeper
	KindGrandBoss             = sharednpc.KindGrandBoss
	KindGuard                 = sharednpc.KindGuard
	KindHalishaChest          = sharednpc.KindHalishaChest
	KindHolyThing             = sharednpc.KindHolyThing
	KindLifeTower             = sharednpc.KindLifeTower
	KindManorManagerNpc       = sharednpc.KindManorManagerNpc
	KindMercenaryManagerNpc   = sharednpc.KindMercenaryManagerNpc
	KindMerchant              = sharednpc.KindMerchant
	KindMonster               = sharednpc.KindMonster
	KindMutedFolk             = sharednpc.KindMutedFolk
	KindOlympiadManagerNpc    = sharednpc.KindOlympiadManagerNpc
	KindPet                   = sharednpc.KindPet
	KindRaidBoss              = sharednpc.KindRaidBoss
	KindSchemeBuffer          = sharednpc.KindSchemeBuffer
	KindServitor              = sharednpc.KindServitor
	KindSiegeFlag             = sharednpc.KindSiegeFlag
	KindSiegeGuard            = sharednpc.KindSiegeGuard
	KindSiegeNpc              = sharednpc.KindSiegeNpc
	KindSiegeSummon           = sharednpc.KindSiegeSummon
	KindSignsPriest           = sharednpc.KindSignsPriest
	KindStaticObject          = sharednpc.KindStaticObject
	KindSymbolMaker           = sharednpc.KindSymbolMaker
	KindTamedBeast            = sharednpc.KindTamedBeast
	KindTrainer               = sharednpc.KindTrainer
	KindVillageMaster         = sharednpc.KindVillageMaster
	KindVillageMasterDElf     = sharednpc.KindVillageMasterDElf
	KindVillageMasterDwarf    = sharednpc.KindVillageMasterDwarf
	KindVillageMasterFighter  = sharednpc.KindVillageMasterFighter
	KindVillageMasterMystic   = sharednpc.KindVillageMasterMystic
	KindVillageMasterOrc      = sharednpc.KindVillageMasterOrc
	KindVillageMasterPriest   = sharednpc.KindVillageMasterPriest
	KindWarehouseKeeper       = sharednpc.KindWarehouseKeeper
	KindWeddingManagerNpc     = sharednpc.KindWeddingManagerNpc
	KindWyvernManagerNpc      = sharednpc.KindWyvernManagerNpc
)

// The skill types.
const (
	SkillTypePassive                   = sharednpc.SkillTypePassive
	SkillTypeAfflictSkill1             = sharednpc.SkillTypeAfflictSkill1
	SkillTypeAfflictSkill2             = sharednpc.SkillTypeAfflictSkill2
	SkillTypeAfflictSkill3             = sharednpc.SkillTypeAfflictSkill3
	SkillTypeArrowDefenceMode          = sharednpc.SkillTypeArrowDefenceMode
	SkillTypeArrowNormalMode           = sharednpc.SkillTypeArrowNormalMode
	SkillTypeBigBodySkill              = sharednpc.SkillTypeBigBodySkill
	SkillTypeBomb                      = sharednpc.SkillTypeBomb
	SkillTypeBomber                    = sharednpc.SkillTypeBomber
	SkillTypeBuff                      = sharednpc.SkillTypeBuff
	SkillTypeBuff1                     = sharednpc.SkillTypeBuff1
	SkillTypeBuff2                     = sharednpc.SkillTypeBuff2
	SkillTypeBuff3                     = sharednpc.SkillTypeBuff3
	SkillTypeBuff4                     = sharednpc.SkillTypeBuff4
	SkillTypeBuff5                     = sharednpc.SkillTypeBuff5
	SkillTypeBuff6                     = sharednpc.SkillTypeBuff6
	SkillTypeBuffUltimateShield        = sharednpc.SkillTypeBuffUltimateShield
	SkillTypeCancel                    = sharednpc.SkillTypeCancel
	SkillTypeCancelMagic               = sharednpc.SkillTypeCancelMagic
	SkillTypeCaptureCancelA            = sharednpc.SkillTypeCaptureCancelA
	SkillTypeCaptureCancelB            = sharednpc.SkillTypeCaptureCancelB
	SkillTypeCaptureCancelC            = sharednpc.SkillTypeCaptureCancelC
	SkillTypeCaptureCancelAll          = sharednpc.SkillTypeCaptureCancelAll
	SkillTypeCheckMagic                = sharednpc.SkillTypeCheckMagic
	SkillTypeCheckMagic1               = sharednpc.SkillTypeCheckMagic1
	SkillTypeCheckMagic2               = sharednpc.SkillTypeCheckMagic2
	SkillTypeCheckSkill1               = sharednpc.SkillTypeCheckSkill1
	SkillTypeCheckSkill2               = sharednpc.SkillTypeCheckSkill2
	SkillTypeClanBuf1                  = sharednpc.SkillTypeClanBuf1
	SkillTypeClanBuff1                 = sharednpc.SkillTypeClanBuff1
	SkillTypeClearCorpse               = sharednpc.SkillTypeClearCorpse
	SkillTypeCrazyMode                 = sharednpc.SkillTypeCrazyMode
	SkillTypeDDMagic                   = sharednpc.SkillTypeDDMagic
	SkillTypeDDMagic1                  = sharednpc.SkillTypeDDMagic1
	SkillTypeDDMagic2                  = sharednpc.SkillTypeDDMagic2
	SkillTypeDDMagic3                  = sharednpc.SkillTypeDDMagic3
	SkillTypeDDMagicSlow               = sharednpc.SkillTypeDDMagicSlow
	SkillTypeDDMagicA                  = sharednpc.SkillTypeDDMagicA
	SkillTypeDDPhysic1                 = sharednpc.SkillTypeDDPhysic1
	SkillTypeDDPhysic2                 = sharednpc.SkillTypeDDPhysic2
	SkillTypeDDPhysic3                 = sharednpc.SkillTypeDDPhysic3
	SkillTypeDebuff                    = sharednpc.SkillTypeDebuff
	SkillTypeDebuffA                   = sharednpc.SkillTypeDebuffA
	SkillTypeDefenceMode               = sharednpc.SkillTypeDefenceMode
	SkillTypeDebuff1                   = sharednpc.SkillTypeDebuff1
	SkillTypeDebuff1Cancel             = sharednpc.SkillTypeDebuff1Cancel
	SkillTypeDebuff2                   = sharednpc.SkillTypeDebuff2
	SkillTypeDebuff2Cancel             = sharednpc.SkillTypeDebuff2Cancel
	SkillTypeDebuff3                   = sharednpc.SkillTypeDebuff3
	SkillTypeDebuffCancel              = sharednpc.SkillTypeDebuffCancel
	SkillTypeDispell                   = sharednpc.SkillTypeDispell
	SkillTypeDebuff4                   = sharednpc.SkillTypeDebuff4
	SkillTypeDebuff5                   = sharednpc.SkillTypeDebuff5
	SkillTypeEffectSkill               = sharednpc.SkillTypeEffectSkill
	SkillTypeEffectSkill2              = sharednpc.SkillTypeEffectSkill2
	SkillTypeFury                      = sharednpc.SkillTypeFury
	SkillTypeHeal                      = sharednpc.SkillTypeHeal
	SkillTypeHeal1                     = sharednpc.SkillTypeHeal1
	SkillTypeHeal2                     = sharednpc.SkillTypeHeal2
	SkillTypeHealMagic                 = sharednpc.SkillTypeHealMagic
	SkillTypeHealMagicA                = sharednpc.SkillTypeHealMagicA
	SkillTypeHeroSkill                 = sharednpc.SkillTypeHeroSkill
	SkillTypeHoldMagic                 = sharednpc.SkillTypeHoldMagic
	SkillTypeLongRangeDDMagic1         = sharednpc.SkillTypeLongRangeDDMagic1
	SkillTypeLongRangePhysicalSpecial  = sharednpc.SkillTypeLongRangePhysicalSpecial
	SkillTypeLongRangePhysicalSpecialA = sharednpc.SkillTypeLongRangePhysicalSpecialA
	SkillTypeMagicHeal                 = sharednpc.SkillTypeMagicHeal
	SkillTypeMagicSleep                = sharednpc.SkillTypeMagicSleep
	SkillTypeMobHate                   = sharednpc.SkillTypeMobHate
	SkillTypeNormalBodySkill           = sharednpc.SkillTypeNormalBodySkill
	SkillTypePhysicalSpecial           = sharednpc.SkillTypePhysicalSpecial
	SkillTypePhysicalSpecial1          = sharednpc.SkillTypePhysicalSpecial1
	SkillTypePhysicalSpecial2          = sharednpc.SkillTypePhysicalSpecial2
	SkillTypePhysicalSpecial3          = sharednpc.SkillTypePhysicalSpecial3
	SkillTypePhysicalSpecialRange      = sharednpc.SkillTypePhysicalSpecialRange
	SkillTypePhysicalSpecialA          = sharednpc.SkillTypePhysicalSpecialA
	SkillTypePhysicalSpecialB          = sharednpc.SkillTypePhysicalSpecialB
	SkillTypeRangeBuff                 = sharednpc.SkillTypeRangeBuff
	SkillTypeRangeDD                   = sharednpc.SkillTypeRangeDD
	SkillTypeRangeDDMagic1             = sharednpc.SkillTypeRangeDDMagic1
	SkillTypeRangeDDMagicA             = sharednpc.SkillTypeRangeDDMagicA
	SkillTypeRangeDebuff               = sharednpc.SkillTypeRangeDebuff
	SkillTypeRangeHoldA                = sharednpc.SkillTypeRangeHoldA
	SkillTypeRangePhysicalSpecial      = sharednpc.SkillTypeRangePhysicalSpecial
	SkillTypeSelfBuff                  = sharednpc.SkillTypeSelfBuff
	SkillTypeSelfBuff1                 = sharednpc.SkillTypeSelfBuff1
	SkillTypeSelfBuff2                 = sharednpc.SkillTypeSelfBuff2
	SkillTypeSelfBuff3                 = sharednpc.SkillTypeSelfBuff3
	SkillTypeSelfBuff4                 = sharednpc.SkillTypeSelfBuff4
	SkillTypeSelfBuffA                 = sharednpc.SkillTypeSelfBuffA
	SkillTypeSelfDebuff1               = sharednpc.SkillTypeSelfDebuff1
	SkillTypeSelfDebuff2               = sharednpc.SkillTypeSelfDebuff2
	SkillTypeSelfDebuff3               = sharednpc.SkillTypeSelfDebuff3
	SkillTypeSelfExplosion             = sharednpc.SkillTypeSelfExplosion
	SkillTypeSelfMagicHeal             = sharednpc.SkillTypeSelfMagicHeal
	SkillTypeSelfRangeBuff             = sharednpc.SkillTypeSelfRangeBuff
	SkillTypeSelfRangeBuff1            = sharednpc.SkillTypeSelfRangeBuff1
	SkillTypeSelfRangeBuffA            = sharednpc.SkillTypeSelfRangeBuffA
	SkillTypeSelfRangeCancelA          = sharednpc.SkillTypeSelfRangeCancelA
	SkillTypeSelfRangeCancelA1         = sharednpc.SkillTypeSelfRangeCancelA1
	SkillTypeSelfRangeCancelA2         = sharednpc.SkillTypeSelfRangeCancelA2
	SkillTypeSelfRangeDDMagic          = sharednpc.SkillTypeSelfRangeDDMagic
	SkillTypeSelfRangeDDMagic1         = sharednpc.SkillTypeSelfRangeDDMagic1
	SkillTypeSelfRangeDDMagic2         = sharednpc.SkillTypeSelfRangeDDMagic2
	SkillTypeSelfRangeDDMagic3         = sharednpc.SkillTypeSelfRangeDDMagic3
	SkillTypeSelfRangeDebuff           = sharednpc.SkillTypeSelfRangeDebuff
	SkillTypeSelfRangeDebuff1          = sharednpc.SkillTypeSelfRangeDebuff1
	SkillTypeSelfRangeDebuffAnotherA   = sharednpc.SkillTypeSelfRangeDebuffAnotherA
	SkillTypeSelfRangeDebuffA          = sharednpc.SkillTypeSelfRangeDebuffA
	SkillTypeSelfRangePhysicalSpecial  = sharednpc.SkillTypeSelfRangePhysicalSpecial
	SkillTypeSelfRangePhysicalSpecialA = sharednpc.SkillTypeSelfRangePhysicalSpecialA
	SkillTypeSetCurse                  = sharednpc.SkillTypeSetCurse
	SkillTypeSkill01ID                 = sharednpc.SkillTypeSkill01ID
	SkillTypeSkill02ID                 = sharednpc.SkillTypeSkill02ID
	SkillTypeSkill03ID                 = sharednpc.SkillTypeSkill03ID
	SkillTypeSkill04ID                 = sharednpc.SkillTypeSkill04ID
	SkillTypeSkill05ID                 = sharednpc.SkillTypeSkill05ID
	SkillTypeSkill06ID                 = sharednpc.SkillTypeSkill06ID
	SkillTypeSleepMagic                = sharednpc.SkillTypeSleepMagic
	SkillTypeSpecialAttack             = sharednpc.SkillTypeSpecialAttack
	SkillTypeSpecialSkill              = sharednpc.SkillTypeSpecialSkill
	SkillTypeStatusEffect              = sharednpc.SkillTypeStatusEffect
	SkillTypeSummonEffect              = sharednpc.SkillTypeSummonEffect
	SkillTypeSummonHeal1               = sharednpc.SkillTypeSummonHeal1
	SkillTypeSummonHeal2               = sharednpc.SkillTypeSummonHeal2
	SkillTypeSummonMagic               = sharednpc.SkillTypeSummonMagic
	SkillTypeSummonMode                = sharednpc.SkillTypeSummonMode
	SkillTypeTeleportEffect            = sharednpc.SkillTypeTeleportEffect
	SkillTypeWeakModeFalse             = sharednpc.SkillTypeWeakModeFalse
	SkillTypeWeakModeTrue              = sharednpc.SkillTypeWeakModeTrue
	SkillTypeWClanBuff                 = sharednpc.SkillTypeWClanBuff
	SkillTypeWFiendArcher              = sharednpc.SkillTypeWFiendArcher
	SkillTypeWLongRangeDDMagic         = sharednpc.SkillTypeWLongRangeDDMagic
	SkillTypeWLongRangeDDMagic1        = sharednpc.SkillTypeWLongRangeDDMagic1
	SkillTypeWLongRangeDDMagic2        = sharednpc.SkillTypeWLongRangeDDMagic2
	SkillTypeWMiddleRangeDDMagic       = sharednpc.SkillTypeWMiddleRangeDDMagic
	SkillTypeWRangeDebuff              = sharednpc.SkillTypeWRangeDebuff
	SkillTypeWRangeHeal                = sharednpc.SkillTypeWRangeHeal
	SkillTypeWSelfRangeDDMagic         = sharednpc.SkillTypeWSelfRangeDDMagic
	SkillTypeWSelfRangeDebuff          = sharednpc.SkillTypeWSelfRangeDebuff
	SkillTypeWShortRangeDDMagic        = sharednpc.SkillTypeWShortRangeDDMagic
)
