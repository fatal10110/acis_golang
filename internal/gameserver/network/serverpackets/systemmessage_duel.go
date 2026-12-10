package serverpackets

import "github.com/fatal10110/acis_golang/shared/network/wireconst"

// Duel system message ids. Each S1 or S2 is a character name.
const (
	SystemMessageNoOpponentForDuel           = wireconst.SystemMessageNoOpponentForDuel
	SystemMessageS1ChallengedToDuel          = wireconst.SystemMessageS1ChallengedToDuel
	SystemMessageS1PartyChallengedToDuel     = wireconst.SystemMessageS1PartyChallengedToDuel
	SystemMessageS1AcceptedYourDuel          = wireconst.SystemMessageS1AcceptedYourDuel
	SystemMessageYouAcceptedS1Duel           = wireconst.SystemMessageYouAcceptedS1Duel
	SystemMessageS1DeclinedYourDuel          = wireconst.SystemMessageS1DeclinedYourDuel
	SystemMessageYouAcceptedS1PartyDuel      = wireconst.SystemMessageYouAcceptedS1PartyDuel
	SystemMessageS1AcceptedYourPartyDuel     = wireconst.SystemMessageS1AcceptedYourPartyDuel
	SystemMessageOpposingPartyDeclinedDuel   = wireconst.SystemMessageOpposingPartyDeclinedDuel
	SystemMessageChallengedNotInParty        = wireconst.SystemMessageChallengedNotInParty
	SystemMessageS1ChallengedYouToDuel       = wireconst.SystemMessageS1ChallengedYouToDuel
	SystemMessageS1PartyChallengedYourParty  = wireconst.SystemMessageS1PartyChallengedYourParty
	SystemMessageUnableToRequestDuel         = wireconst.SystemMessageUnableToRequestDuel
	SystemMessageOpposingPartyUnableToDuel   = wireconst.SystemMessageOpposingPartyUnableToDuel
	SystemMessageTransportedToDuelSite       = wireconst.SystemMessageTransportedToDuelSite
	SystemMessageDuelBeginsInS1Seconds       = wireconst.SystemMessageDuelBeginsInS1Seconds // S1 is a number
	SystemMessageLetTheDuelBegin             = wireconst.SystemMessageLetTheDuelBegin
	SystemMessageS1WonTheDuel                = wireconst.SystemMessageS1WonTheDuel
	SystemMessageS1PartyWonTheDuel           = wireconst.SystemMessageS1PartyWonTheDuel
	SystemMessageDuelEndedInTie              = wireconst.SystemMessageDuelEndedInTie
	SystemMessageS1WithdrewS2Won             = wireconst.SystemMessageS1WithdrewS2Won
	SystemMessageS1PartyWithdrewS2PartyWon   = wireconst.SystemMessageS1PartyWithdrewS2PartyWon
	SystemMessageS1CannotDuelPrivateStore    = wireconst.SystemMessageS1CannotDuelPrivateStore
	SystemMessageS1CannotDuelFishing         = wireconst.SystemMessageS1CannotDuelFishing
	SystemMessageS1CannotDuelHPOrMPBelowHalf = wireconst.SystemMessageS1CannotDuelHPOrMPBelowHalf
	SystemMessageS1CannotDuelProhibitedArea  = wireconst.SystemMessageS1CannotDuelProhibitedArea
	SystemMessageS1CannotDuelInBattle        = wireconst.SystemMessageS1CannotDuelInBattle
	SystemMessageS1CannotDuelAlreadyDuelling = wireconst.SystemMessageS1CannotDuelAlreadyDuelling
	SystemMessageS1CannotDuelChaotic         = wireconst.SystemMessageS1CannotDuelChaotic
	SystemMessageS1CannotDuelOlympiad        = wireconst.SystemMessageS1CannotDuelOlympiad
	SystemMessageS1CannotDuelRiding          = wireconst.SystemMessageS1CannotDuelRiding
	SystemMessageS1CannotReceiveDuelTooFar   = wireconst.SystemMessageS1CannotReceiveDuelTooFar
	SystemMessageOtherPartyIsFrozen          = wireconst.SystemMessageOtherPartyIsFrozen // no parameter
)
