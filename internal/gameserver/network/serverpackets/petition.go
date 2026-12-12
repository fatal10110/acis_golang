package serverpackets

import (
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodePetitionVote is the wire opcode for PetitionVote.
const OpcodePetitionVote = opcode.GameServerPetitionVote

// FramePetitionVote builds PetitionVote, which opens the petitioner's
// feedback window. It has no body.
func FramePetitionVote() wire.Frame {
	w := newWriter()
	layout.EncodePetitionVote(w)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// Petition system messages.
const (
	SystemMessageGameClientUnableToConnectToPetitionServer = wireconst.SystemMessageGameClientUnableToConnectToPetitionServer // no parameter
	SystemMessageClientNotLoggedOntoGameServer             = wireconst.SystemMessageClientNotLoggedOntoGameServer             // no parameter
	SystemMessageThisEndThePetitionPleaseProvideFeedback   = wireconst.SystemMessageThisEndThePetitionPleaseProvideFeedback   // no parameter
	SystemMessageNotUnderPetitionConsultation              = wireconst.SystemMessageNotUnderPetitionConsultation              // no parameter
	SystemMessagePetitionAcceptedRecentNoS1                = wireconst.SystemMessagePetitionAcceptedRecentNoS1                // number parameter
	SystemMessageOnlyOneActivePetitionAtTime               = wireconst.SystemMessageOnlyOneActivePetitionAtTime               // no parameter
	SystemMessageReceiptNoS1Canceled                       = wireconst.SystemMessageReceiptNoS1Canceled                       // number parameter
	SystemMessageFailedCancelPetitionTryLater              = wireconst.SystemMessageFailedCancelPetitionTryLater              // no parameter
	SystemMessagePetitionWithS1UnderWay                    = wireconst.SystemMessagePetitionWithS1UnderWay                    // text parameter
	SystemMessagePetitionEndedWithS1                       = wireconst.SystemMessagePetitionEndedWithS1                       // text parameter
	SystemMessagePetitionAppAccepted                       = wireconst.SystemMessagePetitionAppAccepted                       // no parameter
	SystemMessagePetitionUnderProcess                      = wireconst.SystemMessagePetitionUnderProcess                      // no parameter
	SystemMessageS1PetitionOnWaitingList                   = wireconst.SystemMessageS1PetitionOnWaitingList                   // number parameter
	SystemMessagePetitionSystemCurrentUnavailable          = wireconst.SystemMessagePetitionSystemCurrentUnavailable          // no parameter
	SystemMessageSubmittedYourS1ThPetitionS2Left           = wireconst.SystemMessageSubmittedYourS1ThPetitionS2Left           // two number parameters
	SystemMessagePetitionS1ReceivedCodeIsS2                = wireconst.SystemMessagePetitionS1ReceivedCodeIsS2                // text, number parameters
	SystemMessageS1ReceivedConsultationRequest             = wireconst.SystemMessageS1ReceivedConsultationRequest             // text parameter
	SystemMessageWeHaveReceivedS1PetitionsToday            = wireconst.SystemMessageWeHaveReceivedS1PetitionsToday            // number parameter
	SystemMessagePetitionFailedS1AlreadySubmitted          = wireconst.SystemMessagePetitionFailedS1AlreadySubmitted          // text parameter
	SystemMessagePetitionFailedForS1ErrorNumberS2          = wireconst.SystemMessagePetitionFailedForS1ErrorNumberS2          // text, number parameters
	SystemMessagePetitionCanceledSubmitS1MoreToday         = wireconst.SystemMessagePetitionCanceledSubmitS1MoreToday         // number parameter
	SystemMessagePetitionNotSubmitted                      = wireconst.SystemMessagePetitionNotSubmitted                      // no parameter
	SystemMessageS1ParticipatePetition                     = wireconst.SystemMessageS1ParticipatePetition                     // text parameter
	SystemMessageFailedAddingS1ToPetition                  = wireconst.SystemMessageFailedAddingS1ToPetition                  // text parameter
	SystemMessagePetitionAddingS1FailedErrorNumberS2       = wireconst.SystemMessagePetitionAddingS1FailedErrorNumberS2       // text, number parameters
	SystemMessageS1LeftPetitionChat                        = wireconst.SystemMessageS1LeftPetitionChat                        // text parameter
	SystemMessageYouAreNotInPetitionChat                   = wireconst.SystemMessageYouAreNotInPetitionChat                   // no parameter
	SystemMessagePetitionMaxChars255                       = wireconst.SystemMessagePetitionMaxChars255                       // no parameter
)
