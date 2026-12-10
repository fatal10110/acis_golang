package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// Static system message ids used by focused packet helpers.
const (
	SystemMessageCannotMoveWhileSitting            = wireconst.SystemMessageCannotMoveWhileSitting
	SystemMessageNotEnoughHP                       = wireconst.SystemMessageNotEnoughHP
	SystemMessageNotEnoughMP                       = wireconst.SystemMessageNotEnoughMP
	SystemMessageRejuvenatingHP                    = wireconst.SystemMessageRejuvenatingHP
	SystemMessageWelcomeToLineage                  = wireconst.SystemMessageWelcomeToLineage
	SystemMessagePreparationsPeriodBegun           = wireconst.SystemMessagePreparationsPeriodBegun
	SystemMessageCompetitionPeriodBegun            = wireconst.SystemMessageCompetitionPeriodBegun
	SystemMessageResultsPeriodBegun                = wireconst.SystemMessageResultsPeriodBegun
	SystemMessageValidationPeriodBegun             = wireconst.SystemMessageValidationPeriodBegun
	SystemMessageDeathPenaltyLevelS1Added          = wireconst.SystemMessageDeathPenaltyLevelS1Added
	SystemMessageMasterCannotRes                   = wireconst.SystemMessageMasterCannotRes
	SystemMessageResHasAlreadyBeenProposed         = wireconst.SystemMessageResHasAlreadyBeenProposed
	SystemMessageCannotResMaster                   = wireconst.SystemMessageCannotResMaster
	SystemMessageCannotResPet2                     = wireconst.SystemMessageCannotResPet2
	SystemMessageCannotBeResurrectedDuringSiege    = wireconst.SystemMessageCannotBeResurrectedDuringSiege
	SystemMessageNoResurrectionWithoutBaseCamp     = wireconst.SystemMessageNoResurrectionWithoutBaseCamp
	SystemMessageTowerDestroyedNoResurrection      = wireconst.SystemMessageTowerDestroyedNoResurrection
	SystemMessageDeathPenaltyLifted                = wireconst.SystemMessageDeathPenaltyLifted
	SystemMessageUseS1                             = wireconst.SystemMessageUseS1
	SystemMessageS1PreparedForReuse                = wireconst.SystemMessageS1PreparedForReuse
	SystemMessageCannotUseOnYourself               = wireconst.SystemMessageCannotUseOnYourself
	SystemMessageCannotSummonFromLocation          = wireconst.SystemMessageCannotSummonFromLocation          // no parameter
	SystemMessageS1EngagedInCombatCannotBeSummoned = wireconst.SystemMessageS1EngagedInCombatCannotBeSummoned // text parameter: the player's name
	SystemMessageS1DeadCannotBeSummoned            = wireconst.SystemMessageS1DeadCannotBeSummoned            // text parameter: the player's name
	SystemMessageS1InSummonBlockingArea            = wireconst.SystemMessageS1InSummonBlockingArea            // text parameter: the player's name
	SystemMessageS1AlreadySummoned                 = wireconst.SystemMessageS1AlreadySummoned                 // text parameter: the player's name
	SystemMessageS1RequiredForSummoning            = wireconst.SystemMessageS1RequiredForSummoning            // item-name parameter
	SystemMessageS1OperatingCannotBeSummoned       = wireconst.SystemMessageS1OperatingCannotBeSummoned       // text parameter: the player's name
	SystemMessageTargetInSummonBlockingArea        = wireconst.SystemMessageTargetInSummonBlockingArea        // no parameter
	SystemMessageCannotSummonOlympiadPlayers       = wireconst.SystemMessageCannotSummonOlympiadPlayers       // no parameter
	SystemMessageSkillReadyToUseAgain              = wireconst.SystemMessageSkillReadyToUseAgain
	SystemMessageS1HasBeenActivated                = wireconst.SystemMessageS1HasBeenActivated
	SystemMessageEarnedS2S1S                       = wireconst.SystemMessageEarnedS2S1S
	SystemMessageEarnedItemS1                      = wireconst.SystemMessageEarnedItemS1 // item-name parameter
	SystemMessageNothingInsideThat                 = wireconst.SystemMessageNothingInsideThat
	SystemMessageNothingHappened                   = wireconst.SystemMessageNothingHappened
	SystemMessageS1SuccessfullyEnchanted           = wireconst.SystemMessageS1SuccessfullyEnchanted
	SystemMessageS1S2SuccessfullyEnchanted         = wireconst.SystemMessageS1S2SuccessfullyEnchanted
	SystemMessageEnchantmentFailedS1Evaporated     = wireconst.SystemMessageEnchantmentFailedS1Evaporated
	SystemMessageEnchantmentFailedS1S2Evaporated   = wireconst.SystemMessageEnchantmentFailedS1S2Evaporated
	SystemMessageTargetTooFar                      = wireconst.SystemMessageTargetTooFar
	SystemMessageCastingInterrupted                = wireconst.SystemMessageCastingInterrupted
	SystemMessageFailedToPickupAdena               = wireconst.SystemMessageFailedToPickupAdena
	SystemMessageFailedToPickupS1                  = wireconst.SystemMessageFailedToPickupS1
	SystemMessageFailedToPickupS2S1S               = wireconst.SystemMessageFailedToPickupS2S1S
	SystemMessageS1CannotBeUsed                    = wireconst.SystemMessageS1CannotBeUsed
	SystemMessageCannotLogoutWhileFighting         = wireconst.SystemMessageCannotLogoutWhileFighting
	SystemMessageCannotRestartWhileFighting        = wireconst.SystemMessageCannotRestartWhileFighting
	SystemMessageNoLogoutHere                      = wireconst.SystemMessageNoLogoutHere
	SystemMessageNoRestartHere                     = wireconst.SystemMessageNoRestartHere
	SystemMessageNotAuthorizedToDoThat             = wireconst.SystemMessageNotAuthorizedToDoThat
	SystemMessageS1Disarmed                        = wireconst.SystemMessageS1Disarmed
	SystemMessageS1Equipped                        = wireconst.SystemMessageS1Equipped
	SystemMessageS1S2Equipped                      = wireconst.SystemMessageS1S2Equipped
	SystemMessageEquipmentS1S2Removed              = wireconst.SystemMessageEquipmentS1S2Removed
	SystemMessageRequestS1ForTrade                 = wireconst.SystemMessageRequestS1ForTrade
	SystemMessageS1DeniedTradeRequest              = wireconst.SystemMessageS1DeniedTradeRequest
	SystemMessageBeginTradeWithS1                  = wireconst.SystemMessageBeginTradeWithS1
	SystemMessageS1ConfirmedTrade                  = wireconst.SystemMessageS1ConfirmedTrade
	SystemMessageCannotAdjustItemsAfterConfirm     = wireconst.SystemMessageCannotAdjustItemsAfterConfirm
	SystemMessageTradeSuccessful                   = wireconst.SystemMessageTradeSuccessful
	SystemMessageS1CanceledTrade                   = wireconst.SystemMessageS1CanceledTrade
	SystemMessageSlotsFull                         = wireconst.SystemMessageSlotsFull
	SystemMessageOnceTradeConfirmedCannotMove      = wireconst.SystemMessageOnceTradeConfirmedCannotMove
	SystemMessageAlreadyTrading                    = wireconst.SystemMessageAlreadyTrading
	SystemMessageTargetIncorrect                   = wireconst.SystemMessageTargetIncorrect
	SystemMessageTargetNotFound                    = wireconst.SystemMessageTargetNotFound
	SystemMessageInMessageRefusalMode              = wireconst.SystemMessageInMessageRefusalMode
	SystemMessageCannotUseQuestItems               = wireconst.SystemMessageCannotUseQuestItems
	SystemMessageCannotPickupOrUseItemTrading      = wireconst.SystemMessageCannotPickupOrUseItemTrading
	SystemMessageS1IsBusyTryLater                  = wireconst.SystemMessageS1IsBusyTryLater
	SystemMessageDrainHalfSuccessful               = wireconst.SystemMessageDrainHalfSuccessful
	SystemMessageResistedS1Drain                   = wireconst.SystemMessageResistedS1Drain
	SystemMessageAttackFailed                      = wireconst.SystemMessageAttackFailed
	SystemMessageResistedS1Magic                   = wireconst.SystemMessageResistedS1Magic
	SystemMessageS1ResistedYourS2                  = wireconst.SystemMessageS1ResistedYourS2
	SystemMessageS1PerformingCounterattack         = wireconst.SystemMessageS1PerformingCounterattack
	SystemMessageCounteredS1Attack                 = wireconst.SystemMessageCounteredS1Attack
	SystemMessageS1DodgesAttack                    = wireconst.SystemMessageS1DodgesAttack
	SystemMessageAvoidedS1Attack                   = wireconst.SystemMessageAvoidedS1Attack
	SystemMessageMissedTarget                      = wireconst.SystemMessageMissedTarget
	SystemMessageYouDidS1Dmg                       = wireconst.SystemMessageYouDidS1Dmg
	SystemMessageS1GaveYouS2Dmg                    = wireconst.SystemMessageS1GaveYouS2Dmg
	SystemMessageGivenS1DamageToTargetS2ToServitor = wireconst.SystemMessageGivenS1DamageToTargetS2ToServitor
	SystemMessageCriticalHit                       = wireconst.SystemMessageCriticalHit
	SystemMessageCriticalHitMagic                  = wireconst.SystemMessageCriticalHitMagic
	SystemMessagePetHitForS1Damage                 = wireconst.SystemMessagePetHitForS1Damage
	SystemMessageCriticalHitByPet                  = wireconst.SystemMessageCriticalHitByPet
	SystemMessageSummonGaveDamageS1                = wireconst.SystemMessageSummonGaveDamageS1
	SystemMessageCriticalHitBySummonedMob          = wireconst.SystemMessageCriticalHitBySummonedMob
	SystemMessageOpponentPetrified                 = wireconst.SystemMessageOpponentPetrified
	SystemMessageAttackWasBlocked                  = wireconst.SystemMessageAttackWasBlocked
	SystemMessageS2MPHasBeenDrainedByS1            = wireconst.SystemMessageS2MPHasBeenDrainedByS1
	SystemMessageYourOpponentsMPWasReducedByS1     = wireconst.SystemMessageYourOpponentsMPWasReducedByS1
	SystemMessageGettingReadyToShootAnArrow        = wireconst.SystemMessageGettingReadyToShootAnArrow
	SystemMessageLethalStrike                      = wireconst.SystemMessageLethalStrike
	SystemMessageLethalStrikeSuccessful            = wireconst.SystemMessageLethalStrikeSuccessful
	SystemMessageInvalidTarget                     = wireconst.SystemMessageInvalidTarget
	SystemMessageApplicantInformationIncorrect     = wireconst.SystemMessageApplicantInformationIncorrect
	SystemMessageNpcServerNotOperating             = wireconst.SystemMessageNpcServerNotOperating
	SystemMessageSweeperFailedTargetNotSpoiled     = wireconst.SystemMessageSweeperFailedTargetNotSpoiled
	SystemMessageSweepNotAllowed                   = wireconst.SystemMessageSweepNotAllowed
	SystemMessageHarvestFailedSeedNotSown          = wireconst.SystemMessageHarvestFailedSeedNotSown
	SystemMessageCorpseTooOldSkillNotUsed          = wireconst.SystemMessageCorpseTooOldSkillNotUsed
	SystemMessageCannotDiscardDistanceTooFar       = wireconst.SystemMessageCannotDiscardDistanceTooFar
	SystemMessageCannotDiscardThisItem             = wireconst.SystemMessageCannotDiscardThisItem
	SystemMessageCannotDestroyNumberIncorrect      = wireconst.SystemMessageCannotDestroyNumberIncorrect
	SystemMessageHeroWeaponsCantDestroyed          = wireconst.SystemMessageHeroWeaponsCantDestroyed
	SystemMessagePetSummonedMayNotDestroyed        = wireconst.SystemMessagePetSummonedMayNotDestroyed
	SystemMessageItemMissingToLearnSkill           = wireconst.SystemMessageItemMissingToLearnSkill
	SystemMessageLearnedSkill                      = wireconst.SystemMessageLearnedSkill
	SystemMessageNotEnoughSPToLearnSkill           = wireconst.SystemMessageNotEnoughSPToLearnSkill
	SystemMessageSelectItemToEnchant               = wireconst.SystemMessageSelectItemToEnchant
	SystemMessageUnableToUnlockDoor                = wireconst.SystemMessageUnableToUnlockDoor
	SystemMessageFailedToUnlockDoor                = wireconst.SystemMessageFailedToUnlockDoor
	SystemMessageForceIncreasedToS1                = wireconst.SystemMessageForceIncreasedToS1
	SystemMessageForceMaxLevelReached              = wireconst.SystemMessageForceMaxLevelReached
	SystemMessageNotEnoughItems                    = wireconst.SystemMessageNotEnoughItems
	SystemMessageS2S1Disappeared                   = wireconst.SystemMessageS2S1Disappeared // item-name then item-number parameter
	SystemMessageS1Disappeared                     = wireconst.SystemMessageS1Disappeared   // item-name parameter
	SystemMessageYouNotEnoughAdena                 = wireconst.SystemMessageYouNotEnoughAdena
	SystemMessageS1DisappearedAdena                = wireconst.SystemMessageS1DisappearedAdena // number parameter
	SystemMessageInappropriateEnchantCondition     = wireconst.SystemMessageInappropriateEnchantCondition
	SystemMessageOverHit                           = wireconst.SystemMessageOverHit // no parameter
	SystemMessageEnchantScrollCancelled            = wireconst.SystemMessageEnchantScrollCancelled
	SystemMessageWeightLimitExceeded               = wireconst.SystemMessageWeightLimitExceeded
	SystemMessageCrystallizeLevelTooLow            = wireconst.SystemMessageCrystallizeLevelTooLow
	SystemMessageCannotTradeDiscardDropInShopMode  = wireconst.SystemMessageCannotTradeDiscardDropInShopMode // no parameter
	SystemMessageYouPickedUpS2S1                   = wireconst.SystemMessageYouPickedUpS2S1                  // item-name then (item-)number parameter
	SystemMessageYouPickedUpS1                     = wireconst.SystemMessageYouPickedUpS1                    // item-name parameter
	SystemMessageYouPickedUpAS1S2                  = wireconst.SystemMessageYouPickedUpAS1S2                 // number (enchant) then item-name parameter
	SystemMessageEarnedS1Adena                     = wireconst.SystemMessageEarnedS1Adena                    // number parameter
	SystemMessageCubicSummoningFailed              = wireconst.SystemMessageCubicSummoningFailed
	SystemMessagePetCannotSentBackDuringBattle     = wireconst.SystemMessagePetCannotSentBackDuringBattle
	SystemMessageDeadPetCannotBeReturned           = wireconst.SystemMessageDeadPetCannotBeReturned
	SystemMessageCannotGiveItemsToDeadPet          = wireconst.SystemMessageCannotGiveItemsToDeadPet
	SystemMessageStarvingPetHasLeft                = wireconst.SystemMessageStarvingPetHasLeft
	SystemMessageYouCannotRestoreHungryPets        = wireconst.SystemMessageYouCannotRestoreHungryPets
	SystemMessageYourPetIsVeryHungry               = wireconst.SystemMessageYourPetIsVeryHungry
	SystemMessageYourPetAteALittleButIsStillHungry = wireconst.SystemMessageYourPetAteALittleButIsStillHungry
	SystemMessageYourPetIsVeryHungryBeCareful      = wireconst.SystemMessageYourPetIsVeryHungryBeCareful
	SystemMessageOutOfFeedMountCanceled            = wireconst.SystemMessageOutOfFeedMountCanceled
	SystemMessageOnlyRideWyvernFromStrider         = wireconst.SystemMessageOnlyRideWyvernFromStrider
	SystemMessagePetTookS1BecauseHeWasHungry       = wireconst.SystemMessagePetTookS1BecauseHeWasHungry
	SystemMessageItemNotForPets                    = wireconst.SystemMessageItemNotForPets
	SystemMessagePetCannotCarryMoreItems           = wireconst.SystemMessagePetCannotCarryMoreItems
	SystemMessagePetTooEncumbered                  = wireconst.SystemMessagePetTooEncumbered
	SystemMessageCantMoveTooEncumbered             = wireconst.SystemMessageCantMoveTooEncumbered
	SystemMessageSummonAPet                        = wireconst.SystemMessageSummonAPet
	SystemMessageSummonOnlyOne                     = wireconst.SystemMessageSummonOnlyOne
	SystemMessageYouCannotSummonInCombat           = wireconst.SystemMessageYouCannotSummonInCombat
	SystemMessageCannotEquipPetItem                = wireconst.SystemMessageCannotEquipPetItem
	SystemMessageNotCallPetFromThisLocation        = wireconst.SystemMessageNotCallPetFromThisLocation
	SystemMessageDoNotHaveFurtherSkillsToLearnS1   = wireconst.SystemMessageDoNotHaveFurtherSkillsToLearnS1
	SystemMessageNoMoreSkillsToLearn               = wireconst.SystemMessageNoMoreSkillsToLearn
	SystemMessageObserversCannotParticipate        = wireconst.SystemMessageObserversCannotParticipate
	SystemMessagePetCannotUseItem                  = wireconst.SystemMessagePetCannotUseItem
	SystemMessagePetPickedS1                       = wireconst.SystemMessagePetPickedS1      // item-name parameter
	SystemMessagePetPickedS2S1S                    = wireconst.SystemMessagePetPickedS2S1S   // item-name then item-number parameter
	SystemMessagePetPickedS1S2                     = wireconst.SystemMessagePetPickedS1S2    // number (enchant) then item-name parameter
	SystemMessagePetPickedS1Adena                  = wireconst.SystemMessagePetPickedS1Adena // item-number parameter
	SystemMessagePetPutOnS1                        = wireconst.SystemMessagePetPutOnS1
	SystemMessagePetTookOffS1                      = wireconst.SystemMessagePetTookOffS1
	SystemMessageItemCrystallized                  = wireconst.SystemMessageItemCrystallized
	SystemMessageUseOfItemWillBeAuto               = wireconst.SystemMessageUseOfItemWillBeAuto
	SystemMessageAutoUseOfItemCancelled            = wireconst.SystemMessageAutoUseOfItemCancelled
	SystemMessageOnlyFishingSkillsNow              = wireconst.SystemMessageOnlyFishingSkillsNow
	SystemMessageCannotDoWhileFishing2             = wireconst.SystemMessageCannotDoWhileFishing2
	SystemMessageCannotDoWhileFishing              = wireconst.SystemMessageCannotDoWhileFishing
	SystemMessageItemCantBeEquippedForOlympiad     = wireconst.SystemMessageItemCantBeEquippedForOlympiad
	SystemMessageItemUnavailableForOlympiad        = wireconst.SystemMessageItemUnavailableForOlympiad
	SystemMessageSkillUnavailableForOlympiad       = wireconst.SystemMessageSkillUnavailableForOlympiad
	SystemMessageBlessedEnchantFailed              = wireconst.SystemMessageBlessedEnchantFailed
	SystemMessageCannotEquipItemDueToBadCondition  = wireconst.SystemMessageCannotEquipItemDueToBadCondition // no parameter
	SystemMessageResurrectPetWithin20Minutes       = wireconst.SystemMessageResurrectPetWithin20Minutes      // no parameter
	SystemMessageServitorPassedAway                = wireconst.SystemMessageServitorPassedAway               // no parameter
	SystemMessageServitorHasVanished               = wireconst.SystemMessageServitorHasVanished              // no parameter
	SystemMessageAttentionS1PickedUpS2             = wireconst.SystemMessageAttentionS1PickedUpS2
	SystemMessageAttentionS1PickedUpS2S3           = wireconst.SystemMessageAttentionS1PickedUpS2S3
	SystemMessageAttentionS1PetPickedUpS2          = wireconst.SystemMessageAttentionS1PetPickedUpS2
	SystemMessageAttentionS1PetPickedUpS2S3        = wireconst.SystemMessageAttentionS1PetPickedUpS2S3
	SystemMessageItemsUnavailableForStore          = wireconst.SystemMessageItemsUnavailableForStore
	SystemMessageCannotUseSkillsWithFormalWear     = wireconst.SystemMessageCannotUseSkillsWithFormalWear
	SystemMessageNoServitorCannotAutomateUse       = wireconst.SystemMessageNoServitorCannotAutomateUse
	SystemMessageCannotEnchantWhileStore           = wireconst.SystemMessageCannotEnchantWhileStore
	SystemMessageTradeAttemptFailed                = wireconst.SystemMessageTradeAttemptFailed
	SystemMessageExchangeHasEnded                  = wireconst.SystemMessageExchangeHasEnded
	SystemMessagePetRefusingOrder                  = wireconst.SystemMessagePetRefusingOrder
	SystemMessagePetTooHighToControl               = wireconst.SystemMessagePetTooHighToControl
	SystemMessageSealOfStrifeForbidsSummoning      = wireconst.SystemMessageSealOfStrifeForbidsSummoning // no parameter
	SystemMessageS1                                = wireconst.SystemMessageS1
	SystemMessageCreateLvlTooLowToRegister         = wireconst.SystemMessageCreateLvlTooLowToRegister
	SystemMessageItemMixingFailed                  = wireconst.SystemMessageItemMixingFailed
	SystemMessageRecipeAlreadyRegistered           = wireconst.SystemMessageRecipeAlreadyRegistered
	SystemMessageS1HasBeenDeleted                  = wireconst.SystemMessageS1HasBeenDeleted // item-name parameter
	SystemMessageS1Added                           = wireconst.SystemMessageS1Added          // item-name parameter
	SystemMessageCantAlterRecipeBookWhileCrafting  = wireconst.SystemMessageCantAlterRecipeBookWhileCrafting
	SystemMessageMissingS2S1ToCreate               = wireconst.SystemMessageMissingS2S1ToCreate      // item-name then item-number parameter
	SystemMessageUpToS1RecipesCanRegister          = wireconst.SystemMessageUpToS1RecipesCanRegister // number parameter
	SystemMessageCantRegisterNoAbilityToCraft      = wireconst.SystemMessageCantRegisterNoAbilityToCraft
	SystemMessageNoRecipeBookWhileCasting          = wireconst.SystemMessageNoRecipeBookWhileCasting
	SystemMessageCannotCreateWhileTrading          = wireconst.SystemMessageCannotCreateWhileTrading
	SystemMessageCantOperateStoreDuringCombat      = wireconst.SystemMessageCantOperateStoreDuringCombat
	SystemMessageThereIsNoSkillThatEnablesEnchant  = wireconst.SystemMessageThereIsNoSkillThatEnablesEnchant
	SystemMessageMissingItemsToEnchantSkill        = wireconst.SystemMessageMissingItemsToEnchantSkill
	SystemMessageSucceededEnchantingSkillS1        = wireconst.SystemMessageSucceededEnchantingSkillS1
	SystemMessageFailedEnchantingSkillS1           = wireconst.SystemMessageFailedEnchantingSkillS1
	SystemMessageNotEnoughSPToEnchantSkill         = wireconst.SystemMessageNotEnoughSPToEnchantSkill
	SystemMessageNotEnoughExpToEnchantSkill        = wireconst.SystemMessageNotEnoughExpToEnchantSkill
	SystemMessageSoulshotsGradeMismatch            = wireconst.SystemMessageSoulshotsGradeMismatch
	SystemMessageNotEnoughSoulshots                = wireconst.SystemMessageNotEnoughSoulshots
	SystemMessageCannotUseSoulshots                = wireconst.SystemMessageCannotUseSoulshots
	SystemMessageEnabledSoulshot                   = wireconst.SystemMessageEnabledSoulshot
	SystemMessageSpiritshotsGradeMismatch          = wireconst.SystemMessageSpiritshotsGradeMismatch
	SystemMessageNotEnoughSpiritshots              = wireconst.SystemMessageNotEnoughSpiritshots
	SystemMessageCannotUseSpiritshots              = wireconst.SystemMessageCannotUseSpiritshots
	SystemMessageEnabledSpiritshot                 = wireconst.SystemMessageEnabledSpiritshot
	SystemMessagePetsNotAvailableAtThisTime        = wireconst.SystemMessagePetsNotAvailableAtThisTime
	SystemMessagePetUsesS1                         = wireconst.SystemMessagePetUsesS1
	SystemMessagePetEarnedS1Exp                    = wireconst.SystemMessagePetEarnedS1Exp
	SystemMessagePetReceivedS2DamageByS1           = wireconst.SystemMessagePetReceivedS2DamageByS1
	SystemMessageSummonReceivedS2ByS1              = wireconst.SystemMessageSummonReceivedS2ByS1
	SystemMessageShotsNotAvailableForDeadPet       = wireconst.SystemMessageShotsNotAvailableForDeadPet
	SystemMessageNotEnoughSpiritshotsForPet        = wireconst.SystemMessageNotEnoughSpiritshotsForPet
	SystemMessageNotEnoughSoulshotsForPet          = wireconst.SystemMessageNotEnoughSoulshotsForPet
	SystemMessageCantAtkPeacezone                  = wireconst.SystemMessageCantAtkPeacezone
	SystemMessageTargetInPeacezone                 = wireconst.SystemMessageTargetInPeacezone
	SystemMessageCantSeeTarget                     = wireconst.SystemMessageCantSeeTarget
	SystemMessageNamingCharnameUpTo16Chars         = wireconst.SystemMessageNamingCharnameUpTo16Chars
	SystemMessageNamingAlreadyInUseByAnotherPet    = wireconst.SystemMessageNamingAlreadyInUseByAnotherPet
	SystemMessageNamingPetnameContainsInvalidChars = wireconst.SystemMessageNamingPetnameContainsInvalidChars
	SystemMessageNamingYouCannotSetNameOfThePet    = wireconst.SystemMessageNamingYouCannotSetNameOfThePet
	SystemMessageIncorrectNameTryAgain             = wireconst.SystemMessageIncorrectNameTryAgain
	SystemMessageDistTooFarCastingStopped          = wireconst.SystemMessageDistTooFarCastingStopped

	// Experience, SP and level change feedback.
	SystemMessageEarnedS1Experience     = wireconst.SystemMessageEarnedS1Experience     // number parameter
	SystemMessageYouEarnedS1ExpAndS2SP  = wireconst.SystemMessageYouEarnedS1ExpAndS2SP  // two number parameters
	SystemMessageYouIncreasedYourLevel  = wireconst.SystemMessageYouIncreasedYourLevel  // no parameter
	SystemMessageAcquiredS1SP           = wireconst.SystemMessageAcquiredS1SP           // number parameter
	SystemMessageSPDecreasedS1          = wireconst.SystemMessageSPDecreasedS1          // number parameter
	SystemMessageExpDecreasedByS1       = wireconst.SystemMessageExpDecreasedByS1       // number parameter
	SystemMessageDrownDamage            = wireconst.SystemMessageDrownDamage            // number parameter
	SystemMessageFallDamage             = wireconst.SystemMessageFallDamage             // number parameter
	SystemMessageSkillRemovedDueLackHP  = wireconst.SystemMessageSkillRemovedDueLackHP  // no parameter
	SystemMessageSkillRemovedDueLackMP  = wireconst.SystemMessageSkillRemovedDueLackMP  // no parameter
	SystemMessageSkillDeactivatedHPFull = wireconst.SystemMessageSkillDeactivatedHPFull // no parameter
	SystemMessageS1HPRestored           = wireconst.SystemMessageS1HPRestored           // number parameter
	SystemMessageS2HPRestoredByS1       = wireconst.SystemMessageS2HPRestoredByS1       // text then number
	SystemMessageS1MPRestored           = wireconst.SystemMessageS1MPRestored           // number parameter
	SystemMessageS2MPRestoredByS1       = wireconst.SystemMessageS2MPRestoredByS1       // text then number
	SystemMessageS1CPWillBeRestored     = wireconst.SystemMessageS1CPWillBeRestored     // number parameter
	SystemMessageS2CPWillBeRestoredByS1 = wireconst.SystemMessageS2CPWillBeRestoredByS1 // text then number
	SystemMessageAlreadySpoiled         = wireconst.SystemMessageAlreadySpoiled         // no parameter
	SystemMessageSpoilSuccess           = wireconst.SystemMessageSpoilSuccess           // no parameter
	SystemMessageRemainingMana10Minutes = wireconst.SystemMessageRemainingMana10Minutes // item-name parameter
	SystemMessageRemainingMana5Minutes  = wireconst.SystemMessageRemainingMana5Minutes  // item-name parameter
	SystemMessageRemainingMana1Minute   = wireconst.SystemMessageRemainingMana1Minute   // item-name parameter
	SystemMessageRemainingManaIsNow0    = wireconst.SystemMessageRemainingManaIsNow0    // item-name parameter

	// Karma change feedback.
	SystemMessageYourKarmaHasBeenChangedToS1 = wireconst.SystemMessageYourKarmaHasBeenChangedToS1 // number parameter

	// Periodic in-game clock messages.
	SystemMessagePlayingForLongTime       = wireconst.SystemMessagePlayingForLongTime       // no parameter
	SystemMessageNightSkillEffectApplies  = wireconst.SystemMessageNightSkillEffectApplies  // skill-name parameter
	SystemMessageDaySkillEffectDisappears = wireconst.SystemMessageDaySkillEffectDisappears // skill-name parameter

	// Shield-block feedback.
	SystemMessageShieldDefenceSuccessful       = wireconst.SystemMessageShieldDefenceSuccessful       // no parameter
	SystemMessageExcellentShieldDefenseSuccess = wireconst.SystemMessageExcellentShieldDefenseSuccess // no parameter

	// Effect-expiry feedback.
	SystemMessageS1HasWornOff        = wireconst.SystemMessageS1HasWornOff        // skill-name parameter
	SystemMessageS1HasBeenAborted    = wireconst.SystemMessageS1HasBeenAborted    // skill-name parameter
	SystemMessageEffectS1Disappeared = wireconst.SystemMessageEffectS1Disappeared // skill-name parameter

	// Stack-change feedback.
	SystemMessageYouFeelS1Effect = wireconst.SystemMessageYouFeelS1Effect // skill-name parameter

	// Private store and workshop feedback.
	SystemMessagePrivateStoreNotWhileCasting    = wireconst.SystemMessagePrivateStoreNotWhileCasting
	SystemMessageNoPrivateStoreHere             = wireconst.SystemMessageNoPrivateStoreHere
	SystemMessageIncorrectItemCount             = wireconst.SystemMessageIncorrectItemCount
	SystemMessageExceededTheMaximum             = wireconst.SystemMessageExceededTheMaximum
	SystemMessagePurchasePriceHigherThanMoney   = wireconst.SystemMessagePurchasePriceHigherThanMoney
	SystemMessagePrivateStoreUnderWay           = wireconst.SystemMessagePrivateStoreUnderWay
	SystemMessageNoRecipesRegistered            = wireconst.SystemMessageNoRecipesRegistered
	SystemMessageS1PurchasedS2                  = wireconst.SystemMessageS1PurchasedS2                  // text, item-name parameters
	SystemMessageS1PurchasedS2S3                = wireconst.SystemMessageS1PurchasedS2S3                // text, number, item-name parameters
	SystemMessageS1PurchasedS3S2S               = wireconst.SystemMessageS1PurchasedS3S2S               // text, item-name, number parameters
	SystemMessagePurchasedS2FromS1              = wireconst.SystemMessagePurchasedS2FromS1              // text, item-name parameters
	SystemMessagePurchasedS2S3FromS1            = wireconst.SystemMessagePurchasedS2S3FromS1            // text, number, item-name parameters
	SystemMessagePurchasedS3S2SFromS1           = wireconst.SystemMessagePurchasedS3S2SFromS1           // text, item-name, number parameters
	SystemMessageS2CreatedForS1ForS3Adena       = wireconst.SystemMessageS2CreatedForS1ForS3Adena       // text, item-name, item-number parameters
	SystemMessageS1CreatedS2ForS3Adena          = wireconst.SystemMessageS1CreatedS2ForS3Adena          // text, item-name, item-number parameters
	SystemMessageS2S3SCreatedForS1ForS4Adena    = wireconst.SystemMessageS2S3SCreatedForS1ForS4Adena    // text, number, item-name, item-number parameters
	SystemMessageS1CreatedS2S3SForS4Adena       = wireconst.SystemMessageS1CreatedS2S3SForS4Adena       // text, number, item-name, item-number parameters
	SystemMessageCreationOfS2ForS1AtS3AdenaFail = wireconst.SystemMessageCreationOfS2ForS1AtS3AdenaFail // text, item-name, item-number parameters
	SystemMessageS1FailedToCreateS2ForS3Adena   = wireconst.SystemMessageS1FailedToCreateS2ForS3Adena   // text, item-name, item-number parameters

	// Augmentation feedback.
	SystemMessageSelectItemToAugment                   = wireconst.SystemMessageSelectItemToAugment                   // no parameter
	SystemMessageNotSuitableItem                       = wireconst.SystemMessageNotSuitableItem                       // no parameter
	SystemMessageGemstoneQuantityIncorrect             = wireconst.SystemMessageGemstoneQuantityIncorrect             // no parameter
	SystemMessageSelectItemToRemoveAugmentation        = wireconst.SystemMessageSelectItemToRemoveAugmentation        // no parameter
	SystemMessageAugmentationRemovalNeedsAugmentedItem = wireconst.SystemMessageAugmentationRemovalNeedsAugmentedItem // no parameter
	SystemMessageAugmentationRemovedFromS1             = wireconst.SystemMessageAugmentationRemovedFromS1             // item-name parameter
	SystemMessageAlreadyAugmented                      = wireconst.SystemMessageAlreadyAugmented                      // no parameter
	SystemMessageLifeStoneLevelTooHigh                 = wireconst.SystemMessageLifeStoneLevelTooHigh                 // no parameter
	SystemMessageCannotAugmentWhileOperating           = wireconst.SystemMessageCannotAugmentWhileOperating           // no parameter
	SystemMessageCannotAugmentWhileDead                = wireconst.SystemMessageCannotAugmentWhileDead                // no parameter
	SystemMessageCannotAugmentWhileTrading             = wireconst.SystemMessageCannotAugmentWhileTrading             // no parameter
	SystemMessageCannotAugmentWhileParalyzed           = wireconst.SystemMessageCannotAugmentWhileParalyzed           // no parameter
	SystemMessageCannotAugmentWhileFishing             = wireconst.SystemMessageCannotAugmentWhileFishing             // no parameter
	SystemMessageCannotAugmentWhileSitting             = wireconst.SystemMessageCannotAugmentWhileSitting             // no parameter
	SystemMessageAugmentationFailedInappropriate       = wireconst.SystemMessageAugmentationFailedInappropriate       // no parameter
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
	SystemMessageYouAreNotAClanMember           = wireconst.SystemMessageYouAreNotAClanMember           // no parameter
	SystemMessageAcquiredS1S2                   = wireconst.SystemMessageAcquiredS1S2                   // number (enchant) then item-name parameter
	SystemMessageExceededQuantityThatCanBeInput = wireconst.SystemMessageExceededQuantityThatCanBeInput // no parameter
	SystemMessageSuccessfullyTradedWithNpc      = wireconst.SystemMessageSuccessfullyTradedWithNpc      // no parameter
	SystemMessageClanReputationScoreTooLow      = wireconst.SystemMessageClanReputationScoreTooLow      // no parameter
)

