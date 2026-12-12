package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/model/location"
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// Extended opcodes of the fishing packets.
const (
	OpcodeExFishingStart       = opcode.GameServerExFishingStart
	OpcodeExFishingEnd         = opcode.GameServerExFishingEnd
	OpcodeExFishingStartCombat = opcode.GameServerExFishingStartCombat
	OpcodeExFishingHpRegen     = opcode.GameServerExFishingHpRegen
)

// Fishing system messages.
const (
	SystemMessageGotABite                       = wireconst.SystemMessageGotABite
	SystemMessageFishSpitTheHook                = wireconst.SystemMessageFishSpitTheHook
	SystemMessageBaitStolenByFish               = wireconst.SystemMessageBaitStolenByFish
	SystemMessageBaitLostFishGotAway            = wireconst.SystemMessageBaitLostFishGotAway
	SystemMessageFishingPoleNotEquipped         = wireconst.SystemMessageFishingPoleNotEquipped
	SystemMessageBaitOnHookBeforeFishing        = wireconst.SystemMessageBaitOnHookBeforeFishing
	SystemMessageCannotFishUnderWater           = wireconst.SystemMessageCannotFishUnderWater
	SystemMessageCannotFishOnBoat               = wireconst.SystemMessageCannotFishOnBoat
	SystemMessageCannotFishHere                 = wireconst.SystemMessageCannotFishHere
	SystemMessageFishingAttemptCancelled        = wireconst.SystemMessageFishingAttemptCancelled
	SystemMessageNotEnoughBait                  = wireconst.SystemMessageNotEnoughBait
	SystemMessageReelLineAndStopFishing         = wireconst.SystemMessageReelLineAndStopFishing
	SystemMessageCastLineAndStartFishing        = wireconst.SystemMessageCastLineAndStartFishing
	SystemMessageCanUsePumpingOnlyWhileFishing  = wireconst.SystemMessageCanUsePumpingOnlyWhileFishing
	SystemMessageCanUseReelingOnlyWhileFishing  = wireconst.SystemMessageCanUseReelingOnlyWhileFishing
	SystemMessageFishResistedAttemptToBringItIn = wireconst.SystemMessageFishResistedAttemptToBringItIn
	SystemMessagePumpingSuccessfulS1Damage      = wireconst.SystemMessagePumpingSuccessfulS1Damage // number parameter
	SystemMessageFishResistedPumpingS1HP        = wireconst.SystemMessageFishResistedPumpingS1HP   // number parameter
	SystemMessageReelingSuccessfulS1Damage      = wireconst.SystemMessageReelingSuccessfulS1Damage // number parameter
	SystemMessageFishResistedReelingS1HP        = wireconst.SystemMessageFishResistedReelingS1HP   // number parameter
	SystemMessageYouCaughtSomething             = wireconst.SystemMessageYouCaughtSomething
	SystemMessageWrongFishingShotGrade          = wireconst.SystemMessageWrongFishingShotGrade
	SystemMessageCannotFishWhileUsingRecipeBook = wireconst.SystemMessageCannotFishWhileUsingRecipeBook
	SystemMessageCaughtSomethingSmelly          = wireconst.SystemMessageCaughtSomethingSmelly
	SystemMessageReelingPumping3LevelsHigher    = wireconst.SystemMessageReelingPumping3LevelsHigher
	SystemMessageReelingSuccessfulPenaltyS1     = wireconst.SystemMessageReelingSuccessfulPenaltyS1 // number parameter
	SystemMessagePumpingSuccessfulPenaltyS1     = wireconst.SystemMessagePumpingSuccessfulPenaltyS1 // number parameter
)

// FrameExFishingStart shows objectID casting its line to bait, fishing for
// a fish of fishType (-1 hides it). nightLure marks a night lure;
// rankingButton shows the fishing championship ranking button.
func FrameExFishingStart(objectID int32, fishType int32, bait location.Location, nightLure, rankingButton bool) wire.Frame {
	w := newWriter()
	layout.EncodeExFishingStart(w, layout.ExFishingStart{ObjectID: objectID, FishType: fishType, Bait: bait, NightLure: nightLure, RankingButton: rankingButton})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameExFishingEnd shows objectID taking its line out of the water, win
// when it caught something.
func FrameExFishingEnd(objectID int32, win bool) wire.Frame {
	w := newWriter()
	layout.EncodeExFishingEnd(w, layout.ExFishingEnd{ObjectID: objectID, Win: win})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameExFishingStartCombat opens objectID's fight with a hooked fish: time
// left in seconds, the fish's HP, its mode (0 resting, 1 fighting), the
// lure kind (0 beginner, 1 normal, 2 night) and whether it deceives.
func FrameExFishingStartCombat(objectID, time, hp int32, mode, lureType, deceptive uint8) wire.Frame {
	w := newWriter()
	layout.EncodeExFishingStartCombat(w, layout.ExFishingStartCombat{ObjectID: objectID, Time: time, HP: hp, Mode: mode, LureType: lureType, Deceptive: deceptive})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FishingHPRegen is one fight gauge update.
type FishingHPRegen = layout.FishingHPRegen

// FrameExFishingHpRegen updates objectID's fight gauge.
func FrameExFishingHpRegen(objectID int32, g FishingHPRegen) wire.Frame {
	w := newWriter()
	layout.EncodeExFishingHpRegen(w, layout.ExFishingHpRegen{ObjectID: objectID, FishingHPRegen: g})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
