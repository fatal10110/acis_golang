package serverpackets

import "github.com/fatal10110/acis_golang/shared/network/wireconst"

// Olympiad and noblesse system message ids.
const (
	SystemMessageOlympiadPeriodS1HasStarted                 = wireconst.SystemMessageOlympiadPeriodS1HasStarted                 // number parameter: the cycle
	SystemMessageOlympiadPeriodS1HasEnded                   = wireconst.SystemMessageOlympiadPeriodS1HasEnded                   // number parameter: the cycle
	SystemMessageTheOlympiadGameHasStarted                  = wireconst.SystemMessageTheOlympiadGameHasStarted                  // no parameter
	SystemMessageTheOlympiadGameHasEnded                    = wireconst.SystemMessageTheOlympiadGameHasEnded                    // no parameter
	SystemMessageOlympiadRecordS1MatchesS2WinsS3Defeats     = wireconst.SystemMessageOlympiadRecordS1MatchesS2WinsS3Defeats     // four numbers: matches, wins, defeats, points
	SystemMessageNoblesseOnly                               = wireconst.SystemMessageNoblesseOnly                               // no parameter
	SystemMessageOnlyNoblesseLeaderCanViewSiegeStatusWindow = wireconst.SystemMessageOnlyNoblesseLeaderCanViewSiegeStatusWindow // no parameter
	SystemMessageOnlyDuringSiege                            = wireconst.SystemMessageOnlyDuringSiege                            // no parameter
	SystemMessageOlympiadRegistrationPeriodEnded            = wireconst.SystemMessageOlympiadRegistrationPeriodEnded            // no parameter

	SystemMessageCantJoinOlympiadWithSubJob             = wireconst.SystemMessageCantJoinOlympiadWithSubJob             // no parameter
	SystemMessageOnlyNoblessCanParticipateInOlympiad    = wireconst.SystemMessageOnlyNoblessCanParticipateInOlympiad    // no parameter
	SystemMessageAlreadyRegisteredInEventWaitingList    = wireconst.SystemMessageAlreadyRegisteredInEventWaitingList    // no parameter
	SystemMessageRegisteredInClassifiedGamesWaitingList = wireconst.SystemMessageRegisteredInClassifiedGamesWaitingList // no parameter
	SystemMessageRegisteredInNoClassGamesWaitingList    = wireconst.SystemMessageRegisteredInNoClassGamesWaitingList    // no parameter
	SystemMessageDeletedFromGameWaitingList             = wireconst.SystemMessageDeletedFromGameWaitingList             // no parameter
	SystemMessageNotRegisteredInGameWaitingList         = wireconst.SystemMessageNotRegisteredInGameWaitingList         // no parameter
	SystemMessageOlympiadGameNotInProgress              = wireconst.SystemMessageOlympiadGameNotInProgress              // no parameter
	SystemMessageAlreadyOnClassWaitingList              = wireconst.SystemMessageAlreadyOnClassWaitingList              // no parameter
	SystemMessageAlreadyOnAllClassesWaitingList         = wireconst.SystemMessageAlreadyOnAllClassesWaitingList         // no parameter
	SystemMessageInventoryTooFullForOlympiad            = wireconst.SystemMessageInventoryTooFullForOlympiad            // no parameter
	SystemMessageCannotJoinOlympiadPossessingS1         = wireconst.SystemMessageCannotJoinOlympiadPossessingS1         // item name: the cursed weapon
	SystemMessageGameRequestCannotBeMade                = wireconst.SystemMessageGameRequestCannotBeMade                // no parameter
)