// SystemMessage parameter types used by focused packet helpers.
const (
	SystemMessageParamText       = wireconst.SystemMessageParamText
	SystemMessageParamNumber     = wireconst.SystemMessageParamNumber
	SystemMessageParamItemName   = wireconst.SystemMessageParamItemName
	SystemMessageParamSkillName  = wireconst.SystemMessageParamSkillName
	SystemMessageParamItemNumber = wireconst.SystemMessageParamItemNumber
	SystemMessageParamZoneName   = wireconst.SystemMessageParamZoneName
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
	SystemMessageYouHaveExceededQuantityThatCanBeInputted = wireconst.SystemMessageYouHaveExceededQuantityThatCanBeInputted
	SystemMessageNoLongerTryingOn                         = wireconst.SystemMessageNoLongerTryingOn
	SystemMessageYouCanNotTryThoseItemsOnAtTheSameTime    = wireconst.SystemMessageYouCanNotTryThoseItemsOnAtTheSameTime
)

// Warehouse and freight refusals; no parameter.
const (
	SystemMessageNoItemDepositedInWH                             = wireconst.SystemMessageNoItemDepositedInWH
	SystemMessageNoRightToUseClanWarehouse                       = wireconst.SystemMessageNoRightToUseClanWarehouse
	SystemMessageOnlyLevel1ClanOrHigherCanUseWarehouse           = wireconst.SystemMessageOnlyLevel1ClanOrHigherCanUseWarehouse
	SystemMessageCharacterDoesNotExist                           = wireconst.SystemMessageCharacterDoesNotExist
	SystemMessageOnlyClanLeaderCanRetrieveItemsFromClanWarehouse = wireconst.SystemMessageOnlyClanLeaderCanRetrieveItemsFromClanWarehouse
)

