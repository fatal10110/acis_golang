package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// Static system message ids used by focused packet helpers.
const (
	SystemMessageCannotMoveWhileSitting            = 31
	SystemMessageNotEnoughHP                       = 23
	SystemMessageNotEnoughMP                       = 24
	SystemMessageRejuvenatingHP                    = 25
	SystemMessageWelcomeToLineage                  = 34
	SystemMessagePreparationsPeriodBegun           = 1260
	SystemMessageCompetitionPeriodBegun            = 1261
	SystemMessageResultsPeriodBegun                = 1262
	SystemMessageValidationPeriodBegun             = 1263
	SystemMessageDeathPenaltyLevelS1Added          = 1916
	SystemMessageMasterCannotRes                   = 1511
	SystemMessageResHasAlreadyBeenProposed         = 1513
	SystemMessageCannotResMaster                   = 1514
	SystemMessageCannotResPet2                     = 1515
	SystemMessageCannotBeResurrectedDuringSiege    = 1053
	SystemMessageNoResurrectionWithoutBaseCamp     = 716
	SystemMessageTowerDestroyedNoResurrection      = 717
	SystemMessageDeathPenaltyLifted                = 1917
	SystemMessageUseS1                             = 46
	SystemMessageS1PreparedForReuse                = 48
	SystemMessageCannotUseOnYourself               = 51
	SystemMessageCannotSummonFromLocation          = 650  // no parameter
	SystemMessageS1EngagedInCombatCannotBeSummoned = 1843 // text parameter: the player's name
	SystemMessageS1DeadCannotBeSummoned            = 1844 // text parameter: the player's name
	SystemMessageS1InSummonBlockingArea            = 1895 // text parameter: the player's name
	SystemMessageS1AlreadySummoned                 = 1896 // text parameter: the player's name
	SystemMessageS1RequiredForSummoning            = 1897 // item-name parameter
	SystemMessageS1OperatingCannotBeSummoned       = 1898 // text parameter: the player's name
	SystemMessageTargetInSummonBlockingArea        = 1899 // no parameter
	SystemMessageCannotSummonOlympiadPlayers       = 1911 // no parameter
	SystemMessageSkillReadyToUseAgain              = 2015
	SystemMessageS1HasBeenActivated                = 2012
	SystemMessageEarnedS2S1S                       = 53
	SystemMessageEarnedItemS1                      = 54 // item-name parameter
	SystemMessageNothingInsideThat                 = 1669
	SystemMessageNothingHappened                   = 61
	SystemMessageS1SuccessfullyEnchanted           = 62
	SystemMessageS1S2SuccessfullyEnchanted         = 63
	SystemMessageEnchantmentFailedS1Evaporated     = 64
	SystemMessageEnchantmentFailedS1S2Evaporated   = 65
	SystemMessageTargetTooFar                      = 22
	SystemMessageCastingInterrupted                = 27
	SystemMessageFailedToPickupAdena               = 55
	SystemMessageFailedToPickupS1                  = 56
	SystemMessageFailedToPickupS2S1S               = 57
	SystemMessageS1CannotBeUsed                    = 113
	SystemMessageCannotLogoutWhileFighting         = 101
	SystemMessageCannotRestartWhileFighting        = 102
	SystemMessageNoLogoutHere                      = 778
	SystemMessageNoRestartHere                     = 779
	SystemMessageNotAuthorizedToDoThat             = 794
	SystemMessageS1Disarmed                        = 417
	SystemMessageS1Equipped                        = 49
	SystemMessageS1S2Equipped                      = 368
	SystemMessageEquipmentS1S2Removed              = 1064
	SystemMessageRequestS1ForTrade                 = 118
	SystemMessageS1DeniedTradeRequest              = 119
	SystemMessageBeginTradeWithS1                  = 120
	SystemMessageS1ConfirmedTrade                  = 121
	SystemMessageCannotAdjustItemsAfterConfirm     = 122
	SystemMessageTradeSuccessful                   = 123
	SystemMessageS1CanceledTrade                   = 124
	SystemMessageSlotsFull                         = 129
	SystemMessageOnceTradeConfirmedCannotMove      = 141
	SystemMessageAlreadyTrading                    = 142
	SystemMessageTargetIncorrect                   = 144
	SystemMessageTargetNotFound                    = 145
	SystemMessageInMessageRefusalMode              = 176
	SystemMessageCannotUseQuestItems               = 148
	SystemMessageCannotPickupOrUseItemTrading      = 149
	SystemMessageS1IsBusyTryLater                  = 153
	SystemMessageDrainHalfSuccessful               = 156
	SystemMessageResistedS1Drain                   = 157
	SystemMessageAttackFailed                      = 158
	SystemMessageResistedS1Magic                   = 159
	SystemMessageS1ResistedYourS2                  = 139
	SystemMessageS1PerformingCounterattack         = 1997
	SystemMessageCounteredS1Attack                 = 1998
	SystemMessageS1DodgesAttack                    = 1999
	SystemMessageAvoidedS1Attack                   = 42
	SystemMessageMissedTarget                      = 43
	SystemMessageYouDidS1Dmg                       = 35
	SystemMessageS1GaveYouS2Dmg                    = 36
	SystemMessageGivenS1DamageToTargetS2ToServitor = 1130
	SystemMessageCriticalHit                       = 44
	SystemMessageCriticalHitMagic                  = 1280
	SystemMessagePetHitForS1Damage                 = 1015
	SystemMessageCriticalHitByPet                  = 1017
	SystemMessageSummonGaveDamageS1                = 1026
	SystemMessageCriticalHitBySummonedMob          = 1028
	SystemMessageOpponentPetrified                 = 1432
	SystemMessageAttackWasBlocked                  = 1996
	SystemMessageS2MPHasBeenDrainedByS1            = 970
	SystemMessageYourOpponentsMPWasReducedByS1     = 1867
	SystemMessageGettingReadyToShootAnArrow        = 41
	SystemMessageLethalStrike                      = 1667
	SystemMessageLethalStrikeSuccessful            = 1668
	SystemMessageInvalidTarget                     = 109
	SystemMessageApplicantInformationIncorrect     = 12
	SystemMessageNpcServerNotOperating             = 1278
	SystemMessageSweeperFailedTargetNotSpoiled     = 343
	SystemMessageSweepNotAllowed                   = 683
	SystemMessageHarvestFailedSeedNotSown          = 893
	SystemMessageCorpseTooOldSkillNotUsed          = 1247
	SystemMessageCannotDiscardDistanceTooFar       = 151
	SystemMessageCannotDiscardThisItem             = 98
	SystemMessageCannotDestroyNumberIncorrect      = 163
	SystemMessageHeroWeaponsCantDestroyed          = 1845
	SystemMessagePetSummonedMayNotDestroyed        = 557
	SystemMessageItemMissingToLearnSkill           = 276
	SystemMessageLearnedSkill                      = 277
	SystemMessageNotEnoughSPToLearnSkill           = 278
	SystemMessageSelectItemToEnchant               = 303
	SystemMessageUnableToUnlockDoor                = 319
	SystemMessageFailedToUnlockDoor                = 320
	SystemMessageForceIncreasedToS1                = 323
	SystemMessageForceMaxLevelReached              = 324
	SystemMessageNotEnoughItems                    = 351
	SystemMessageS2S1Disappeared                   = 301 // item-name then item-number parameter
	SystemMessageS1Disappeared                     = 302 // item-name parameter
	SystemMessageYouNotEnoughAdena                 = 279
	SystemMessageS1DisappearedAdena                = 672 // number parameter
	SystemMessageInappropriateEnchantCondition     = 355
	SystemMessageOverHit                           = 361 // no parameter
	SystemMessageEnchantScrollCancelled            = 423
	SystemMessageWeightLimitExceeded               = 422
	SystemMessageCrystallizeLevelTooLow            = 562
	SystemMessageCannotTradeDiscardDropInShopMode  = 1065 // no parameter
	SystemMessageYouPickedUpS2S1                   = 29   // item-name then (item-)number parameter
	SystemMessageYouPickedUpS1                     = 30   // item-name parameter
	SystemMessageYouPickedUpAS1S2                  = 369  // number (enchant) then item-name parameter
	SystemMessageEarnedS1Adena                     = 52   // number parameter
	SystemMessageCubicSummoningFailed              = 568
	SystemMessagePetCannotSentBackDuringBattle     = 579
	SystemMessageDeadPetCannotBeReturned           = 589
	SystemMessageCannotGiveItemsToDeadPet          = 590
	SystemMessageStarvingPetHasLeft                = 593
	SystemMessageYouCannotRestoreHungryPets        = 594
	SystemMessageYourPetIsVeryHungry               = 595
	SystemMessageYourPetAteALittleButIsStillHungry = 596
	SystemMessageYourPetIsVeryHungryBeCareful      = 597
	SystemMessageOutOfFeedMountCanceled            = 1248
	SystemMessageOnlyRideWyvernFromStrider         = 1249
	SystemMessagePetTookS1BecauseHeWasHungry       = 1527
	SystemMessageItemNotForPets                    = 544
	SystemMessagePetCannotCarryMoreItems           = 545
	SystemMessagePetTooEncumbered                  = 546
	SystemMessageCantMoveTooEncumbered             = 555
	SystemMessageSummonAPet                        = 547
	SystemMessageSummonOnlyOne                     = 580
	SystemMessageYouCannotSummonInCombat           = 578
	SystemMessageCannotEquipPetItem                = 600
	SystemMessageNotCallPetFromThisLocation        = 604
	SystemMessageDoNotHaveFurtherSkillsToLearnS1   = 607
	SystemMessageNoMoreSkillsToLearn               = 750
	SystemMessageObserversCannotParticipate        = 781
	SystemMessagePetCannotUseItem                  = 972
	SystemMessagePetPickedS1                       = 1020 // item-name parameter
	SystemMessagePetPickedS2S1S                    = 1021 // item-name then item-number parameter
	SystemMessagePetPickedS1S2                     = 1022 // number (enchant) then item-name parameter
	SystemMessagePetPickedS1Adena                  = 1023 // item-number parameter
	SystemMessagePetPutOnS1                        = 1024
	SystemMessagePetTookOffS1                      = 1025
	SystemMessageItemCrystallized                  = 1258
	SystemMessageUseOfItemWillBeAuto               = 1433
	SystemMessageAutoUseOfItemCancelled            = 1434
	SystemMessageOnlyFishingSkillsNow              = 1448
	SystemMessageCannotDoWhileFishing2             = 1470
	SystemMessageCannotDoWhileFishing              = 1471
	SystemMessageItemCantBeEquippedForOlympiad     = 1507
	SystemMessageItemUnavailableForOlympiad        = 1508
	SystemMessageSkillUnavailableForOlympiad       = 1509
	SystemMessageBlessedEnchantFailed              = 1517
	SystemMessageCannotEquipItemDueToBadCondition  = 1518 // no parameter
	SystemMessageResurrectPetWithin20Minutes       = 1519 // no parameter
	SystemMessageServitorPassedAway                = 1520 // no parameter
	SystemMessageServitorHasVanished               = 1521 // no parameter
	SystemMessageAttentionS1PickedUpS2             = 1533
	SystemMessageAttentionS1PickedUpS2S3           = 1534
	SystemMessageAttentionS1PetPickedUpS2          = 1535
	SystemMessageAttentionS1PetPickedUpS2S3        = 1536
	SystemMessageItemsUnavailableForStore          = 1578
	SystemMessageCannotUseSkillsWithFormalWear     = 1604
	SystemMessageNoServitorCannotAutomateUse       = 1676
	SystemMessageCannotEnchantWhileStore           = 1688
	SystemMessageTradeAttemptFailed                = 1802
	SystemMessageExchangeHasEnded                  = 1266
	SystemMessagePetRefusingOrder                  = 1864
	SystemMessagePetTooHighToControl               = 1918
	SystemMessageSealOfStrifeForbidsSummoning      = 1925 // no parameter
	SystemMessageS1                                = 1987
	SystemMessageCreateLvlTooLowToRegister         = 404
	SystemMessageItemMixingFailed                  = 719
	SystemMessageRecipeAlreadyRegistered           = 840
	SystemMessageS1HasBeenDeleted                  = 848 // item-name parameter
	SystemMessageS1Added                           = 851 // item-name parameter
	SystemMessageCantAlterRecipeBookWhileCrafting  = 853
	SystemMessageMissingS2S1ToCreate               = 854 // item-name then item-number parameter
	SystemMessageUpToS1RecipesCanRegister          = 894 // number parameter
	SystemMessageCantRegisterNoAbilityToCraft      = 1061
	SystemMessageNoRecipeBookWhileCasting          = 1124
	SystemMessageCannotCreateWhileTrading          = 1125
	SystemMessageCantOperateStoreDuringCombat      = 1135
	SystemMessageThereIsNoSkillThatEnablesEnchant  = 1438
	SystemMessageMissingItemsToEnchantSkill        = 1439
	SystemMessageSucceededEnchantingSkillS1        = 1440
	SystemMessageFailedEnchantingSkillS1           = 1441
	SystemMessageNotEnoughSPToEnchantSkill         = 1443
	SystemMessageNotEnoughExpToEnchantSkill        = 1444
	SystemMessageSoulshotsGradeMismatch            = 337
	SystemMessageNotEnoughSoulshots                = 338
	SystemMessageCannotUseSoulshots                = 339
	SystemMessageEnabledSoulshot                   = 342
	SystemMessageSpiritshotsGradeMismatch          = 530
	SystemMessageNotEnoughSpiritshots              = 531
	SystemMessageCannotUseSpiritshots              = 532
	SystemMessageEnabledSpiritshot                 = 533
	SystemMessagePetsNotAvailableAtThisTime        = 574
	SystemMessagePetUsesS1                         = 1018
	SystemMessagePetEarnedS1Exp                    = 1014
	SystemMessagePetReceivedS2DamageByS1           = 1016
	SystemMessageSummonReceivedS2ByS1              = 1027
	SystemMessageShotsNotAvailableForDeadPet       = 1598
	SystemMessageNotEnoughSpiritshotsForPet        = 1700
	SystemMessageNotEnoughSoulshotsForPet          = 1701
	SystemMessageCantAtkPeacezone                  = 84
	SystemMessageTargetInPeacezone                 = 85
	SystemMessageCantSeeTarget                     = 181
	SystemMessageNamingCharnameUpTo16Chars         = 80
	SystemMessageNamingAlreadyInUseByAnotherPet    = 584
	SystemMessageNamingPetnameContainsInvalidChars = 591
	SystemMessageNamingYouCannotSetNameOfThePet    = 695
	SystemMessageIncorrectNameTryAgain             = 204
	SystemMessageDistTooFarCastingStopped          = 748

	// Experience, SP and level change feedback.
	SystemMessageEarnedS1Experience     = 45   // number parameter
	SystemMessageYouEarnedS1ExpAndS2SP  = 95   // two number parameters
	SystemMessageYouIncreasedYourLevel  = 96   // no parameter
	SystemMessageAcquiredS1SP           = 331  // number parameter
	SystemMessageSPDecreasedS1          = 538  // number parameter
	SystemMessageExpDecreasedByS1       = 539  // number parameter
	SystemMessageDrownDamage            = 297  // number parameter
	SystemMessageFallDamage             = 296  // number parameter
	SystemMessageSkillRemovedDueLackHP  = 610  // no parameter
	SystemMessageSkillRemovedDueLackMP  = 140  // no parameter
	SystemMessageSkillDeactivatedHPFull = 175  // no parameter
	SystemMessageS1HPRestored           = 1066 // number parameter
	SystemMessageS2HPRestoredByS1       = 1067 // text then number
	SystemMessageS1MPRestored           = 1068 // number parameter
	SystemMessageS2MPRestoredByS1       = 1069 // text then number
	SystemMessageS1CPWillBeRestored     = 1405 // number parameter
	SystemMessageS2CPWillBeRestoredByS1 = 1406 // text then number
	SystemMessageAlreadySpoiled         = 357  // no parameter
	SystemMessageSpoilSuccess           = 612  // no parameter
	SystemMessageRemainingMana10Minutes = 1979 // item-name parameter
	SystemMessageRemainingMana5Minutes  = 1980 // item-name parameter
	SystemMessageRemainingMana1Minute   = 1981 // item-name parameter
	SystemMessageRemainingManaIsNow0    = 1982 // item-name parameter

	// Karma change feedback.
	SystemMessageYourKarmaHasBeenChangedToS1 = 1282 // number parameter

	// Periodic in-game clock messages.
	SystemMessagePlayingForLongTime       = 764  // no parameter
	SystemMessageNightSkillEffectApplies  = 1131 // skill-name parameter
	SystemMessageDaySkillEffectDisappears = 1132 // skill-name parameter

	// Shield-block feedback.
	SystemMessageShieldDefenceSuccessful       = 111  // no parameter
	SystemMessageExcellentShieldDefenseSuccess = 1281 // no parameter

	// Effect-expiry feedback.
	SystemMessageS1HasWornOff        = 92  // skill-name parameter
	SystemMessageS1HasBeenAborted    = 335 // skill-name parameter
	SystemMessageEffectS1Disappeared = 749 // skill-name parameter

	// Stack-change feedback.
	SystemMessageYouFeelS1Effect = 110 // skill-name parameter

	// Private store and workshop feedback.
	SystemMessagePrivateStoreNotWhileCasting    = 1128
	SystemMessageNoPrivateStoreHere             = 1296
	SystemMessageIncorrectItemCount             = 347
	SystemMessageExceededTheMaximum             = 1369
	SystemMessagePurchasePriceHigherThanMoney   = 720
	SystemMessagePrivateStoreUnderWay           = 340
	SystemMessageNoRecipesRegistered            = 895
	SystemMessageS1PurchasedS2                  = 378  // text, item-name parameters
	SystemMessageS1PurchasedS2S3                = 379  // text, number, item-name parameters
	SystemMessageS1PurchasedS3S2S               = 380  // text, item-name, number parameters
	SystemMessagePurchasedS2FromS1              = 559  // text, item-name parameters
	SystemMessagePurchasedS2S3FromS1            = 560  // text, number, item-name parameters
	SystemMessagePurchasedS3S2SFromS1           = 561  // text, item-name, number parameters
	SystemMessageS2CreatedForS1ForS3Adena       = 1145 // text, item-name, item-number parameters
	SystemMessageS1CreatedS2ForS3Adena          = 1146 // text, item-name, item-number parameters
	SystemMessageS2S3SCreatedForS1ForS4Adena    = 1147 // text, number, item-name, item-number parameters
	SystemMessageS1CreatedS2S3SForS4Adena       = 1148 // text, number, item-name, item-number parameters
	SystemMessageCreationOfS2ForS1AtS3AdenaFail = 1149 // text, item-name, item-number parameters
	SystemMessageS1FailedToCreateS2ForS3Adena   = 1150 // text, item-name, item-number parameters

	// Augmentation feedback.
	SystemMessageSelectItemToAugment                   = 1957 // no parameter
	SystemMessageNotSuitableItem                       = 1960 // no parameter
	SystemMessageGemstoneQuantityIncorrect             = 1961 // no parameter
	SystemMessageSelectItemToRemoveAugmentation        = 1963 // no parameter
	SystemMessageAugmentationRemovalNeedsAugmentedItem = 1964 // no parameter
	SystemMessageAugmentationRemovedFromS1             = 1965 // item-name parameter
	SystemMessageAlreadyAugmented                      = 1970 // no parameter
	SystemMessageLifeStoneLevelTooHigh                 = 1971 // no parameter
	SystemMessageCannotAugmentWhileOperating           = 1972 // no parameter
	SystemMessageCannotAugmentWhileDead                = 1974 // no parameter
	SystemMessageCannotAugmentWhileTrading             = 1975 // no parameter
	SystemMessageCannotAugmentWhileParalyzed           = 1976 // no parameter
	SystemMessageCannotAugmentWhileFishing             = 1977 // no parameter
	SystemMessageCannotAugmentWhileSitting             = 1978 // no parameter
	SystemMessageAugmentationFailedInappropriate       = 2001 // no parameter
)

