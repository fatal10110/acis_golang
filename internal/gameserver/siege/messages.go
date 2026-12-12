package siege

import "github.com/fatal10110/acis_golang/shared/network/wireconst"

// Message is a system message the sieges send: its id and, in this order,
// a clan name when Text is set, the castle's name when CastleID is set and
// a number when HasNumber is set.
type Message struct {
	ID        int
	Text      string
	CastleID  int
	Number    int32
	HasNumber bool
}

// The siege system message ids.
const (
	MsgEnteredCombatZone            = wireconst.SystemMessageEnteredCombatZone
	MsgLeftCombatZone               = wireconst.SystemMessageLeftCombatZone
	MsgClanEngravedRuler            = wireconst.SystemMessageClanEngravedRuler // clan name
	MsgOpponentStartedEngraving     = wireconst.SystemMessageOpponentStartedEngraving
	MsgCastleGateBrokenDown         = wireconst.SystemMessageCastleGateBrokenDown
	MsgClanVictoriousOverSiege      = wireconst.SystemMessageClanVictoriousOverSiege     // clan name, castle name
	MsgAnnouncedSiegeTime           = wireconst.SystemMessageAnnouncedSiegeTime          // castle name
	MsgRegistrationTermEnded        = wireconst.SystemMessageRegistrationTermEnded       // castle name
	MsgSiegeCanceledNoClans         = wireconst.SystemMessageSiegeCanceledNoClans        // castle name
	MsgHoursUntilConclusion         = wireconst.SystemMessageHoursUntilSiegeConclusion   // number
	MsgMinutesUntilConclusion       = wireconst.SystemMessageMinutesUntilSiegeConclusion // number
	MsgSecondsLeft                  = wireconst.SystemMessageSiegeSecondsLeft            // number
	MsgCantAcceptAllyEnemy          = wireconst.SystemMessageCantAcceptAllyEnemyForSiege
	MsgAlreadyRequested             = wireconst.SystemMessageSiegeAlreadyRequested
	MsgOnlyClanLevel4               = wireconst.SystemMessageOnlyClanLevel4CanRegisterForSiege
	MsgAttackerSideFull             = wireconst.SystemMessageAttackerSideFull
	MsgDefenderSideFull             = wireconst.SystemMessageDefenderSideFull
	MsgOwnerAutomaticallyDefends    = wireconst.SystemMessageOwnerAutomaticallyDefends
	MsgOwnerCannotJoinOther         = wireconst.SystemMessageOwnerCannotJoinOtherSide
	MsgCannotAttackAllianceCastle   = wireconst.SystemMessageCannotAttackAllianceCastle
	MsgSiegeStarted                 = wireconst.SystemMessageSiegeStarted // castle name
	MsgSiegeEnded                   = wireconst.SystemMessageSiegeEnded   // castle name
	MsgTowerDestroyedNoResurrection = wireconst.SystemMessageTowerDestroyedNoResurrection
	MsgDeadlinePassed               = wireconst.SystemMessageSiegeDeadlinePassed     // castle name
	MsgSiegeCanceledNoInterest      = wireconst.SystemMessageSiegeCanceledNoInterest // castle name
	MsgSiegeDraw                    = wireconst.SystemMessageSiegeDraw               // castle name
	MsgDissolutionInProgress        = wireconst.SystemMessageSiegeRefusedWhileDissolving
	MsgTemporaryAlliance            = wireconst.SystemMessageTemporaryAlliance
	MsgTemporaryAllianceDissolved   = wireconst.SystemMessageTemporaryAllianceDissolved
	MsgCastleWallDamaged            = wireconst.SystemMessageCastleWallDamaged
	MsgClanDefeatedLostReputation   = wireconst.SystemMessageClanDefeatedLostReputation   // number
	MsgClanVictoriousGainReputation = wireconst.SystemMessageClanVictoriousGainReputation // number
)

// The sounds every player hears as a siege starts and ends.
const (
	SoundSiegeStarted = "systemmsg_e.17"
	SoundSiegeEnded   = "systemmsg_e.18"
)

func castleMsg(id, castleID int) Message { return Message{ID: id, CastleID: castleID} }

func numberMsg(id int, n int32) Message { return Message{ID: id, Number: n, HasNumber: true} }