// Friend list, block list and block-everything messages.
const (
	SystemMessageS1AddedToFriends                   = wireconst.SystemMessageS1AddedToFriends
	SystemMessageS1JoinedAsFriend                   = wireconst.SystemMessageS1JoinedAsFriend
	SystemMessageS1DeletedFromFriendsList           = wireconst.SystemMessageS1DeletedFromFriendsList
	SystemMessageCannotAddYourselfToFriendsList     = wireconst.SystemMessageCannotAddYourselfToFriendsList
	SystemMessageS1AlreadyInFriendsList             = wireconst.SystemMessageS1AlreadyInFriendsList
	SystemMessageUserNotInFriendsList               = wireconst.SystemMessageUserNotInFriendsList
	SystemMessageFriendListHeader                   = wireconst.SystemMessageFriendListHeader
	SystemMessageS1Online                           = wireconst.SystemMessageS1Online
	SystemMessageS1Offline                          = wireconst.SystemMessageS1Offline
	SystemMessageFriendListFooter                   = wireconst.SystemMessageFriendListFooter
	SystemMessageFriendS1HasLoggedIn                = wireconst.SystemMessageFriendS1HasLoggedIn
	SystemMessageBlockListHeader                    = wireconst.SystemMessageBlockListHeader
	SystemMessageFailedToRegisterToIgnoreList       = wireconst.SystemMessageFailedToRegisterToIgnoreList
	SystemMessageS1AddedToYourIgnoreList            = wireconst.SystemMessageS1AddedToYourIgnoreList
	SystemMessageS1RemovedFromYourIgnoreList        = wireconst.SystemMessageS1RemovedFromYourIgnoreList
	SystemMessageS1HasAddedYouToIgnoreList          = wireconst.SystemMessageS1HasAddedYouToIgnoreList
	SystemMessageS1HasAddedYouToIgnoreList2         = wireconst.SystemMessageS1HasAddedYouToIgnoreList2
	SystemMessagePlayerIsRejectingFriendInvitations = wireconst.SystemMessagePlayerIsRejectingFriendInvitations
	SystemMessageYouMayNotImposeBlockOnGM           = wireconst.SystemMessageYouMayNotImposeBlockOnGM
	SystemMessageS1BlockedEverything                = wireconst.SystemMessageS1BlockedEverything
	SystemMessageBlockingAll                        = wireconst.SystemMessageBlockingAll
	SystemMessageNotBlockingAll                     = wireconst.SystemMessageNotBlockingAll
)