// SystemMessageParam is one typed SystemMessage parameter: Text for a text
// parameter, Value for the others.
type SystemMessageParam struct {
	Type  int32
	Text  string
	Value int32
	// Level is a skill-name parameter's skill level; Value is its skill id.
	Level int32
	// X, Y and Z are a zone-name parameter's point.
	X, Y, Z int32
}

// ZoneNameParam is a zone-name parameter: the client names the region the
// point lies in.
func ZoneNameParam(x, y, z int) SystemMessageParam {
	return SystemMessageParam{Type: SystemMessageParamZoneName, X: int32(x), Y: int32(y), Z: int32(z)}
}

// TextParam is a text parameter.
func TextParam(text string) SystemMessageParam {
	return SystemMessageParam{Type: SystemMessageParamText, Text: text}
}

// NumberParam is a number parameter.
func NumberParam(n int32) SystemMessageParam {
	return SystemMessageParam{Type: SystemMessageParamNumber, Value: n}
}

// ItemNameParam is an item-name parameter.
func ItemNameParam(itemID int32) SystemMessageParam {
	return SystemMessageParam{Type: SystemMessageParamItemName, Value: itemID}
}

// ItemNumberParam is an item-number parameter.
func ItemNumberParam(n int32) SystemMessageParam {
	return SystemMessageParam{Type: SystemMessageParamItemNumber, Value: n}
}

