package wireconst

// Castle and clan hall siege system message ids.
const (
	SystemMessageClanEngravedRuler                 = 285 // text: clan name
	SystemMessageOpponentStartedEngraving          = 287
	SystemMessageCastleGateBrokenDown              = 288
	SystemMessageClanVictoriousOverSiege           = 291 // clan name, castle name
	SystemMessageAnnouncedSiegeTime                = 292 // castle name
	SystemMessageRegistrationTermEnded             = 293 // castle name
	SystemMessageSiegeCanceledNoClans              = 295 // castle name
	SystemMessageHoursUntilSiegeConclusion         = 358 // number
	SystemMessageMinutesUntilSiegeConclusion       = 359 // number
	SystemMessageSiegeSecondsLeft                  = 360 // number
	SystemMessageCantAcceptAllyEnemyForSiege       = 509
	SystemMessageSiegeAlreadyRequested             = 638
	SystemMessageOtherSiegeRequested               = 639
	SystemMessageOnlyClanLevel4CanRegisterForSiege = 645
	SystemMessageAttackerSideFull                  = 648
	SystemMessageDefenderSideFull                  = 649
	SystemMessageNotSiegeRegistrationTime          = 660
	SystemMessageOwnerAutomaticallyDefends         = 688
	SystemMessageOwnerCannotJoinOtherSide          = 689
	SystemMessageCannotAttackAllianceCastle        = 690
	SystemMessageSiegeStarted                      = 711 // castle name
	SystemMessageSiegeEnded                        = 712 // castle name
	SystemMessageSiegeFinished                     = 843 // castle name: the hall
	SystemMessageSiegeDeadlinePassed               = 845 // castle name
	SystemMessageSiegeCanceledNoInterest           = 846 // castle name
	SystemMessageClanDefeatedInSiege               = 855 // clan name, castle name: the hall
	SystemMessageSiegeDraw                         = 856 // castle name
	SystemMessageSiegeRefusedWhileDissolving       = 1114
	SystemMessageTemporaryAlliance                 = 1189
	SystemMessageTemporaryAllianceDissolved        = 1190
	SystemMessageCastleWallDamaged                 = 1686
	SystemMessageClanDefeatedLostReputation        = 1772 // number
	SystemMessageClanVictoriousGainReputation      = 1773 // number
)