// SkillNameParam is a skill-name parameter: the client names the skill at
// that level.
func SkillNameParam(skillID, level int32) SystemMessageParam {
	return SystemMessageParam{Type: SystemMessageParamSkillName, Value: skillID, Level: level}
}

// FrameSystemMessageParams builds a SystemMessage packet with params in
// order.
func FrameSystemMessageParams(id int, params ...SystemMessageParam) wire.Frame {
	w := newFrameWriter(OpcodeSystemMessage)
	w.WriteInt32(int32(id))
	w.WriteInt32(int32(len(params)))
	for _, p := range params {
		w.WriteInt32(p.Type)
		switch p.Type {
		case SystemMessageParamText:
			w.WriteString(p.Text)
		case SystemMessageParamZoneName:
			w.WriteInt32(p.X)
			w.WriteInt32(p.Y)
			w.WriteInt32(p.Z)
		case SystemMessageParamSkillName:
			w.WriteInt32(p.Value)
			w.WriteInt32(p.Level)
		default:
			w.WriteInt32(p.Value)
		}
	}
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// Multisell exchange system message ids.
const (
	SystemMessageYouAreNotAClanMember           = 212  // no parameter
	SystemMessageAcquiredS1S2                   = 371  // number (enchant) then item-name parameter
	SystemMessageExceededQuantityThatCanBeInput = 1036 // no parameter
	SystemMessageSuccessfullyTradedWithNpc      = 1656 // no parameter
	SystemMessageClanReputationScoreTooLow      = 1860 // no parameter
)

// SystemMessage parameter types used by focused packet helpers.
const (
	SystemMessageParamText       = 0
	SystemMessageParamNumber     = 1
	SystemMessageParamItemName   = 3
	SystemMessageParamSkillName  = 4
	SystemMessageParamItemNumber = 6
	SystemMessageParamZoneName   = 7
)

// OpcodeSystemMessage is the wire opcode for a system message.
const OpcodeSystemMessage = opcode.GameServerSystemMessage

// FrameSystemMessage builds a static no-parameter SystemMessage packet.
func FrameSystemMessage(id int) wire.Frame {
	w := newFrameWriter(OpcodeSystemMessage)
	w.WriteInt32(int32(id))
	w.WriteInt32(0)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameSystemMessageString builds a SystemMessage packet with one text
// parameter.
func FrameSystemMessageString(id int, text string) wire.Frame {
	w := newFrameWriter(OpcodeSystemMessage)
	w.WriteInt32(int32(id))
	w.WriteInt32(1)
	w.WriteInt32(SystemMessageParamText)
	w.WriteString(text)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameSystemMessageStringItemName builds a SystemMessage packet with text
// followed by an item-name parameter.
func FrameSystemMessageStringItemName(id int, text string, itemID int32) wire.Frame {
	w := newFrameWriter(OpcodeSystemMessage)
	w.WriteInt32(int32(id))
	w.WriteInt32(2)
	w.WriteInt32(SystemMessageParamText)
	w.WriteString(text)
	w.WriteInt32(SystemMessageParamItemName)
	w.WriteInt32(itemID)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameSystemMessageItemName builds a SystemMessage packet with one item-name
// parameter.
func FrameSystemMessageItemName(id int, itemID int32) wire.Frame {
	w := newFrameWriter(OpcodeSystemMessage)
	w.WriteInt32(int32(id))
	w.WriteInt32(1)
	w.WriteInt32(SystemMessageParamItemName)
	w.WriteInt32(itemID)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameSystemMessageNumber builds a SystemMessage packet with one number
// parameter.
func FrameSystemMessageNumber(id int, number int32) wire.Frame {
	w := newFrameWriter(OpcodeSystemMessage)
	w.WriteInt32(int32(id))
	w.WriteInt32(1)
	w.WriteInt32(SystemMessageParamNumber)
	w.WriteInt32(number)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameSystemMessageStringNumber builds a SystemMessage packet with text and number parameters.
func FrameSystemMessageStringNumber(id int, text string, number int32) wire.Frame {
	w := newFrameWriter(OpcodeSystemMessage)
	w.WriteInt32(int32(id))
	w.WriteInt32(2)
	w.WriteInt32(SystemMessageParamText)
	w.WriteString(text)
	w.WriteInt32(SystemMessageParamNumber)
	w.WriteInt32(number)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameSystemMessageTwoNumbers builds a SystemMessage packet with two number
// parameters.
func FrameSystemMessageTwoNumbers(id int, first, second int32) wire.Frame {
	w := newFrameWriter(OpcodeSystemMessage)
	w.WriteInt32(int32(id))
	w.WriteInt32(2)
	w.WriteInt32(SystemMessageParamNumber)
	w.WriteInt32(first)
	w.WriteInt32(SystemMessageParamNumber)
	w.WriteInt32(second)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameSystemMessageNumberItemName builds a SystemMessage packet with a
// number parameter followed by an item-name parameter.
func FrameSystemMessageNumberItemName(id int, number int32, itemID int32) wire.Frame {
	w := newFrameWriter(OpcodeSystemMessage)
	w.WriteInt32(int32(id))
	w.WriteInt32(2)
	w.WriteInt32(SystemMessageParamNumber)
	w.WriteInt32(number)
	w.WriteInt32(SystemMessageParamItemName)
	w.WriteInt32(itemID)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameSystemMessageStringNumberItemName builds a SystemMessage packet with
// text, number, and item-name parameters.
func FrameSystemMessageStringNumberItemName(id int, text string, number int32, itemID int32) wire.Frame {
	w := newFrameWriter(OpcodeSystemMessage)
	w.WriteInt32(int32(id))
	w.WriteInt32(3)
	w.WriteInt32(SystemMessageParamText)
	w.WriteString(text)
	w.WriteInt32(SystemMessageParamNumber)
	w.WriteInt32(number)
	w.WriteInt32(SystemMessageParamItemName)
	w.WriteInt32(itemID)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameSystemMessageItemNameNumber builds a SystemMessage packet with an
// item-name parameter followed by a plain number parameter.
func FrameSystemMessageItemNameNumber(id int, itemID int32, number int32) wire.Frame {
	w := newFrameWriter(OpcodeSystemMessage)
	w.WriteInt32(int32(id))
	w.WriteInt32(2)
	w.WriteInt32(SystemMessageParamItemName)
	w.WriteInt32(itemID)
	w.WriteInt32(SystemMessageParamNumber)
	w.WriteInt32(number)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameSystemMessageItemNameItemNumber builds a SystemMessage packet with
// an item-name parameter followed by an item-number parameter.
func FrameSystemMessageItemNameItemNumber(id int, itemID int32, count int32) wire.Frame {
	w := newFrameWriter(OpcodeSystemMessage)
	w.WriteInt32(int32(id))
	w.WriteInt32(2)
	w.WriteInt32(SystemMessageParamItemName)
	w.WriteInt32(itemID)
	w.WriteInt32(SystemMessageParamItemNumber)
	w.WriteInt32(count)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameSystemMessageSkillName builds a SystemMessage packet with one skill-name
// parameter.
func FrameSystemMessageSkillName(id int, skillID, level int32) wire.Frame {
	w := newFrameWriter(OpcodeSystemMessage)
	w.WriteInt32(int32(id))
	w.WriteInt32(1)
	w.WriteInt32(SystemMessageParamSkillName)
	w.WriteInt32(skillID)
	w.WriteInt32(level)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameSystemMessageStringSkillName builds a SystemMessage with text followed
// by a skill-name parameter.
func FrameSystemMessageStringSkillName(id int, text string, skillID, level int32) wire.Frame {
	w := newFrameWriter(OpcodeSystemMessage)
	w.WriteInt32(int32(id))
	w.WriteInt32(2)
	w.WriteInt32(SystemMessageParamText)
	w.WriteString(text)
	w.WriteInt32(SystemMessageParamSkillName)
	w.WriteInt32(skillID)
	w.WriteInt32(level)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// Merchant buy and try-on refusals and the try-on's end; no parameter.
const (
	SystemMessageYouHaveExceededQuantityThatCanBeInputted = 1036
	SystemMessageNoLongerTryingOn                         = 1306
	SystemMessageYouCanNotTryThoseItemsOnAtTheSameTime    = 1368
)

// Warehouse and freight refusals; no parameter.
const (
	SystemMessageNoItemDepositedInWH                             = 282
	SystemMessageNoRightToUseClanWarehouse                       = 709
	SystemMessageOnlyLevel1ClanOrHigherCanUseWarehouse           = 710
	SystemMessageCharacterDoesNotExist                           = 873
	SystemMessageOnlyClanLeaderCanRetrieveItemsFromClanWarehouse = 1039
)

// Friend list, block list and block-everything messages.
const (
	SystemMessageS1AddedToFriends                   = 132
	SystemMessageS1JoinedAsFriend                   = 479
	SystemMessageS1DeletedFromFriendsList           = 481
	SystemMessageCannotAddYourselfToFriendsList     = 482
	SystemMessageS1AlreadyInFriendsList             = 484
	SystemMessageUserNotInFriendsList               = 486
	SystemMessageFriendListHeader                   = 487
	SystemMessageS1Online                           = 488
	SystemMessageS1Offline                          = 489
	SystemMessageFriendListFooter                   = 490
	SystemMessageFriendS1HasLoggedIn                = 503
	SystemMessageBlockListHeader                    = 613
	SystemMessageFailedToRegisterToIgnoreList       = 615
	SystemMessageS1AddedToYourIgnoreList            = 617
	SystemMessageS1RemovedFromYourIgnoreList        = 618
	SystemMessageS1HasAddedYouToIgnoreList          = 619
	SystemMessageS1HasAddedYouToIgnoreList2         = 620
	SystemMessagePlayerIsRejectingFriendInvitations = 662
	SystemMessageYouMayNotImposeBlockOnGM           = 827
	SystemMessageS1BlockedEverything                = 940
	SystemMessageBlockingAll                        = 961
	SystemMessageNotBlockingAll                     = 962
)
